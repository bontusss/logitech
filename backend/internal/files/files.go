// Package files owns upload metadata. Object bytes live in Cloudflare R2 and are
// addressed by object keys stored here; URLs are derived on demand.
package files

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bol-platform/backend/internal/storage"
)

var (
	ErrNotFound     = errors.New("files: file not found")
	ErrAccessDenied = errors.New("files: file belongs to another company")
	ErrNotUploaded  = errors.New("files: upload has not completed")
	ErrUnavailable  = errors.New("files: storage is not configured")
)

const (
	StatusPending  = "pending"
	StatusUploaded = "uploaded"
	StatusDeleted  = "deleted"
)

// File is one stored object's metadata.
type File struct {
	ID           uuid.UUID
	CompanyID    *uuid.UUID
	UploadedBy   *uuid.UUID
	Kind         storage.Kind
	ObjectKey    string
	OriginalName string
	ContentType  string
	SizeBytes    int64
	Visibility   storage.Visibility
	Status       string
	PublicURL    string
	SourceURL    *string
	CreatedAt    time.Time
}

// Repository persists file metadata.
type Repository interface {
	Create(ctx context.Context, file File) error
	Get(ctx context.Context, id uuid.UUID) (File, error)
	MarkUploaded(ctx context.Context, id uuid.UUID, size int64, contentType string) error
	MarkDeleted(ctx context.Context, id uuid.UUID) error
}

// Service validates uploads, issues presigned URLs and keeps metadata in sync.
type Service struct {
	store       storage.Store
	repo        Repository
	uploadTTL   time.Duration
	downloadTTL time.Duration
}

func New(store storage.Store, repo Repository) *Service {
	return &Service{
		store:       store,
		repo:        repo,
		uploadTTL:   15 * time.Minute,
		downloadTTL: 10 * time.Minute,
	}
}

// WithTTL sets the upload and download URL lifetime, capped at one hour.
func (s *Service) WithTTL(ttl time.Duration) *Service {
	if ttl <= 0 {
		return s
	}
	if ttl > time.Hour {
		ttl = time.Hour
	}
	s.uploadTTL = ttl
	s.downloadTTL = ttl
	return s
}

func (s *Service) Enabled() bool {
	return s != nil && s.store != nil && s.store.Enabled()
}

func (s *Service) PublicBase() string {
	if s == nil || s.store == nil {
		return ""
	}
	return s.store.PublicBase()
}

// AcceptsUploadURL reports whether a URL points at this store's public domain.
func (s *Service) AcceptsUploadURL(url string) bool {
	base := s.PublicBase()
	return base != "" && strings.HasPrefix(strings.TrimSpace(url), base+"/")
}

// PresignRequest describes an upload the browser is about to perform.
type PresignRequest struct {
	CompanyID   *uuid.UUID
	UserID      *uuid.UUID
	Kind        storage.Kind
	Filename    string
	ContentType string
	SizeBytes   int64
}

// PresignResult is returned to the browser so it can PUT the file directly.
type PresignResult struct {
	File      File
	UploadURL string
	Headers   http.Header
	ExpiresIn int
}

func (s *Service) PresignUpload(ctx context.Context, request PresignRequest) (PresignResult, error) {
	if !s.Enabled() {
		return PresignResult{}, ErrUnavailable
	}
	contentType := storage.NormalizeContentType(request.ContentType)
	extension, visibility, err := storage.ValidateUpload(request.Kind, contentType, request.SizeBytes)
	if err != nil {
		return PresignResult{}, err
	}

	key := objectKey(request.CompanyID, request.Kind, extension, visibility)
	file := File{
		ID:           uuid.New(),
		CompanyID:    request.CompanyID,
		UploadedBy:   request.UserID,
		Kind:         request.Kind,
		ObjectKey:    key,
		OriginalName: storage.SafeFilename(request.Filename, extension),
		ContentType:  contentType,
		SizeBytes:    request.SizeBytes,
		Visibility:   visibility,
		Status:       StatusPending,
	}
	if visibility == storage.VisibilityPublic {
		file.PublicURL = s.store.PublicURL(key)
	}
	if err := s.repo.Create(ctx, file); err != nil {
		return PresignResult{}, fmt.Errorf("files: record upload: %w", err)
	}

	uploadURL, headers, err := s.store.PresignPut(ctx, key, contentType, s.uploadTTL)
	if err != nil {
		_ = s.repo.MarkDeleted(ctx, file.ID)
		return PresignResult{}, err
	}
	return PresignResult{
		File:      file,
		UploadURL: uploadURL,
		Headers:   headers,
		ExpiresIn: int(s.uploadTTL.Seconds()),
	}, nil
}

// Complete verifies the object exists in R2 and marks the upload finished.
func (s *Service) Complete(ctx context.Context, id uuid.UUID, companyID *uuid.UUID) (File, error) {
	if !s.Enabled() {
		return File{}, ErrUnavailable
	}
	file, err := s.repo.Get(ctx, id)
	if err != nil {
		return File{}, err
	}
	if companyID != nil {
		if file.CompanyID == nil || *file.CompanyID != *companyID {
			return File{}, ErrAccessDenied
		}
	}
	if file.Status == StatusDeleted {
		return File{}, ErrNotFound
	}
	if file.Status == StatusUploaded {
		return file, nil
	}

	info, err := s.store.Head(ctx, file.ObjectKey)
	if err != nil {
		if errors.Is(err, storage.ErrMissingObject) {
			return File{}, ErrNotUploaded
		}
		return File{}, err
	}
	rule, err := storage.RuleFor(file.Kind)
	if err != nil {
		return File{}, err
	}
	if info.Size <= 0 || info.Size > rule.MaxBytes {
		return File{}, fmt.Errorf("%w: uploaded object does not match the declared size", storage.ErrFileTooLarge)
	}
	if info.ContentType != "" && info.ContentType != file.ContentType {
		_ = s.store.Delete(ctx, file.ObjectKey)
		_ = s.repo.MarkDeleted(ctx, file.ID)
		return File{}, fmt.Errorf("%w: stored content type %s does not match %s",
			storage.ErrInvalidType, info.ContentType, file.ContentType)
	}

	if err := s.repo.MarkUploaded(ctx, file.ID, info.Size, file.ContentType); err != nil {
		return File{}, err
	}
	file.Status = StatusUploaded
	file.SizeBytes = info.Size
	return file, nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (File, error) {
	return s.repo.Get(ctx, id)
}

// DownloadURL returns a public URL for public objects and a short-lived
// presigned URL for private documents.
func (s *Service) DownloadURL(ctx context.Context, file File) (string, error) {
	if file.Visibility == storage.VisibilityPublic {
		if file.PublicURL != "" {
			return file.PublicURL, nil
		}
		return s.store.PublicURL(file.ObjectKey), nil
	}
	if file.Status != StatusUploaded {
		return "", ErrNotUploaded
	}
	return s.store.PresignGet(ctx, file.ObjectKey, file.OriginalName, s.downloadTTL)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID, companyID *uuid.UUID) error {
	file, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if companyID != nil {
		if file.CompanyID == nil || *file.CompanyID != *companyID {
			return ErrAccessDenied
		}
	}
	if s.Enabled() && file.Status != StatusDeleted {
		_ = s.store.Delete(ctx, file.ObjectKey)
	}
	return s.repo.MarkDeleted(ctx, id)
}

func objectKey(companyID *uuid.UUID, kind storage.Kind, extension string, visibility storage.Visibility) string {
	scope := "platform"
	if companyID != nil {
		scope = companyID.String()
	}
	return fmt.Sprintf("%s/%s/%s/%s%s", visibility, scope, kind, uuid.NewString(), extension)
}

// ---------------------------------------------------------------------------
// Postgres repository
// ---------------------------------------------------------------------------

type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	if pool == nil {
		return nil
	}
	return &PGRepository{pool: pool}
}

func (r *PGRepository) Create(ctx context.Context, file File) error {
	if r == nil || r.pool == nil {
		return ErrUnavailable
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO files
			(id, company_id, uploaded_by, kind, object_key, original_name, content_type,
			 size_bytes, visibility, status, public_url, source_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, ''), $12)`,
		file.ID, file.CompanyID, file.UploadedBy, string(file.Kind), file.ObjectKey,
		file.OriginalName, file.ContentType, file.SizeBytes, string(file.Visibility),
		file.Status, file.PublicURL, file.SourceURL)
	return err
}

func (r *PGRepository) Get(ctx context.Context, id uuid.UUID) (File, error) {
	if r == nil || r.pool == nil {
		return File{}, ErrUnavailable
	}
	var file File
	var kind, visibility string
	err := r.pool.QueryRow(ctx, `
		SELECT id, company_id, uploaded_by, kind, object_key, original_name, content_type,
		       size_bytes, visibility, status, COALESCE(public_url, ''), source_url, created_at
		FROM files WHERE id = $1`, id).
		Scan(&file.ID, &file.CompanyID, &file.UploadedBy, &kind, &file.ObjectKey, &file.OriginalName,
			&file.ContentType, &file.SizeBytes, &visibility, &file.Status, &file.PublicURL,
			&file.SourceURL, &file.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return File{}, ErrNotFound
		}
		return File{}, err
	}
	file.Kind = storage.Kind(kind)
	file.Visibility = storage.Visibility(visibility)
	return file, nil
}

func (r *PGRepository) MarkUploaded(ctx context.Context, id uuid.UUID, size int64, contentType string) error {
	if r == nil || r.pool == nil {
		return ErrUnavailable
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE files
		SET status = $2, size_bytes = $3, content_type = $4, updated_at = now()
		WHERE id = $1`, id, StatusUploaded, size, contentType)
	return err
}

func (r *PGRepository) MarkDeleted(ctx context.Context, id uuid.UUID) error {
	if r == nil || r.pool == nil {
		return ErrUnavailable
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE files SET status = $2, updated_at = now() WHERE id = $1`, id, StatusDeleted)
	return err
}

var _ Repository = (*PGRepository)(nil)

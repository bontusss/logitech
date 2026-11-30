package files

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/storage"
)

type memoryStore struct {
	objects      map[string]storage.ObjectInfo
	deleted      []string
	presignedGet string
}

func newMemoryStore() *memoryStore {
	return &memoryStore{objects: map[string]storage.ObjectInfo{}}
}

func (m *memoryStore) Enabled() bool { return true }
func (m *memoryStore) PresignPut(_ context.Context, _, _ string, _ time.Duration) (string, http.Header, error) {
	return "https://upload.example/put", http.Header{"Content-Type": []string{"image/png"}}, nil
}
func (m *memoryStore) PresignGet(_ context.Context, key, _ string, _ time.Duration) (string, error) {
	m.presignedGet = "https://download.example/" + key
	return m.presignedGet, nil
}
func (m *memoryStore) Put(_ context.Context, _ storage.PutOptions) error { return nil }
func (m *memoryStore) Head(_ context.Context, key string) (storage.ObjectInfo, error) {
	info, ok := m.objects[key]
	if !ok {
		return storage.ObjectInfo{}, storage.ErrMissingObject
	}
	return info, nil
}
func (m *memoryStore) Delete(_ context.Context, key string) error {
	m.deleted = append(m.deleted, key)
	delete(m.objects, key)
	return nil
}
func (m *memoryStore) PublicURL(key string) string {
	if key == "" {
		return ""
	}
	return "https://assets.example/" + key
}
func (m *memoryStore) PublicBase() string { return "https://assets.example" }

type memoryRepo struct {
	files map[uuid.UUID]File
}

func newMemoryRepo() *memoryRepo { return &memoryRepo{files: map[uuid.UUID]File{}} }

func (m *memoryRepo) Create(_ context.Context, file File) error {
	m.files[file.ID] = file
	return nil
}
func (m *memoryRepo) Get(_ context.Context, id uuid.UUID) (File, error) {
	file, ok := m.files[id]
	if !ok {
		return File{}, ErrNotFound
	}
	return file, nil
}
func (m *memoryRepo) MarkUploaded(_ context.Context, id uuid.UUID, size int64, contentType string) error {
	file := m.files[id]
	file.Status = StatusUploaded
	file.SizeBytes = size
	file.ContentType = contentType
	m.files[id] = file
	return nil
}
func (m *memoryRepo) MarkDeleted(_ context.Context, id uuid.UUID) error {
	file := m.files[id]
	file.Status = StatusDeleted
	m.files[id] = file
	return nil
}

func newTestService() (*Service, *memoryStore, *memoryRepo) {
	store := newMemoryStore()
	repo := newMemoryRepo()
	return New(store, repo), store, repo
}

func TestPresignUploadCreatesPendingFileWithPublicURL(t *testing.T) {
	service, store, repo := newTestService()
	companyID := uuid.New()

	result, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID:   &companyID,
		Kind:        storage.KindLogo,
		Filename:    "logo.png",
		ContentType: "image/png",
		SizeBytes:   2048,
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if result.File.ID == uuid.Nil {
		t.Fatal("presigned file has no id")
	}
	if result.UploadURL == "" || result.Headers.Get("Content-Type") != "image/png" {
		t.Fatalf("unexpected presign result: %+v", result)
	}
	if !strings.HasPrefix(result.File.PublicURL, "https://assets.example/public/") {
		t.Fatalf("public url = %q", result.File.PublicURL)
	}
	if got := repo.files[result.File.ID]; got.Status != StatusPending || got.CompanyID == nil {
		t.Fatalf("stored file = %+v", got)
	}
	if len(store.objects) != 0 {
		t.Fatal("presign must not upload bytes")
	}
}

func TestPresignUploadRejectsInvalidTypeAndPrivateFilesHaveNoPublicURL(t *testing.T) {
	service, _, _ := newTestService()
	companyID := uuid.New()

	if _, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindLogo, ContentType: "image/svg+xml", SizeBytes: 10,
	}); !errors.Is(err, storage.ErrInvalidType) {
		t.Fatalf("got %v, want invalid type", err)
	}

	result, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindInvoice, ContentType: "application/pdf", SizeBytes: 10,
	})
	if err != nil {
		t.Fatalf("presign invoice: %v", err)
	}
	if result.File.PublicURL != "" {
		t.Fatalf("private invoice exposed public url %q", result.File.PublicURL)
	}
	if !strings.HasPrefix(result.File.ObjectKey, "private/") {
		t.Fatalf("object key = %q", result.File.ObjectKey)
	}
}

func TestCompleteMarksUploadedAndEnforcesCompanyOwnership(t *testing.T) {
	service, store, repo := newTestService()
	companyID := uuid.New()
	other := uuid.New()
	result, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindBanner, ContentType: "image/webp", SizeBytes: 300,
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}

	if _, err := service.Complete(context.Background(), result.File.ID, &other); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("other company complete error = %v", err)
	}
	if _, err := service.Complete(context.Background(), result.File.ID, &companyID); !errors.Is(err, ErrNotUploaded) {
		t.Fatalf("missing object complete error = %v", err)
	}

	store.objects[result.File.ObjectKey] = storage.ObjectInfo{Size: 300, ContentType: "image/webp"}
	file, err := service.Complete(context.Background(), result.File.ID, &companyID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if file.Status != StatusUploaded || file.SizeBytes != 300 || repo.files[file.ID].Status != StatusUploaded {
		t.Fatalf("completed file = %+v", repo.files[file.ID])
	}
}

func TestCompleteRejectsStoredContentTypeMismatch(t *testing.T) {
	service, store, _ := newTestService()
	companyID := uuid.New()
	result, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindLogo, ContentType: "image/png", SizeBytes: 300,
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	store.objects[result.File.ObjectKey] = storage.ObjectInfo{Size: 300, ContentType: "application/pdf"}

	if _, err := service.Complete(context.Background(), result.File.ID, &companyID); !errors.Is(err, storage.ErrInvalidType) {
		t.Fatalf("got %v, want invalid type", err)
	}
	if len(store.deleted) != 1 {
		t.Fatalf("mismatched object was not removed: %v", store.deleted)
	}
}

func TestDownloadURLPresignsPrivateFilesOnly(t *testing.T) {
	service, _, repo := newTestService()
	companyID := uuid.New()

	publicFile, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindPackagePhoto, ContentType: "image/png", SizeBytes: 10,
	})
	if err != nil {
		t.Fatalf("presign public: %v", err)
	}
	url, err := service.DownloadURL(context.Background(), publicFile.File)
	if err != nil || url != publicFile.File.PublicURL {
		t.Fatalf("public download = %q, %v", url, err)
	}

	privateFile, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindDeliveryProof, ContentType: "application/pdf", SizeBytes: 10,
	})
	if err != nil {
		t.Fatalf("presign private: %v", err)
	}
	if _, err := service.DownloadURL(context.Background(), privateFile.File); !errors.Is(err, ErrNotUploaded) {
		t.Fatalf("pending private download error = %v", err)
	}
	repo.files[privateFile.File.ID] = File{
		ID: privateFile.File.ID, CompanyID: &companyID, Kind: storage.KindDeliveryProof,
		ObjectKey: privateFile.File.ObjectKey, OriginalName: "proof.pdf",
		Visibility: storage.VisibilityPrivate, Status: StatusUploaded,
	}
	url, err = service.DownloadURL(context.Background(), repo.files[privateFile.File.ID])
	if err != nil || !strings.Contains(url, "download.example") {
		t.Fatalf("private download = %q, %v", url, err)
	}
}

func TestAcceptsUploadURLOnlyForOwnPublicBase(t *testing.T) {
	service, _, _ := newTestService()
	if !service.AcceptsUploadURL("https://assets.example/public/company/logo.png") {
		t.Fatal("own public URL rejected")
	}
	for _, candidate := range []string{
		"https://res.cloudinary.com/demo/image/upload/logo.png",
		"https://assets.example.evil.test/logo.png",
		"",
	} {
		if service.AcceptsUploadURL(candidate) {
			t.Fatalf("unexpectedly accepted %q", candidate)
		}
	}
}

func TestDeleteRemovesObjectAndMarksRow(t *testing.T) {
	service, store, repo := newTestService()
	companyID := uuid.New()
	result, err := service.PresignUpload(context.Background(), PresignRequest{
		CompanyID: &companyID, Kind: storage.KindAvatar, ContentType: "image/jpeg", SizeBytes: 10,
	})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	other := uuid.New()
	if err := service.Delete(context.Background(), result.File.ID, &other); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("cross-company delete error = %v", err)
	}
	if err := service.Delete(context.Background(), result.File.ID, &companyID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if repo.files[result.File.ID].Status != StatusDeleted || len(store.deleted) != 1 {
		t.Fatalf("delete did not clean up: row=%+v deleted=%v", repo.files[result.File.ID], store.deleted)
	}
}

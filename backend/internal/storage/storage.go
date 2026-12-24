// Package storage is the object-store boundary for BOL uploads. Production uses
// Cloudflare R2 through its S3-compatible API; tests use an in-memory store.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrDisabled      = errors.New("storage: not configured")
	ErrInvalidKind   = errors.New("storage: unsupported upload kind")
	ErrInvalidType   = errors.New("storage: unsupported file type")
	ErrFileTooLarge  = errors.New("storage: file is too large")
	ErrEmptyFile     = errors.New("storage: file is empty")
	ErrMissingObject = errors.New("storage: object not found")
)

// Visibility decides whether an object is served from the public asset domain
// or only through short-lived presigned URLs.
type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
)

// Kind is one of BOL's upload categories.
type Kind string

const (
	KindLogo          Kind = "logo"
	KindFavicon       Kind = "favicon"
	KindBanner        Kind = "banner"
	KindCompanyPhoto  Kind = "company_photo"
	KindAvatar        Kind = "avatar"
	KindPackagePhoto  Kind = "package_photo"
	KindChatImage     Kind = "chat_image"
	KindDeliveryProof Kind = "delivery_proof"
	KindManifest      Kind = "manifest"
	KindInvoice       Kind = "invoice"
	KindDocument      Kind = "document"
)

// Rule describes what a kind accepts.
type Rule struct {
	Visibility Visibility
	// ContentTypes maps accepted MIME types to the stored file extension.
	ContentTypes map[string]string
	MaxBytes     int64
}

var imageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

var documentTypes = map[string]string{
	"application/pdf": ".pdf",
	"image/png":       ".png",
	"image/jpeg":      ".jpg",
	"image/webp":      ".webp",
}

var rules = map[Kind]Rule{
	KindLogo:          {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 5 << 20},
	KindFavicon:       {Visibility: VisibilityPublic, ContentTypes: map[string]string{"image/png": ".png", "image/x-icon": ".ico", "image/vnd.microsoft.icon": ".ico", "image/webp": ".webp", "image/jpeg": ".jpg"}, MaxBytes: 1 << 20},
	KindBanner:        {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 8 << 20},
	KindCompanyPhoto:  {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 8 << 20},
	KindAvatar:        {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 5 << 20},
	KindPackagePhoto:  {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 10 << 20},
	KindChatImage:     {Visibility: VisibilityPublic, ContentTypes: imageTypes, MaxBytes: 10 << 20},
	KindDeliveryProof: {Visibility: VisibilityPrivate, ContentTypes: documentTypes, MaxBytes: 15 << 20},
	KindManifest:      {Visibility: VisibilityPrivate, ContentTypes: documentTypes, MaxBytes: 20 << 20},
	KindInvoice:       {Visibility: VisibilityPrivate, ContentTypes: documentTypes, MaxBytes: 20 << 20},
	KindDocument:      {Visibility: VisibilityPrivate, ContentTypes: documentTypes, MaxBytes: 20 << 20},
}

// PublicKinds lists the kinds served from the public asset domain.
func RuleFor(kind Kind) (Rule, error) {
	rule, ok := rules[Kind(strings.ToLower(strings.TrimSpace(string(kind))))]
	if !ok {
		return Rule{}, ErrInvalidKind
	}
	return rule, nil
}

// NormalizeContentType lowercases a MIME type and drops any parameters.
func NormalizeContentType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if index := strings.IndexByte(value, ';'); index >= 0 {
		value = strings.TrimSpace(value[:index])
	}
	return value
}

// ValidateUpload checks the kind, MIME type and size, returning the extension
// to store the object under.
func ValidateUpload(kind Kind, contentType string, size int64) (string, Visibility, error) {
	rule, err := RuleFor(kind)
	if err != nil {
		return "", "", err
	}
	if size <= 0 {
		return "", "", ErrEmptyFile
	}
	if size > rule.MaxBytes {
		return "", "", fmt.Errorf("%w: %s accepts files up to %d MB", ErrFileTooLarge, kind, rule.MaxBytes/(1<<20))
	}
	extension, ok := rule.ContentTypes[NormalizeContentType(contentType)]
	if !ok {
		return "", "", fmt.Errorf("%w: %s cannot be uploaded for %s", ErrInvalidType, contentType, kind)
	}
	return extension, rule.Visibility, nil
}

// SafeFilename keeps the original name usable in download headers.
func SafeFilename(name string, fallbackExtension string) string {
	name = strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '.', r == '-', r == '_', r == ' ':
			return r
		default:
			return '-'
		}
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." {
		name = "file" + fallbackExtension
	}
	if len(name) > 120 {
		base := strings.TrimSuffix(name, filepath.Ext(name))
		extension := filepath.Ext(name)
		if len(base) > 120-len(extension) {
			base = base[:120-len(extension)]
		}
		name = base + extension
	}
	// Download filenames must not be able to inject header syntax.
	return strings.NewReplacer("\"", "", "\r", "", "\n", "").Replace(name)
}

// ObjectInfo is the stored metadata of one object.
type ObjectInfo struct {
	Size        int64
	ContentType string
}

// PutOptions describes a server-side upload.
type PutOptions struct {
	Key         string
	ContentType string
	Body        io.Reader
	Size        int64
}

// Store is the object storage boundary. Keys are always storage-relative.
type Store interface {
	// Enabled reports whether the store is configured.
	Enabled() bool
	// PresignPut returns a URL the browser can PUT the file to.
	PresignPut(ctx context.Context, key, contentType string, ttl time.Duration) (string, http.Header, error)
	// PresignGet returns a short-lived download URL.
	PresignGet(ctx context.Context, key, downloadName string, ttl time.Duration) (string, error)
	// Put uploads server-side (used by the Cloudinary migration).
	Put(ctx context.Context, opts PutOptions) error
	// Head returns object metadata.
	Head(ctx context.Context, key string) (ObjectInfo, error)
	// Delete removes an object.
	Delete(ctx context.Context, key string) error
	// PublicURL returns the custom-domain URL for a public key.
	PublicURL(key string) string
	// PublicBase returns the configured public asset origin (no trailing slash).
	PublicBase() string
}

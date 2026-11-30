// Command r2-migrate copies existing Cloudinary assets into Cloudflare R2 and
// rewrites the database references to the new public URLs.
//
//	go run ./cmd/r2-migrate -dry-run
//	go run ./cmd/r2-migrate -limit 50
//
// It is safe to rerun: assets already recorded in the files table under their
// original Cloudinary source URL are reused instead of uploaded again.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/bol-platform/backend/internal/config"
	"github.com/bol-platform/backend/internal/database"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/storage"
)

type candidate struct {
	Source    string
	CompanyID uuid.UUID
	EntityID  uuid.UUID
	Kind      storage.Kind
	URL       string
}

func main() {
	dryRun := flag.Bool("dry-run", false, "log the work without uploading or updating rows")
	limit := flag.Int("limit", 500, "maximum number of assets to process")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	_ = godotenv.Load("../.env")
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	if !cfg.R2Configured() {
		log.Error("R2 is not configured; set R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY and R2_BUCKET")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	store, err := storage.NewR2(ctx, storage.R2Config{
		AccountID:       cfg.R2AccountID,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		Bucket:          cfg.R2Bucket,
		Endpoint:        cfg.R2Endpoint,
		PublicBaseURL:   cfg.R2PublicBaseURL,
		PresignTTL:      cfg.R2PresignTTL,
	})
	if err != nil {
		log.Error("could not create the R2 client", "error", err)
		os.Exit(1)
	}

	rows, err := pool.Query(ctx, `
		SELECT source, company_id, entity_id, kind, url FROM (
			SELECT 'branding_logo' AS source, company_id, company_id AS entity_id,
			       'logo' AS kind, logo_url AS url
			FROM company_branding WHERE logo_url ILIKE '%cloudinary%'
			UNION ALL
			SELECT 'branding_favicon', company_id, company_id, 'favicon', favicon_url
			FROM company_branding WHERE favicon_url ILIKE '%cloudinary%'
			UNION ALL
			SELECT 'branding_banner', company_id, company_id, 'banner', cover_image_url
			FROM company_branding WHERE cover_image_url ILIKE '%cloudinary%'
			UNION ALL
			SELECT 'company_photo', c.id, c.id, 'company_photo', p.url
			FROM companies c, unnest(c.photo_urls) AS p(url)
			WHERE p.url ILIKE '%cloudinary%'
			UNION ALL
			SELECT 'delivery_photo', company_id, id, 'package_photo', package_photo_url
			FROM deliveries WHERE package_photo_url ILIKE '%cloudinary%'
		) candidates
		LIMIT $1`, *limit)
	if err != nil {
		log.Error("could not load Cloudinary assets", "error", err)
		os.Exit(1)
	}
	defer rows.Close()

	client := &http.Client{Timeout: 60 * time.Second}
	processed, failed := 0, 0
	for rows.Next() {
		var item candidate
		if err := rows.Scan(&item.Source, &item.CompanyID, &item.EntityID, &item.Kind, &item.URL); err != nil {
			log.Error("could not read a candidate row", "error", err)
			failed++
			continue
		}
		processed++
		if *dryRun {
			log.Info("would migrate", "source", item.Source, "kind", item.Kind, "url", item.URL)
			continue
		}
		if err := migrate(ctx, pool, store, client, item); err != nil {
			failed++
			log.Error("migration failed", "source", item.Source, "url", item.URL, "error", err)
			continue
		}
		log.Info("migrated", "source", item.Source, "kind", item.Kind)
	}
	if err := rows.Err(); err != nil {
		log.Error("could not iterate Cloudinary assets", "error", err)
		os.Exit(1)
	}
	log.Info("migration finished", "processed", processed, "failed", failed, "dry_run", *dryRun)
	if failed > 0 {
		os.Exit(1)
	}
}

func migrate(ctx context.Context, pool *pgxpool.Pool, store storage.Store, client *http.Client, item candidate) error {
	publicURL, err := ensureObject(ctx, pool, store, client, item)
	if err != nil {
		return err
	}

	switch item.Source {
	case "branding_logo":
		_, err = pool.Exec(ctx, `
			UPDATE company_branding SET logo_url = $2, updated_at = now()
			WHERE company_id = $1 AND logo_url = $3`, item.CompanyID, publicURL, item.URL)
	case "branding_favicon":
		_, err = pool.Exec(ctx, `
			UPDATE company_branding SET favicon_url = $2, updated_at = now()
			WHERE company_id = $1 AND favicon_url = $3`, item.CompanyID, publicURL, item.URL)
	case "branding_banner":
		_, err = pool.Exec(ctx, `
			UPDATE company_branding SET cover_image_url = $2, updated_at = now()
			WHERE company_id = $1 AND cover_image_url = $3`, item.CompanyID, publicURL, item.URL)
	case "company_photo":
		_, err = pool.Exec(ctx, `
			UPDATE companies SET photo_urls = array_replace(photo_urls, $2, $3), updated_at = now()
			WHERE id = $1`, item.CompanyID, item.URL, publicURL)
	case "delivery_photo":
		_, err = pool.Exec(ctx, `
			UPDATE deliveries SET package_photo_url = $3
			WHERE id = $1 AND package_photo_url = $2`, item.EntityID, item.URL, publicURL)
	default:
		return fmt.Errorf("unknown source %q", item.Source)
	}
	return err
}

func ensureObject(ctx context.Context, pool *pgxpool.Pool, store storage.Store, client *http.Client, item candidate) (string, error) {
	var key, existingURL, status string
	err := pool.QueryRow(ctx, `
		SELECT object_key, COALESCE(public_url, ''), status FROM files
		WHERE source_url = $1 AND kind = $2 AND company_id = $3
		ORDER BY created_at DESC LIMIT 1`, item.URL, string(item.Kind), item.CompanyID).
		Scan(&key, &existingURL, &status)
	switch {
	case err == nil && status == files.StatusUploaded && existingURL != "":
		return existingURL, nil
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return "", err
	}

	response, err := client.Get(item.URL)
	if err != nil {
		return "", fmt.Errorf("download asset: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download asset: unexpected status %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 25<<20))
	if err != nil {
		return "", fmt.Errorf("read asset: %w", err)
	}

	contentType, extension, visibility, err := uploadType(item.Kind, response.Header.Get("Content-Type"), body)
	if err != nil {
		return "", err
	}
	if key == "" {
		sum := sha256.Sum256([]byte(item.URL))
		key = fmt.Sprintf("%s/%s/%s/migrated-%s%s",
			visibility, item.CompanyID, item.Kind, hex.EncodeToString(sum[:8]), extension)
	}
	if err := store.Put(ctx, storage.PutOptions{
		Key:         key,
		ContentType: contentType,
		Body:        bytes.NewReader(body),
		Size:        int64(len(body)),
	}); err != nil {
		return "", err
	}
	publicURL := store.PublicURL(key)
	if publicURL == "" {
		return "", errors.New("R2_PUBLIC_BASE_URL is required to publish migrated assets")
	}

	if existingURL != "" {
		_, err = pool.Exec(ctx, `
			UPDATE files
			SET status = 'uploaded', content_type = $2, size_bytes = $3,
			    public_url = $4, updated_at = now()
			WHERE object_key = $1`, key, contentType, len(body), publicURL)
	} else {
		_, err = pool.Exec(ctx, `
			INSERT INTO files (company_id, kind, object_key, original_name, content_type,
			                   size_bytes, visibility, status, public_url, source_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'uploaded', $8, $9)`,
			item.CompanyID, string(item.Kind), key, originalName(item.URL),
			contentType, len(body), string(visibility), publicURL, item.URL)
	}
	if err != nil {
		return "", err
	}
	return publicURL, nil
}

// uploadType resolves the content type Cloudinary served. Some CDN responses
// use application/octet-stream, so fall back to sniffing the bytes.
func uploadType(kind storage.Kind, headerType string, body []byte) (string, string, storage.Visibility, error) {
	contentType := storage.NormalizeContentType(headerType)
	if extension, visibility, err := storage.ValidateUpload(kind, contentType, int64(len(body))); err == nil {
		return contentType, extension, visibility, nil
	}
	detected := storage.NormalizeContentType(http.DetectContentType(body))
	extension, visibility, err := storage.ValidateUpload(kind, detected, int64(len(body)))
	if err != nil {
		return "", "", "", err
	}
	return detected, extension, visibility, nil
}

func originalName(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "asset"
	}
	name := strings.TrimSpace(path.Base(parsed.Path))
	if name == "" || name == "." || name == "/" {
		return "asset"
	}
	return storage.SafeFilename(name, "")
}

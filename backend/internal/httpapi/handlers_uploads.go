package httpapi

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/storage"
)

type fileDTO struct {
	ID           uuid.UUID `json:"id"`
	Kind         string    `json:"kind"`
	URL          string    `json:"url,omitempty"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Visibility   string    `json:"visibility"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

func toFileDTO(file files.File) fileDTO {
	return fileDTO{
		ID:           file.ID,
		Kind:         string(file.Kind),
		URL:          file.PublicURL,
		OriginalName: file.OriginalName,
		ContentType:  file.ContentType,
		SizeBytes:    file.SizeBytes,
		Visibility:   string(file.Visibility),
		Status:       file.Status,
		CreatedAt:    file.CreatedAt,
	}
}

// presignCompanyUpload accepts upload metadata and returns a presigned PUT URL.
// The browser uploads directly to R2; no file bytes reach the API.
func (a *API) presignCompanyUpload(allowed ...storage.Kind) gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.svc.Files == nil || !a.svc.Files.Enabled() {
			fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
			return
		}
		tenant, _ := currentTenant(c)
		user, _ := currentUser(c)

		var req struct {
			Kind        string `json:"kind" binding:"required,max=40"`
			Filename    string `json:"filename" binding:"required,max=200"`
			ContentType string `json:"content_type" binding:"required,max=120"`
			SizeBytes   int64  `json:"size_bytes" binding:"required,min=1"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_upload", "Choose a file and try again.")
			return
		}
		kind := storage.Kind(strings.ToLower(strings.TrimSpace(req.Kind)))
		if !slices.Contains(allowed, kind) {
			fail(c, http.StatusBadRequest, "invalid_kind", "That upload type is not allowed here.")
			return
		}

		companyID := tenant.CompanyID
		result, err := a.svc.Files.PresignUpload(c.Request.Context(), files.PresignRequest{
			CompanyID:   &companyID,
			UserID:      &user.ID,
			Kind:        kind,
			Filename:    req.Filename,
			ContentType: req.ContentType,
			SizeBytes:   req.SizeBytes,
		})
		if err != nil {
			a.handleUploadError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"file":         toFileDTO(result.File),
			"upload_url":   result.UploadURL,
			"headers":      result.Headers,
			"expires_in":   result.ExpiresIn,
			"complete_url": "/companies/me/uploads/" + result.File.ID.String() + "/complete",
		})
	}
}

// completeCompanyUpload verifies the object landed in R2 and attaches the file
// to the company (branding image or company photo).
func (a *API) completeCompanyUpload(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if a.svc.Files == nil {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "That upload id is invalid.")
		return
	}
	file, err := a.svc.Files.Get(c.Request.Context(), id)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	if !a.canManageUploadKind(c, file.Kind) {
		fail(c, http.StatusForbidden, "permission_denied", "You do not have permission to finish this upload.")
		return
	}
	a.completeUpload(c, tenant.CompanyID)
}

// canManageUploadKind mirrors the presign permissions: brand assets need
// branding.manage, every other company file needs company.update.
func (a *API) canManageUploadKind(c *gin.Context, kind storage.Kind) bool {
	permission := "company.update"
	switch kind {
	case storage.KindLogo, storage.KindFavicon, storage.KindBanner:
		permission = "branding.manage"
	}
	return a.requesterPermissions(c)[permission]
}

func (a *API) completeUpload(c *gin.Context, companyID uuid.UUID) {
	if a.svc.Files == nil || !a.svc.Files.Enabled() {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "That upload id is invalid.")
		return
	}
	file, err := a.svc.Files.Complete(c.Request.Context(), id, &companyID)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}

	// Branding uploads update the columns the public site already reads.
	switch file.Kind {
	case storage.KindLogo, storage.KindFavicon, storage.KindBanner:
		branding, attachErr := a.attachBrandingFile(c, companyID, file)
		if attachErr != nil {
			a.handleServiceError(c, attachErr)
			return
		}
		c.JSON(http.StatusOK, gin.H{"file": toFileDTO(file), "branding": branding})
		return
	case storage.KindCompanyPhoto:
		photos, photoErr := a.appendCompanyPhoto(c, companyID, file.PublicURL)
		if photoErr != nil {
			a.handleServiceError(c, photoErr)
			return
		}
		c.JSON(http.StatusOK, gin.H{"file": toFileDTO(file), "photo_urls": photos})
		return
	}
	c.JSON(http.StatusOK, gin.H{"file": toFileDTO(file)})
}

func (a *API) attachBrandingFile(c *gin.Context, companyID uuid.UUID, file files.File) (db.CompanyBranding, error) {
	current, err := a.svc.Q.GetCompanyBranding(c.Request.Context(), companyID)
	if err != nil {
		return db.CompanyBranding{}, err
	}
	logo, favicon, cover := deref(current.LogoUrl), deref(current.FaviconUrl), deref(current.CoverImageUrl)
	switch file.Kind {
	case storage.KindLogo:
		logo = file.PublicURL
	case storage.KindFavicon:
		favicon = file.PublicURL
	case storage.KindBanner:
		cover = file.PublicURL
	}
	return a.svc.Q.UpdateCompanyBranding(c.Request.Context(), db.UpdateCompanyBrandingParams{
		CompanyID:      companyID,
		Column2:        logo,
		PrimaryColor:   current.PrimaryColor,
		SecondaryColor: current.SecondaryColor,
		Column5:        favicon,
		Column6:        cover,
		Column7:        deref(current.PublicName),
		Column8:        deref(current.Description),
		Column9:        deref(current.PwaShortName),
	})
}

func (a *API) appendCompanyPhoto(c *gin.Context, companyID uuid.UUID, url string) ([]string, error) {
	if strings.TrimSpace(url) == "" {
		return nil, errors.New("files: uploaded photo has no public URL")
	}
	var photos []string
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		UPDATE companies
		SET photo_urls = CASE
		        WHEN cardinality(photo_urls) >= 8 OR $2 = ANY(photo_urls) THEN photo_urls
		        ELSE array_append(photo_urls, $2)
		    END,
		    updated_at = now()
		WHERE id = $1
		RETURNING photo_urls`, companyID, url).Scan(&photos)
	return photos, err
}

func (a *API) deleteCompanyUpload(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if a.svc.Files == nil {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "That upload id is invalid.")
		return
	}
	file, err := a.svc.Files.Get(c.Request.Context(), id)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	if !a.canManageUploadKind(c, file.Kind) {
		fail(c, http.StatusForbidden, "permission_denied", "You do not have permission to delete this file.")
		return
	}
	if err := a.svc.Files.Delete(c.Request.Context(), id, &tenant.CompanyID); err != nil {
		a.handleUploadError(c, err)
		return
	}

	// Clear any branding or profile reference that pointed at this object.
	if file.PublicURL != "" {
		a.detachBrandingURL(c, tenant.CompanyID, file)
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (a *API) detachBrandingURL(c *gin.Context, companyID uuid.UUID, file files.File) {
	current, err := a.svc.Q.GetCompanyBranding(c.Request.Context(), companyID)
	if err == nil {
		logo, favicon, cover := deref(current.LogoUrl), deref(current.FaviconUrl), deref(current.CoverImageUrl)
		if logo == file.PublicURL {
			logo = ""
		}
		if favicon == file.PublicURL {
			favicon = ""
		}
		if cover == file.PublicURL {
			cover = ""
		}
		_, _ = a.svc.Q.UpdateCompanyBranding(c.Request.Context(), db.UpdateCompanyBrandingParams{
			CompanyID:      companyID,
			Column2:        logo,
			PrimaryColor:   current.PrimaryColor,
			SecondaryColor: current.SecondaryColor,
			Column5:        favicon,
			Column6:        cover,
			Column7:        deref(current.PublicName),
			Column8:        deref(current.Description),
			Column9:        deref(current.PwaShortName),
		})
	}
	if file.Kind == storage.KindCompanyPhoto {
		_, _ = a.svc.DB.Exec(c.Request.Context(),
			`UPDATE companies SET photo_urls = array_remove(photo_urls, $2), updated_at = now() WHERE id = $1`,
			companyID, file.PublicURL)
	}
}

// companyFile returns metadata plus a short-lived download URL for a file the
// company owns. Private documents never expose a permanent URL.
func (a *API) companyFile(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if a.svc.Files == nil {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_file", "That file id is invalid.")
		return
	}
	file, err := a.svc.Files.Get(c.Request.Context(), id)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	if file.CompanyID == nil || *file.CompanyID != tenant.CompanyID {
		fail(c, http.StatusForbidden, "file_forbidden", "You do not have access to this file.")
		return
	}
	url, err := a.svc.Files.DownloadURL(c.Request.Context(), file)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"file": toFileDTO(file), "download_url": url, "expires_in": 600})
}

// presignPublicBookingUpload lets an anonymous visitor upload a package photo
// for one provider's booking page.
func (a *API) presignPublicBookingUpload(c *gin.Context) {
	if a.svc.Files == nil || !a.svc.Files.Enabled() {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "Package photo upload is not available right now.")
		return
	}
	page, ok := a.publicBookingPageCompany(c)
	if !ok {
		return
	}
	var req struct {
		Filename    string `json:"filename" binding:"required,max=200"`
		ContentType string `json:"content_type" binding:"required,max=120"`
		SizeBytes   int64  `json:"size_bytes" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_upload", "Choose a photo and try again.")
		return
	}
	companyID := page.CompanyID
	result, err := a.svc.Files.PresignUpload(c.Request.Context(), files.PresignRequest{
		CompanyID:   &companyID,
		Kind:        storage.KindPackagePhoto,
		Filename:    req.Filename,
		ContentType: req.ContentType,
		SizeBytes:   req.SizeBytes,
	})
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"file":         toFileDTO(result.File),
		"upload_url":   result.UploadURL,
		"headers":      result.Headers,
		"expires_in":   result.ExpiresIn,
		"complete_url": "/public/book/" + c.Param("slug") + "/uploads/" + result.File.ID.String() + "/complete",
	})
}

func (a *API) completePublicBookingUpload(c *gin.Context) {
	page, ok := a.publicBookingPageCompany(c)
	if !ok {
		return
	}
	a.completeUpload(c, page.CompanyID)
}

func (a *API) publicBookingPageCompany(c *gin.Context) (db.GetPublicBookingPageRow, bool) {
	slug, reason := validateBookingPageSlug(c.Param("slug"))
	if reason != "" {
		fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
		return db.GetPublicBookingPageRow{}, false
	}
	page, err := a.svc.Q.GetPublicBookingPage(c.Request.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
			return db.GetPublicBookingPageRow{}, false
		}
		a.handleServiceError(c, err)
		return db.GetPublicBookingPageRow{}, false
	}
	return page, true
}

func (a *API) handleUploadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, storage.ErrInvalidKind):
		fail(c, http.StatusBadRequest, "invalid_kind", "That upload type is not supported.")
	case errors.Is(err, storage.ErrInvalidType):
		fail(c, http.StatusUnsupportedMediaType, "unsupported_file", "That file type is not allowed.")
	case errors.Is(err, storage.ErrFileTooLarge):
		fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "That file is too large.")
	case errors.Is(err, storage.ErrEmptyFile):
		fail(c, http.StatusBadRequest, "empty_file", "Choose a file with content.")
	case errors.Is(err, files.ErrUnavailable), errors.Is(err, storage.ErrDisabled):
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "File uploads are not configured yet.")
	case errors.Is(err, files.ErrAccessDenied):
		fail(c, http.StatusForbidden, "file_forbidden", "You do not have access to this file.")
	case errors.Is(err, files.ErrNotFound):
		fail(c, http.StatusNotFound, "file_not_found", "That file was not found.")
	case errors.Is(err, files.ErrNotUploaded):
		fail(c, http.StatusConflict, "upload_incomplete", "That upload did not finish. Try uploading the file again.")
	default:
		a.handleServiceError(c, err)
	}
}

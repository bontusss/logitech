package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/service"
)

type testimonialDTO struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	UserType  string    `json:"user_type"`
	Rating    int       `json:"rating"`
	Body      string    `json:"body"`
	Published bool      `json:"published"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func validTestimonialType(value string) bool {
	return value == "shipper" || value == "partner"
}

func (a *API) testimonialsSectionEnabled(c *gin.Context) bool {
	var enabled bool
	err := a.svc.DB.QueryRow(c.Request.Context(),
		`SELECT show_testimonials FROM platform_settings WHERE id = true`).Scan(&enabled)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not load the testimonials section setting", "error", err)
		}
		return true
	}
	return enabled
}

// publicTestimonials returns published testimonials for the homepage.
func (a *API) publicTestimonials(c *gin.Context) {
	if !a.testimonialsSectionEnabled(c) {
		c.JSON(http.StatusOK, gin.H{"enabled": false, "testimonials": []testimonialDTO{}})
		return
	}
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, name, user_type, rating, body, published, sort_order, created_at, updated_at
		FROM testimonials
		WHERE published = true
		ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := make([]testimonialDTO, 0)
	for rows.Next() {
		var item testimonialDTO
		if err := rows.Scan(&item.ID, &item.Name, &item.UserType, &item.Rating, &item.Body,
			&item.Published, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": true, "testimonials": items})
}

func (a *API) adminListTestimonials(c *gin.Context) {
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, name, user_type, rating, body, published, sort_order, created_at, updated_at
		FROM testimonials
		ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := make([]testimonialDTO, 0)
	for rows.Next() {
		var item testimonialDTO
		if err := rows.Scan(&item.ID, &item.Name, &item.UserType, &item.Rating, &item.Body,
			&item.Published, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	settings, err := a.loadPlatformSettings(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"testimonials": items, "show_testimonials": settings.ShowTestimonials})
}

func (a *API) createAdminTestimonial(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	var req struct {
		Name      string `json:"name" binding:"required,max=120"`
		UserType  string `json:"user_type" binding:"required"`
		Rating    *int   `json:"rating" binding:"required"`
		Body      string `json:"body" binding:"required,max=1000"`
		Published *bool  `json:"published"`
		SortOrder *int   `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.failTestimonialInput(c, "Enter a name, user type, rating and the testimonial text.")
		return
	}
	name := strings.TrimSpace(req.Name)
	userType := strings.TrimSpace(req.UserType)
	body := strings.TrimSpace(req.Body)
	if name == "" || body == "" || !validTestimonialType(userType) || req.Rating == nil || *req.Rating < 1 || *req.Rating > 5 {
		a.failTestimonialInput(c, "Use a name, a type of shipper or partner, a rating from 1 to 5 and the testimonial text.")
		return
	}
	published := true
	if req.Published != nil {
		published = *req.Published
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	user, _ := currentUser(c)
	var item testimonialDTO
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		INSERT INTO testimonials (name, user_type, rating, body, published, sort_order, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		RETURNING id, name, user_type, rating, body, published, sort_order, created_at, updated_at`,
		name, userType, *req.Rating, body, published, sortOrder, user.ID,
	).Scan(&item.ID, &item.Name, &item.UserType, &item.Rating, &item.Body,
		&item.Published, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.testimonial_created", EntityType: "testimonial",
		EntityID: &item.ID, Metadata: map[string]any{"name": item.Name, "user_type": item.UserType, "rating": item.Rating},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusCreated, gin.H{"testimonial": item})
}

func (a *API) updateAdminTestimonial(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_testimonial", "That testimonial id is invalid.")
		return
	}
	var req struct {
		Name      *string `json:"name"`
		UserType  *string `json:"user_type"`
		Rating    *int    `json:"rating"`
		Body      *string `json:"body"`
		Published *bool   `json:"published"`
		SortOrder *int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.failTestimonialInput(c, "Could not read the testimonial changes.")
		return
	}
	var name, userType, body *string
	if req.Name != nil {
		value := strings.TrimSpace(*req.Name)
		if value == "" {
			a.failTestimonialInput(c, "The name cannot be empty.")
			return
		}
		name = &value
	}
	if req.Body != nil {
		value := strings.TrimSpace(*req.Body)
		if value == "" {
			a.failTestimonialInput(c, "The testimonial text cannot be empty.")
			return
		}
		body = &value
	}
	if req.UserType != nil {
		value := strings.TrimSpace(*req.UserType)
		if !validTestimonialType(value) {
			a.failTestimonialInput(c, "Use a type of shipper or partner.")
			return
		}
		userType = &value
	}
	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		a.failTestimonialInput(c, "Use a rating from 1 to 5.")
		return
	}
	var item testimonialDTO
	err = a.svc.DB.QueryRow(c.Request.Context(), `
		UPDATE testimonials SET
			name = COALESCE($2, name),
			user_type = COALESCE($3, user_type),
			rating = COALESCE($4, rating),
			body = COALESCE($5, body),
			published = COALESCE($6, published),
			sort_order = COALESCE($7, sort_order),
			updated_by = $8
		WHERE id = $1
		RETURNING id, name, user_type, rating, body, published, sort_order, created_at, updated_at`,
		id, name, userType, req.Rating, body, req.Published, req.SortOrder, actorID(c),
	).Scan(&item.ID, &item.Name, &item.UserType, &item.Rating, &item.Body,
		&item.Published, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "testimonial_not_found", "That testimonial could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.testimonial_updated", EntityType: "testimonial",
		EntityID: &item.ID, Metadata: map[string]any{"name": item.Name, "published": item.Published, "rating": item.Rating},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"testimonial": item})
}

func (a *API) deleteAdminTestimonial(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_testimonial", "That testimonial id is invalid.")
		return
	}
	tag, err := a.svc.DB.Exec(c.Request.Context(), `DELETE FROM testimonials WHERE id = $1`, id)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(c, http.StatusNotFound, "testimonial_not_found", "That testimonial could not be found.")
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.testimonial_deleted", EntityType: "testimonial",
		EntityID: &id, IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (a *API) failTestimonialInput(c *gin.Context, message string) {
	fail(c, http.StatusBadRequest, "invalid_testimonial", message)
}

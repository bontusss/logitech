package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/turnstile"
)

var partnershipEmailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

var partnershipCategories = map[string]bool{
	"ecommerce_retail":         true,
	"business_associations":    true,
	"logistics_infrastructure": true,
	"financial_insurance":      true,
	"technology":               true,
	"institutional":            true,
	"media_marketing":          true,
}

var partnershipOrganisationTypes = map[string]bool{
	"company":     true,
	"association": true,
	"government":  true,
	"ngo":         true,
	"education":   true,
	"media":       true,
	"technology":  true,
	"other":       true,
}

type partnershipEnquiryDTO struct {
	ID                  uuid.UUID `json:"id"`
	OrganisationName    string    `json:"organisation_name"`
	ContactName         string    `json:"contact_name"`
	BusinessEmail       string    `json:"business_email"`
	Phone               string    `json:"phone"`
	OrganisationType    string    `json:"organisation_type"`
	Website             *string   `json:"website"`
	PartnershipCategory string    `json:"partnership_category"`
	Message             string    `json:"message"`
	Status              string    `json:"status"`
	AdminNote           string    `json:"admin_note"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func phoneDigits(value string) int {
	count := 0
	for _, r := range value {
		if r >= '0' && r <= '9' {
			count++
		}
	}
	return count
}

func normalizeOptionalWebsite(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", true
	}
	if len(value) > 300 {
		return "", false
	}
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		value = "https://" + value
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || !strings.Contains(parsed.Host, ".") {
		return "", false
	}
	return value, true
}

// submitPartnershipEnquiry accepts a public partnership enquiry, checks it and
// stores it for the admin team. Turnstile and the route rate limit guard it
// against spam; a hidden honeypot field catches simple bots.
func (a *API) submitPartnershipEnquiry(c *gin.Context) {
	if !a.requireHuman(c, turnstile.ActionPartnershipEnquiry) {
		return
	}
	var req struct {
		OrganisationName    string `json:"organisation_name"`
		ContactName         string `json:"contact_name"`
		BusinessEmail       string `json:"business_email"`
		Phone               string `json:"phone"`
		OrganisationType    string `json:"organisation_type"`
		Website             string `json:"website"`
		PartnershipCategory string `json:"partnership_category"`
		Message             string `json:"message"`
		// Honeypot: real users never fill this hidden field.
		Honeypot string `json:"company_fax"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Check the form and try again.")
		return
	}
	if strings.TrimSpace(req.Honeypot) != "" {
		// Pretend it worked so bots do not learn to skip the field.
		c.JSON(http.StatusCreated, gin.H{"enquiry": gin.H{
			"id":         uuid.NewString(),
			"created_at": time.Now().UTC(),
		}})
		return
	}

	organisationName := strings.TrimSpace(req.OrganisationName)
	contactName := strings.TrimSpace(req.ContactName)
	email := strings.ToLower(strings.TrimSpace(req.BusinessEmail))
	phone := strings.TrimSpace(req.Phone)
	organisationType := strings.TrimSpace(req.OrganisationType)
	category := strings.TrimSpace(req.PartnershipCategory)
	message := strings.TrimSpace(req.Message)

	switch {
	case len(organisationName) < 2 || len(organisationName) > 160:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Enter your organisation name.")
		return
	case len(contactName) < 2 || len(contactName) > 120:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Enter the name of the contact person.")
		return
	case len(email) > 254 || !partnershipEmailPattern.MatchString(email):
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Enter a valid business email address.")
		return
	case len(phone) > 30 || phoneDigits(phone) < 7 || phoneDigits(phone) > 15:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Enter a valid phone number.")
		return
	case !partnershipOrganisationTypes[organisationType]:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Choose your organisation type.")
		return
	case !partnershipCategories[category]:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Choose a partnership category.")
		return
	case len(message) < 20:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Describe the proposed collaboration in at least 20 characters.")
		return
	case len(message) > 3000:
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Keep the message under 3000 characters.")
		return
	}
	website, ok := normalizeOptionalWebsite(req.Website)
	if !ok {
		fail(c, http.StatusBadRequest, "invalid_enquiry", "Enter a valid website address, or leave it empty.")
		return
	}
	var websiteValue *string
	if website != "" {
		websiteValue = &website
	}

	var id uuid.UUID
	var createdAt time.Time
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		INSERT INTO partnership_enquiries
			(organisation_name, contact_name, business_email, phone, organisation_type,
			 website, partnership_category, message, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at`,
		organisationName, contactName, email, phone, organisationType,
		websiteValue, category, message, c.ClientIP(), c.Request.UserAgent(),
	).Scan(&id, &createdAt)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"enquiry": gin.H{
		"id":         id,
		"created_at": createdAt,
	}})
}

func (a *API) adminListPartnershipEnquiries(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && status != "new" && status != "in_review" && status != "closed" {
		status = ""
	}
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, organisation_name, contact_name, business_email::text, phone,
		       organisation_type, website, partnership_category, message, status,
		       admin_note, created_at, updated_at
		FROM partnership_enquiries
		WHERE ($1 = '' OR $2 = '' OR status = $2)
		  AND (
			$1 = ''
			OR organisation_name ILIKE '%' || $1 || '%'
			OR contact_name ILIKE '%' || $1 || '%'
			OR business_email::text ILIKE '%' || $1 || '%'
			OR message ILIKE '%' || $1 || '%'
		  )
		ORDER BY (status = 'new') DESC, created_at DESC
		LIMIT 200`, q, status)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := make([]partnershipEnquiryDTO, 0)
	for rows.Next() {
		var item partnershipEnquiryDTO
		if err := rows.Scan(
			&item.ID, &item.OrganisationName, &item.ContactName, &item.BusinessEmail, &item.Phone,
			&item.OrganisationType, &item.Website, &item.PartnershipCategory, &item.Message,
			&item.Status, &item.AdminNote, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enquiries": items})
}

func (a *API) adminUpdatePartnershipEnquiry(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_enquiry", "That enquiry id is invalid.")
		return
	}
	var req struct {
		Status    string `json:"status" binding:"required"`
		AdminNote string `json:"admin_note" binding:"max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Send a status and an optional note.")
		return
	}
	status := strings.TrimSpace(req.Status)
	switch status {
	case "new", "in_review", "closed":
	default:
		fail(c, http.StatusBadRequest, "invalid_input", "Choose new, in review or closed.")
		return
	}
	note := strings.TrimSpace(req.AdminNote)
	var item partnershipEnquiryDTO
	err = a.svc.DB.QueryRow(c.Request.Context(), `
		UPDATE partnership_enquiries
		SET status = $2, admin_note = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, organisation_name, contact_name, business_email::text, phone,
		          organisation_type, website, partnership_category, message, status,
		          admin_note, created_at, updated_at`,
		id, status, note,
	).Scan(
		&item.ID, &item.OrganisationName, &item.ContactName, &item.BusinessEmail, &item.Phone,
		&item.OrganisationType, &item.Website, &item.PartnershipCategory, &item.Message,
		&item.Status, &item.AdminNote, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "enquiry_not_found", "That enquiry could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.partnership_enquiry_updated", EntityType: "partnership_enquiry",
		EntityID: &item.ID, Metadata: map[string]any{"status": item.Status, "organisation_name": item.OrganisationName},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"enquiry": item})
}

package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/service"
)

// adminOverview returns everything the platform administration dashboard needs
// in a single read: marketplace customers, provider companies and staff
// accounts, plus analytics stats.
func (a *API) adminOverview(c *gin.Context) {
	customers, err := a.svc.Q.ListCustomerAccounts(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	providers, err := a.svc.Q.ListProviderCompanies(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	admins, err := a.svc.Q.ListPlatformAdmins(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	from, to, err := adminAnalyticsRange(c)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_range", err.Error())
		return
	}

	// Marketplace, growth and operational analytics. A failure here should not
	// hide the approval queues, so it is returned as null and logged.
	analytics, err := a.svc.AdminAnalytics(c.Request.Context(), from, to)
	if err != nil {
		a.log.Error("could not load admin analytics", "error", err)
		analytics = nil
	}

	c.JSON(http.StatusOK, gin.H{
		"customers": customers,
		"providers": providers,
		"admins":    admins,
		"analytics": analytics,
	})
}

// adminAnalyticsRange resolves the from/to query parameters into a start and an
// exclusive end in the platform's operating timezone. With no parameters the
// range is the current month to date.
func adminAnalyticsRange(c *gin.Context) (time.Time, time.Time, error) {
	loc, err := time.LoadLocation("Africa/Lagos")
	if err != nil {
		loc = time.FixedZone("WAT", 3600)
	}
	now := time.Now().In(loc)
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)

	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		parsed, parseErr := time.ParseInLocation("2006-01-02", raw, loc)
		if parseErr != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("from must be a date in YYYY-MM-DD format")
		}
		from = parsed
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		parsed, parseErr := time.ParseInLocation("2006-01-02", raw, loc)
		if parseErr != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("to must be a date in YYYY-MM-DD format")
		}
		to = parsed
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("from must be on or before to")
	}
	if to.Sub(from) > 731*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("select a range of two years or less")
	}

	return from, to.AddDate(0, 0, 1), nil
}

var adminBusinessStatuses = map[string]bool{
	"pending":      true,
	"under_review": true,
	"verified":     true,
	"rejected":     true,
	"suspended":    true,
}

// listAdminBusinesses powers the business management directory.
func (a *API) listAdminBusinesses(c *gin.Context) {
	search := strings.TrimSpace(c.Query("q"))
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !adminBusinessStatuses[status] {
		fail(c, http.StatusBadRequest, "invalid_status", "Choose a valid business status.")
		return
	}

	businesses, err := a.svc.Q.ListAdminBusinesses(c.Request.Context(), db.ListAdminBusinessesParams{
		Search: search,
		Status: status,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"businesses": businesses})
}

type adminBusinessOwnerDTO struct {
	ID              uuid.UUID  `json:"id"`
	FullName        string     `json:"full_name"`
	Email           string     `json:"email"`
	Phone           *string    `json:"phone"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	LastLoginAt     *time.Time `json:"last_login_at"`
}

// adminBusinessDetail returns the profile, owner, settings, branding and
// branches an administrator needs to review or support one business.
func (a *API) adminBusinessDetail(c *gin.Context) {
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_business", "That business id is invalid.")
		return
	}

	company, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	owner, err := a.svc.Q.GetUserByID(c.Request.Context(), company.OwnerUserID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	var settings *db.CompanySetting
	if record, err := a.svc.Q.GetCompanySettings(c.Request.Context(), companyID); err == nil {
		settings = &record
	}
	var branding *db.CompanyBranding
	if record, err := a.svc.Q.GetCompanyBranding(c.Request.Context(), companyID); err == nil {
		branding = &record
	}
	subdomain := ""
	if record, err := a.svc.Q.GetSubdomainByCompany(c.Request.Context(), companyID); err == nil {
		subdomain = record.Subdomain
	}

	branches, err := a.svc.Q.ListBranches(c.Request.Context(), db.ListBranchesParams{
		CompanyID: companyID,
		Column2:   "",
		Column3:   "",
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	branchList := make([]branchDTO, 0, len(branches))
	for _, branch := range branches {
		branchList = append(branchList, toBranchDTO(branch))
	}
	members, err := a.svc.Q.ListCompanyMembers(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	stats, err := a.svc.Q.GetAdminBusinessDeliveryStats(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"company": toCompanyDTO(company),
		"owner": adminBusinessOwnerDTO{
			ID:              owner.ID,
			FullName:        owner.FullName,
			Email:           owner.Email,
			Phone:           owner.Phone,
			Status:          owner.Status,
			EmailVerifiedAt: owner.EmailVerifiedAt,
			CreatedAt:       owner.CreatedAt,
			LastLoginAt:     owner.LastLoginAt,
		},
		"settings":  settings,
		"branding":  branding,
		"subdomain": subdomain,
		"branches":  branchList,
		"members":   members,
		"stats":     stats,
	})
}

func (a *API) suspendBusiness(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_business", "That business id is invalid.")
		return
	}
	company, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	updated, err := a.svc.Q.SetCompanyStatus(c.Request.Context(), db.SetCompanyStatusParams{
		ID:               companyID,
		Status:           "suspended",
		OnboardingStatus: company.OnboardingStatus,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.sendBusinessStatusEmail(c, updated, "suspended")
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:   actorID(c),
		CompanyID: &companyID,
		Action:    "admin.business_suspended",
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"company": toCompanyDTO(updated)})
}

func (a *API) activateBusiness(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_business", "That business id is invalid.")
		return
	}
	if _, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID); err != nil {
		a.handleServiceError(c, err)
		return
	}

	updated, err := a.svc.Q.SetCompanyStatus(c.Request.Context(), db.SetCompanyStatusParams{
		ID:               companyID,
		Status:           "verified",
		OnboardingStatus: "complete",
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.sendBusinessStatusEmail(c, updated, "reactivated")
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:   actorID(c),
		CompanyID: &companyID,
		Action:    "admin.business_activated",
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"company": toCompanyDTO(updated)})
}

func (a *API) setAdminBranchStatus(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_business", "That business id is invalid.")
		return
	}
	branchID, err := uuid.Parse(c.Param("branchId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_branch", "That branch id is invalid.")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=active inactive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Choose active or inactive for the branch.")
		return
	}

	branch, err := a.svc.Q.SetBranchStatus(c.Request.Context(), db.SetBranchStatusParams{
		ID:        branchID,
		CompanyID: companyID,
		Status:    req.Status,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &companyID,
		Action:     "admin.branch_status_changed",
		EntityType: "branch",
		EntityID:   &branchID,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Metadata:   map[string]any{"status": req.Status},
	})
	c.JSON(http.StatusOK, gin.H{"branch": toBranchDTO(branch)})
}

// sendBusinessStatusEmail notifies the owner after a lifecycle change. A mail
// failure is logged and never rolls back the administrative action.
func (a *API) sendBusinessStatusEmail(c *gin.Context, company db.Company, status string) {
	owner, err := a.svc.Q.GetUserByID(c.Request.Context(), company.OwnerUserID)
	if err != nil {
		a.svc.Log.Warn("could not load the business owner for a status email", "company_id", company.ID, "error", err)
		return
	}

	switch status {
	case "suspended":
		err = a.svc.Mailer.SendProviderSuspended(c.Request.Context(), owner.Email, owner.FullName, company.Name)
	case "reactivated":
		err = a.svc.Mailer.SendProviderReactivated(c.Request.Context(), owner.Email, owner.FullName, company.Name)
	}
	if err != nil {
		a.svc.Log.Warn("could not send the business status email", "company_id", company.ID, "status", status, "error", err)
	}
}

// updateAdminBusiness edits the profile details of a provider business.
func (a *API) updateAdminBusiness(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_business", "That business id is invalid.")
		return
	}

	var req struct {
		Name            string `json:"name" binding:"required,max=200"`
		BusinessEmail   string `json:"business_email" binding:"required,email,max=254"`
		Phone           string `json:"phone" binding:"required,max=40"`
		CACBusinessName string `json:"cac_business_name" binding:"max=200"`
		City            string `json:"city" binding:"max=120"`
		State           string `json:"state" binding:"max=120"`
		Address         string `json:"address" binding:"max=300"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Check the business name, email, phone and address.")
		return
	}

	if _, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "business_not_found", "That business could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.BusinessEmail))
	phone := strings.TrimSpace(req.Phone)
	if name == "" {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter a business name.")
		return
	}

	if _, err := a.svc.DB.Exec(c.Request.Context(), `
		UPDATE companies
		SET name = $2,
		    business_email = $3,
		    phone = $4,
		    cac_business_name = NULLIF($5, ''),
		    city = NULLIF($6, ''),
		    state = NULLIF($7, ''),
		    address = NULLIF($8, ''),
		    updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		companyID, name, email, phone,
		strings.TrimSpace(req.CACBusinessName), strings.TrimSpace(req.City),
		strings.TrimSpace(req.State), strings.TrimSpace(req.Address),
	); err != nil {
		a.handleServiceError(c, err)
		return
	}

	updated, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &companyID,
		Action:     "admin.business_updated",
		EntityType: "company",
		EntityID:   &companyID,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Metadata: map[string]any{
			"name":           updated.Name,
			"business_email": updated.BusinessEmail,
			"phone":          updated.Phone,
		},
	})

	c.JSON(http.StatusOK, gin.H{"company": toCompanyDTO(updated)})
}

// updateAdminCustomer edits the profile details of a marketplace customer.
func (a *API) updateAdminCustomer(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	customerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_customer", "That customer id is invalid.")
		return
	}

	var req struct {
		FullName string `json:"full_name" binding:"required,max=120"`
		Phone    string `json:"phone" binding:"max=40"`
		Status   string `json:"status" binding:"required,oneof=active suspended"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Check the customer name, phone and status.")
		return
	}

	customer, err := a.svc.Q.GetUserByID(c.Request.Context(), customerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "customer_not_found", "That customer could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if customer.AccountType != "customer" {
		fail(c, http.StatusNotFound, "customer_not_found", "That customer could not be found.")
		return
	}

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter the customer name.")
		return
	}

	var updated adminCustomerDTO
	err = a.svc.DB.QueryRow(c.Request.Context(), `
		UPDATE users
		SET full_name = $2,
		    phone = NULLIF($3, ''),
		    status = $4,
		    updated_at = now()
		WHERE id = $1 AND account_type = 'customer' AND deleted_at IS NULL
		RETURNING id, email, full_name, phone, status, email_verified_at, created_at, last_login_at`,
		customerID, fullName, strings.TrimSpace(req.Phone), req.Status,
	).Scan(
		&updated.ID, &updated.Email, &updated.FullName, &updated.Phone,
		&updated.Status, &updated.EmailVerifiedAt, &updated.CreatedAt, &updated.LastLoginAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "customer_not_found", "That customer could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		Action:     "admin.customer_updated",
		EntityType: "user",
		EntityID:   &customerID,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Metadata: map[string]any{
			"full_name": updated.FullName,
			"status":    updated.Status,
		},
	})

	c.JSON(http.StatusOK, gin.H{"customer": updated})
}

type adminCustomerDTO struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	FullName        string     `json:"full_name"`
	Phone           *string    `json:"phone"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	LastLoginAt     *time.Time `json:"last_login_at"`
}

type adminActivityLogDTO struct {
	ID          uuid.UUID       `json:"id"`
	Action      string          `json:"action"`
	EntityType  *string         `json:"entity_type"`
	EntityID    *uuid.UUID      `json:"entity_id"`
	Metadata    json.RawMessage `json:"metadata"`
	IP          *string         `json:"ip"`
	CreatedAt   time.Time       `json:"created_at"`
	ActorID     *uuid.UUID      `json:"actor_id"`
	ActorName   *string         `json:"actor_name"`
	ActorEmail  *string         `json:"actor_email"`
	ActorRole   *string         `json:"actor_role"`
	CompanyID   *uuid.UUID      `json:"company_id"`
	CompanyName *string         `json:"company_name"`
}

// listAdminActivityLogs lists audit log entries for the platform admins,
// newest first, with the actor and company names resolved.
func (a *API) listAdminActivityLogs(c *gin.Context) {
	limit := 100
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 200 {
		limit = 200
	}
	offset := 0
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	action := strings.TrimSpace(c.Query("action"))
	search := strings.TrimSpace(c.Query("q"))

	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT al.id, al.action, al.entity_type, al.entity_id, al.metadata, al.ip, al.created_at,
		       al.actor_user_id, u.full_name, u.email, u.platform_role,
		       al.company_id, c.name
		FROM audit_logs al
		LEFT JOIN users u ON u.id = al.actor_user_id
		LEFT JOIN companies c ON c.id = al.company_id
		WHERE ($1::text = '' OR al.action ILIKE $1 || '%')
		  AND ($2::text = ''
		    OR al.action ILIKE '%' || $2 || '%'
		    OR COALESCE(u.email::text, '') ILIKE '%' || $2 || '%'
		    OR COALESCE(u.full_name, '') ILIKE '%' || $2 || '%'
		    OR COALESCE(c.name, '') ILIKE '%' || $2 || '%')
		ORDER BY al.created_at DESC, al.id DESC
		LIMIT $3 OFFSET $4`, action, search, limit+1, offset)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()

	logs := make([]adminActivityLogDTO, 0, limit)
	hasMore := false
	for rows.Next() {
		if len(logs) == limit {
			hasMore = true
			break
		}
		var entry adminActivityLogDTO
		var metadata []byte
		if err := rows.Scan(
			&entry.ID, &entry.Action, &entry.EntityType, &entry.EntityID, &metadata,
			&entry.IP, &entry.CreatedAt,
			&entry.ActorID, &entry.ActorName, &entry.ActorEmail, &entry.ActorRole,
			&entry.CompanyID, &entry.CompanyName,
		); err != nil {
			a.handleServiceError(c, err)
			return
		}
		if len(metadata) == 0 {
			metadata = []byte("{}")
		}
		entry.Metadata = json.RawMessage(metadata)
		logs = append(logs, entry)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":     logs,
		"limit":    limit,
		"offset":   offset,
		"has_more": hasMore,
	})
}

func requireAdminWrite(c *gin.Context) bool {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return false
	}
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts have read-only access.")
		return false
	}
	return true
}

func (a *API) approveProvider(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot approve providers.")
		return
	}

	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_provider", "That provider id is invalid.")
		return
	}

	var req struct {
		FoundingPartner bool `json:"founding_partner"`
	}
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_input", "Check the approval options you sent.")
			return
		}
	}
	foundingMonths := 0
	var settings platformSettings
	if req.FoundingPartner {
		loaded, err := a.loadPlatformSettings(c.Request.Context())
		if err != nil {
			a.handleServiceError(c, err)
			return
		}
		if loaded.FoundingPartnerMonths < 1 {
			fail(c, http.StatusBadRequest, "founding_months_missing", "Set the founding partner duration in commission settings before marking a founding partner.")
			return
		}
		settings = loaded
		foundingMonths = settings.FoundingPartnerMonths
	}

	company, err := a.svc.Q.ApproveCompany(c.Request.Context(), companyID)
	if err != nil {
		fail(c, http.StatusNotFound, "provider_not_found", "That provider could not be found.")
		return
	}
	if req.FoundingPartner {
		if _, err := a.svc.DB.Exec(c.Request.Context(), `
			UPDATE companies
			SET founding_partner = true,
			    founding_partner_until = COALESCE(verified_at, now()) + make_interval(months => $2),
			    updated_at = now()
			WHERE id = $1`, companyID, foundingMonths); err != nil {
			a.handleServiceError(c, err)
			return
		}
		if updated, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID); err == nil {
			company = updated
		}
	}

	if owner, err := a.svc.Q.GetUserByID(c.Request.Context(), company.OwnerUserID); err != nil {
		a.svc.Log.Warn("could not load the provider owner for the approval email", "company_id", company.ID, "error", err)
	} else {
		var mailErr error
		if req.FoundingPartner {
			start := time.Now()
			if company.VerifiedAt != nil {
				start = *company.VerifiedAt
			}
			end := start.AddDate(0, foundingMonths, 0)
			if company.FoundingPartnerUntil != nil {
				end = *company.FoundingPartnerUntil
			}
			monthLabel := "months"
			if foundingMonths == 1 {
				monthLabel = "month"
			}
			period := fmt.Sprintf("%d %s, from %s to %s", foundingMonths, monthLabel, start.Format("2 January 2006"), end.Format("2 January 2006"))
			mailErr = a.svc.Mailer.SendFoundingPartnerApproved(c.Request.Context(), owner.Email, owner.FullName, company.Name, formatCommissionBPS(settings.FoundingPartnerCommissionBPS), period)
		} else {
			mailErr = a.svc.Mailer.SendProviderApproved(c.Request.Context(), owner.Email, owner.FullName, company.Name)
		}
		if mailErr != nil {
			a.svc.Log.Warn("could not send the provider approval email", "company_id", company.ID, "error", mailErr)
		}
		if err := a.svc.Mailer.CompleteProviderOnboarding(c.Request.Context(), owner.Email); err != nil {
			a.svc.Log.Warn("could not end provider onboarding reminders", "company_id", company.ID, "error", err)
		}
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:   actorID(c),
		CompanyID: &company.ID,
		Action:    "admin.provider_approved",
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Metadata:  map[string]any{"founding_partner": req.FoundingPartner, "founding_partner_months": foundingMonths},
	})

	c.JSON(http.StatusOK, gin.H{"company": toCompanyDTO(company)})
}

// setAdminFoundingPartner marks or unmarks an already verified business as a
// founding partner. Approval and this step are separate so an admin can change
// their mind after approving.
func (a *API) setAdminFoundingPartner(c *gin.Context) {
	if !requireAdminWrite(c) {
		return
	}
	companyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_provider", "That provider id is invalid.")
		return
	}
	var req struct {
		FoundingPartner bool `json:"founding_partner"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Send whether this business is a founding partner.")
		return
	}
	company, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID)
	if err != nil || company.DeletedAt != nil {
		if errors.Is(err, pgx.ErrNoRows) || company.DeletedAt != nil {
			fail(c, http.StatusNotFound, "provider_not_found", "That provider could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if company.Status != "verified" {
		fail(c, http.StatusConflict, "provider_not_verified", "Approve the business first, then mark it as a founding partner.")
		return
	}

	foundingMonths := 0
	var settings platformSettings
	if req.FoundingPartner {
		loaded, err := a.loadPlatformSettings(c.Request.Context())
		if err != nil {
			a.handleServiceError(c, err)
			return
		}
		if loaded.FoundingPartnerMonths < 1 {
			fail(c, http.StatusBadRequest, "founding_months_missing", "Set the founding partner duration in commission settings before marking a founding partner.")
			return
		}
		settings = loaded
		foundingMonths = settings.FoundingPartnerMonths
		if _, err := a.svc.DB.Exec(c.Request.Context(), `
			UPDATE companies
			SET founding_partner = true,
			    founding_partner_until = COALESCE(verified_at, now()) + make_interval(months => $2),
			    updated_at = now()
			WHERE id = $1 AND deleted_at IS NULL`, companyID, foundingMonths); err != nil {
			a.handleServiceError(c, err)
			return
		}
	} else {
		if _, err := a.svc.DB.Exec(c.Request.Context(), `
			UPDATE companies
			SET founding_partner = false,
			    founding_partner_until = NULL,
			    updated_at = now()
			WHERE id = $1 AND deleted_at IS NULL`, companyID); err != nil {
			a.handleServiceError(c, err)
			return
		}
	}
	updated, err := a.svc.Q.GetCompanyByID(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	if req.FoundingPartner && updated.VerifiedAt != nil {
		if owner, err := a.svc.Q.GetUserByID(c.Request.Context(), updated.OwnerUserID); err == nil {
			start := time.Now()
			if updated.VerifiedAt != nil {
				start = *updated.VerifiedAt
			}
			end := start.AddDate(0, foundingMonths, 0)
			if updated.FoundingPartnerUntil != nil {
				end = *updated.FoundingPartnerUntil
			}
			monthLabel := "months"
			if foundingMonths == 1 {
				monthLabel = "month"
			}
			period := fmt.Sprintf("%d %s, from %s to %s", foundingMonths, monthLabel, start.Format("2 January 2006"), end.Format("2 January 2006"))
			if mailErr := a.svc.Mailer.SendFoundingPartnerApproved(c.Request.Context(), owner.Email, owner.FullName, updated.Name, formatCommissionBPS(settings.FoundingPartnerCommissionBPS), period); mailErr != nil {
				a.svc.Log.Warn("could not send the founding partner email", "company_id", updated.ID, "error", mailErr)
			}
		}
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &updated.ID,
		Action:     "admin.provider_founding_partner_updated",
		EntityType: "company",
		EntityID:   &updated.ID,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Metadata:   map[string]any{"founding_partner": req.FoundingPartner, "founding_partner_months": foundingMonths, "founding_partner_until": updated.FoundingPartnerUntil},
	})
	c.JSON(http.StatusOK, gin.H{"company": toCompanyDTO(updated)})
}

func (a *API) createPlatformAdmin(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email,max=254"`
		Role  string `json:"role" binding:"required,oneof=admin support"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter an email and role for the admin.")
		return
	}

	user, err := a.svc.CreatePlatformAdmin(c.Request.Context(), service.PlatformAdminInput{
		Email: strings.TrimSpace(req.Email),
		Role:  req.Role,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:   actorID(c),
		Action:    "admin.created",
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Metadata:  map[string]any{"email": user.Email, "role": req.Role},
	})

	c.JSON(http.StatusCreated, gin.H{
		"admin": gin.H{
			"id":            user.ID,
			"email":         user.Email,
			"full_name":     user.FullName,
			"platform_role": user.PlatformRole,
			"status":        user.Status,
			"created_at":    user.CreatedAt,
		},
	})
}

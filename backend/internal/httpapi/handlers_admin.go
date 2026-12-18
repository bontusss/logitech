package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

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

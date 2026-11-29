package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/billing"
	"github.com/bol-platform/backend/internal/service"
)

func (a *API) adminBillingPlans(c *gin.Context) {
	plans, err := a.svc.Billing.ListPlans(c.Request.Context(), "", false)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

type billingPlanInput struct {
	Code            string               `json:"code"`
	Audience        string               `json:"audience"`
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	PriceAmount     string               `json:"price_amount"`
	Currency        string               `json:"currency"`
	BillingInterval string               `json:"billing_interval"`
	IntervalCount   int                  `json:"interval_count"`
	TrialDays       int                  `json:"trial_days"`
	Features        []string             `json:"features"`
	Entitlements    billing.Entitlements `json:"entitlements"`
	IsActive        *bool                `json:"is_active"`
	SortOrder       int                  `json:"sort_order"`
}

func (a *API) adminUpsertBillingPlan(c *gin.Context) {
	var req billingPlanInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_plan", "Check the plan fields.")
		return
	}
	req.Code = strings.ToLower(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)
	req.Audience = strings.TrimSpace(req.Audience)
	if req.Code == "" || req.Name == "" ||
		(req.Audience != billing.AudienceCustomer && req.Audience != billing.AudienceProvider) {
		fail(c, http.StatusBadRequest, "invalid_plan", "A code, name and audience are required.")
		return
	}
	if req.Currency == "" {
		req.Currency = "NGN"
	}
	req.Currency = strings.ToUpper(req.Currency)
	if len(req.Currency) != 3 {
		fail(c, http.StatusBadRequest, "invalid_currency", "Use a three-letter currency code.")
		return
	}
	if req.BillingInterval == "" {
		req.BillingInterval = "month"
	}
	if req.BillingInterval != "month" && req.BillingInterval != "year" {
		fail(c, http.StatusBadRequest, "invalid_interval", "Billing interval must be month or year.")
		return
	}
	if req.IntervalCount <= 0 {
		req.IntervalCount = 1
	}
	if req.PriceAmount == "" {
		req.PriceAmount = "0.00"
	}
	price, err := strconv.ParseFloat(req.PriceAmount, 64)
	if err != nil || price < 0 {
		fail(c, http.StatusBadRequest, "invalid_price", "Enter a valid non-negative price.")
		return
	}
	req.PriceAmount = strconv.FormatFloat(price, 'f', 2, 64)
	features, _ := json.Marshal(req.Features)
	if req.Features == nil {
		features = []byte("[]")
	}
	if req.Entitlements == nil {
		req.Entitlements = billing.Entitlements{}
	}
	entitlements, _ := json.Marshal(req.Entitlements)
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}

	var planID uuid.UUID
	err = a.svc.DB.QueryRow(c.Request.Context(), `
		INSERT INTO billing_plans
			(code, audience, name, description, price_amount, currency, billing_interval,
			 interval_count, trial_days, features, entitlements, is_free, is_active, sort_order)
		VALUES ($1, $2, $3, $4, $5::numeric, $6, $7, $8, $9, $10, $11, $5::numeric = 0, $12, $13)
		ON CONFLICT (code) DO UPDATE SET
			audience = EXCLUDED.audience, name = EXCLUDED.name,
			description = EXCLUDED.description, price_amount = EXCLUDED.price_amount,
			currency = EXCLUDED.currency, billing_interval = EXCLUDED.billing_interval,
			interval_count = EXCLUDED.interval_count, trial_days = EXCLUDED.trial_days,
			features = EXCLUDED.features, entitlements = EXCLUDED.entitlements,
			is_free = EXCLUDED.is_free, is_active = EXCLUDED.is_active,
			sort_order = EXCLUDED.sort_order, updated_at = now()
		RETURNING id`,
		req.Code, req.Audience, req.Name, req.Description, req.PriceAmount, req.Currency,
		req.BillingInterval, req.IntervalCount, req.TrialDays, string(features), string(entitlements),
		active, req.SortOrder,
	).Scan(&planID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.billing_plan_saved", EntityType: "billing_plan",
		EntityID: &planID, Metadata: map[string]any{"code": req.Code},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"id": planID, "code": req.Code})
}

func (a *API) adminSyncBillingPlan(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	plan, err := a.svc.Billing.SyncProduct(c.Request.Context(), code)
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.billing_plan_synced", EntityType: "billing_plan",
		EntityID: &plan.ID, Metadata: map[string]any{"code": code, "product_id": plan.BachsProductID},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func (a *API) adminBillingSubscriptions(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	query := `
		SELECT s.id, s.company_id, s.user_id, s.status, s.provider, s.currency,
		       s.amount::text, s.next_billed_at, s.cancel_at_period_end, s.grace_until,
		       p.code, p.name,
		       COALESCE(c.name, u.full_name, '') AS account_name,
		       COALESCE(c.business_email::text, u.email::text, '') AS account_email
		FROM billing_subscriptions s
		JOIN billing_plans p ON p.id = s.plan_id
		LEFT JOIN companies c ON c.id = s.company_id
		LEFT JOIN users u ON u.id = s.user_id`
	args := []any{}
	if status != "" {
		query += " WHERE s.status = $1"
		args = append(args, status)
	}
	query += " ORDER BY s.updated_at DESC LIMIT 100"
	rows, err := a.svc.DB.Query(c.Request.Context(), query, args...)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id uuid.UUID
		var companyID, userID *uuid.UUID
		var state, provider, currency, amount, planCode, planName, accountName, accountEmail string
		var nextBilled, graceUntil *time.Time
		var cancelAtPeriodEnd bool
		if err := rows.Scan(&id, &companyID, &userID, &state, &provider, &currency,
			&amount, &nextBilled, &cancelAtPeriodEnd, &graceUntil,
			&planCode, &planName, &accountName, &accountEmail); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, gin.H{
			"id": id, "company_id": companyID, "user_id": userID, "status": state,
			"provider": provider, "currency": currency, "amount": amount,
			"next_billed_at": nextBilled, "cancel_at_period_end": cancelAtPeriodEnd,
			"grace_until": graceUntil, "plan_code": planCode, "plan_name": planName,
			"account_name": accountName, "account_email": accountEmail,
		})
	}
	c.JSON(http.StatusOK, gin.H{"subscriptions": items})
}

func (a *API) adminAssignBillingPlan(c *gin.Context) {
	var req struct {
		OwnerType string `json:"owner_type"`
		OwnerID   string `json:"owner_id"`
		PlanCode  string `json:"plan_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Choose an account and plan.")
		return
	}
	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_owner", "That account id is invalid.")
		return
	}
	var owner billing.Owner
	switch req.OwnerType {
	case billing.AudienceProvider, "company":
		owner = billing.CompanyOwner(ownerID)
	case billing.AudienceCustomer, "user":
		owner = billing.CustomerOwner(ownerID)
	default:
		fail(c, http.StatusBadRequest, "invalid_owner", "Choose a company or customer account.")
		return
	}
	if err := a.svc.Billing.AssignPlan(c.Request.Context(), owner, req.PlanCode); err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.billing_plan_assigned", EntityType: "billing",
		EntityID: &ownerID, Metadata: map[string]any{"plan_code": req.PlanCode, "owner_type": req.OwnerType},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"assigned": true})
}

func (a *API) adminBillingPayments(c *gin.Context) {
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT i.id, i.provider_invoice_id, i.status, i.currency, i.amount::text,
		       i.amount_paid::text, i.period_start, i.period_end, i.paid_at, i.created_at,
		       COALESCE(c.name, u.full_name, '') AS account_name,
		       COALESCE(c.business_email::text, u.email::text, '') AS account_email,
		       p.name
		FROM billing_invoices i
		LEFT JOIN companies c ON c.id = i.company_id
		LEFT JOIN users u ON u.id = i.user_id
		LEFT JOIN billing_subscriptions s ON s.id = i.subscription_id
		LEFT JOIN billing_plans p ON p.id = s.plan_id
		ORDER BY i.created_at DESC LIMIT 200`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id uuid.UUID
		var providerID *string
		var status, currency, amount, paid, accountName, accountEmail, planName string
		var periodStart, periodEnd, paidAt *time.Time
		var createdAt time.Time
		if err := rows.Scan(&id, &providerID, &status, &currency, &amount, &paid,
			&periodStart, &periodEnd, &paidAt, &createdAt, &accountName, &accountEmail, &planName); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, gin.H{
			"id": id, "provider_invoice_id": providerID, "status": status, "currency": currency,
			"amount": amount, "amount_paid": paid, "period_start": periodStart,
			"period_end": periodEnd, "paid_at": paidAt, "created_at": createdAt,
			"account_name": accountName, "account_email": accountEmail, "plan_name": planName,
		})
	}
	c.JSON(http.StatusOK, gin.H{"payments": items})
}

func (a *API) adminBillingDiscounts(c *gin.Context) {
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, code, description, percent_off::text, amount_off::text, currency,
		       audience, max_redemptions, redemption_count, expires_at, is_active
		FROM billing_discounts ORDER BY created_at DESC`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id uuid.UUID
		var code, description, currency string
		var percent, amount, audience *string
		var maxRedemptions *int
		var redemptionCount int
		var expiresAt *time.Time
		var active bool
		if err := rows.Scan(&id, &code, &description, &percent, &amount, &currency,
			&audience, &maxRedemptions, &redemptionCount, &expiresAt, &active); err != nil {
			a.handleServiceError(c, err)
			return
		}
		items = append(items, gin.H{
			"id": id, "code": code, "description": description, "percent_off": percent,
			"amount_off": amount, "currency": currency, "audience": audience,
			"max_redemptions": maxRedemptions, "redemption_count": redemptionCount,
			"expires_at": expiresAt, "is_active": active,
		})
	}
	c.JSON(http.StatusOK, gin.H{"discounts": items})
}

func (a *API) adminUpsertBillingDiscount(c *gin.Context) {
	var req struct {
		Code           string  `json:"code"`
		Description    string  `json:"description"`
		PercentOff     *string `json:"percent_off"`
		AmountOff      *string `json:"amount_off"`
		Currency       string  `json:"currency"`
		Audience       *string `json:"audience"`
		MaxRedemptions *int    `json:"max_redemptions"`
		ExpiresAt      *string `json:"expires_at"`
		IsActive       *bool   `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Code) == "" {
		fail(c, http.StatusBadRequest, "invalid_discount", "A code and a percentage or amount are required.")
		return
	}
	if req.PercentOff == nil && req.AmountOff == nil {
		fail(c, http.StatusBadRequest, "invalid_discount", "Set a percentage or a fixed amount off.")
		return
	}
	if req.Currency == "" {
		req.Currency = "NGN"
	}
	var expires any
	if req.ExpiresAt != nil && strings.TrimSpace(*req.ExpiresAt) != "" {
		parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			fail(c, http.StatusBadRequest, "invalid_expiry", "Use an RFC3339 expiry date.")
			return
		}
		expires = parsed
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var audience any
	if req.Audience != nil {
		audience = *req.Audience
	}
	var id uuid.UUID
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		INSERT INTO billing_discounts
			(code, description, percent_off, amount_off, currency, audience,
			 max_redemptions, expires_at, is_active)
		VALUES (lower($1), $2, NULLIF($3, '')::numeric, NULLIF($4, '')::numeric,
		        $5, $6, $7, $8, $9)
		ON CONFLICT (code) DO UPDATE SET
			description = EXCLUDED.description, percent_off = EXCLUDED.percent_off,
			amount_off = EXCLUDED.amount_off, currency = EXCLUDED.currency,
			audience = EXCLUDED.audience, max_redemptions = EXCLUDED.max_redemptions,
			expires_at = EXCLUDED.expires_at, is_active = EXCLUDED.is_active,
			updated_at = now()
		RETURNING id`,
		strings.TrimSpace(req.Code), req.Description, derefString(req.PercentOff),
		derefString(req.AmountOff), strings.ToUpper(req.Currency), audience,
		req.MaxRedemptions, expires, active,
	).Scan(&id)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: "admin.billing_discount_saved", EntityType: "billing_discount",
		EntityID: &id, Metadata: map[string]any{"code": req.Code},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"id": id})
}

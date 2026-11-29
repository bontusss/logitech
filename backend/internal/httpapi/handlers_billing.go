package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/billing"
	"github.com/bol-platform/backend/internal/service"
)

func (a *API) billingPlans(c *gin.Context) {
	audience := strings.TrimSpace(c.Query("audience"))
	if audience != "" && audience != billing.AudienceCustomer && audience != billing.AudienceProvider {
		fail(c, http.StatusBadRequest, "invalid_audience", "Choose customer or provider plans.")
		return
	}
	plans, err := a.svc.Billing.ListPlans(c.Request.Context(), audience, true)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	for index := range plans {
		plans[index].BachsProductID = nil
	}
	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

func (a *API) companyBillingSummary(c *gin.Context) {
	tenant, ok := currentTenant(c)
	if !ok {
		fail(c, http.StatusForbidden, "company_required", "Select a company first.")
		return
	}
	summary, err := a.svc.Billing.Summary(c.Request.Context(), billing.CompanyOwner(tenant.CompanyID))
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (a *API) customerBillingSummary(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	summary, err := a.svc.Billing.Summary(c.Request.Context(), billing.CustomerOwner(user.ID))
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

type billingActionRequest struct {
	PlanCode     string `json:"plan_code"`
	DiscountCode string `json:"discount_code"`
	Proration    string `json:"proration"`
	AtPeriodEnd  *bool  `json:"at_period_end"`
	Reason       string `json:"reason"`
}

func (a *API) companyBillingCheckout(c *gin.Context) {
	tenant, _ := currentTenant(c)
	user, _ := currentUser(c)
	a.billingCheckout(c, billing.CompanyOwner(tenant.CompanyID), user.ID)
}

func (a *API) customerBillingCheckout(c *gin.Context) {
	user, _ := currentUser(c)
	a.billingCheckout(c, billing.CustomerOwner(user.ID), user.ID)
}

func (a *API) billingCheckout(c *gin.Context, owner billing.Owner, actor uuid.UUID) {
	var req billingActionRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.PlanCode) == "" {
		fail(c, http.StatusBadRequest, "invalid_plan", "Choose a plan to continue.")
		return
	}
	result, err := a.svc.Billing.Checkout(c.Request.Context(), owner, req.PlanCode, req.DiscountCode, actor)
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.billingAudit(c, "billing.checkout_started", owner, map[string]any{"plan_code": req.PlanCode})
	c.JSON(http.StatusOK, result)
}

func (a *API) companyBillingChangePlan(c *gin.Context) {
	tenant, _ := currentTenant(c)
	a.billingChangePlan(c, billing.CompanyOwner(tenant.CompanyID))
}

func (a *API) customerBillingChangePlan(c *gin.Context) {
	user, _ := currentUser(c)
	a.billingChangePlan(c, billing.CustomerOwner(user.ID))
}

func (a *API) billingChangePlan(c *gin.Context, owner billing.Owner) {
	var req billingActionRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.PlanCode) == "" {
		fail(c, http.StatusBadRequest, "invalid_plan", "Choose a plan to continue.")
		return
	}
	proration := strings.TrimSpace(req.Proration)
	if proration != "" && proration != "invoice_now" && proration != "next_cycle" && proration != "none" {
		fail(c, http.StatusBadRequest, "invalid_proration", "Choose a valid proration option.")
		return
	}
	result, err := a.svc.Billing.ChangePlan(c.Request.Context(), owner, req.PlanCode, proration)
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.billingAudit(c, "billing.plan_changed", owner, map[string]any{"plan_code": req.PlanCode})
	c.JSON(http.StatusOK, result)
}

func (a *API) companyBillingCancel(c *gin.Context) {
	tenant, _ := currentTenant(c)
	a.billingCancel(c, billing.CompanyOwner(tenant.CompanyID))
}

func (a *API) customerBillingCancel(c *gin.Context) {
	user, _ := currentUser(c)
	a.billingCancel(c, billing.CustomerOwner(user.ID))
}

func (a *API) billingCancel(c *gin.Context, owner billing.Owner) {
	var req billingActionRequest
	_ = c.ShouldBindJSON(&req)
	atPeriodEnd := true
	if req.AtPeriodEnd != nil {
		atPeriodEnd = *req.AtPeriodEnd
	}
	if err := a.svc.Billing.Cancel(c.Request.Context(), owner, atPeriodEnd, req.Reason); err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.billingAudit(c, "billing.subscription_canceled", owner, map[string]any{"at_period_end": atPeriodEnd})
	c.JSON(http.StatusOK, gin.H{"canceled": true, "at_period_end": atPeriodEnd})
}

func (a *API) companyBillingResume(c *gin.Context) {
	tenant, _ := currentTenant(c)
	a.billingResume(c, billing.CompanyOwner(tenant.CompanyID))
}

func (a *API) customerBillingResume(c *gin.Context) {
	user, _ := currentUser(c)
	a.billingResume(c, billing.CustomerOwner(user.ID))
}

func (a *API) billingResume(c *gin.Context, owner billing.Owner) {
	if err := a.svc.Billing.Resume(c.Request.Context(), owner); err != nil {
		a.handleBillingError(c, err)
		return
	}
	a.billingAudit(c, "billing.subscription_resumed", owner, nil)
	c.JSON(http.StatusOK, gin.H{"resumed": true})
}

func (a *API) companyBillingPortal(c *gin.Context) {
	tenant, _ := currentTenant(c)
	a.billingPortal(c, billing.CompanyOwner(tenant.CompanyID))
}

func (a *API) customerBillingPortal(c *gin.Context) {
	user, _ := currentUser(c)
	a.billingPortal(c, billing.CustomerOwner(user.ID))
}

func (a *API) billingPortal(c *gin.Context, owner billing.Owner) {
	url, err := a.svc.Billing.PortalURL(c.Request.Context(), owner)
	if err != nil {
		a.handleBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (a *API) handleBillingError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, billing.ErrPlanLimit):
		fail(c, http.StatusForbidden, "plan_limit", "Your current plan does not include this. Upgrade to continue.")
	case errors.Is(err, billing.ErrProviderDisabled):
		fail(c, http.StatusServiceUnavailable, "billing_unavailable", "Online billing is not configured yet.")
	case errors.Is(err, billing.ErrAlreadySubscribed):
		fail(c, http.StatusConflict, "already_subscribed", "You already have an active subscription. Change your plan instead.")
	case errors.Is(err, billing.ErrNotSubscribed):
		fail(c, http.StatusBadRequest, "not_subscribed", "There is no paid subscription to change.")
	case errors.Is(err, billing.ErrPlanUnavailable):
		fail(c, http.StatusBadRequest, "plan_unavailable", "That plan or discount is not available.")
	case errors.Is(err, billing.ErrNotFound):
		fail(c, http.StatusNotFound, "not_found", "That billing record was not found.")
	default:
		a.handleServiceError(c, err)
	}
}

func (a *API) bachsWebhook(c *gin.Context) {
	secret := strings.TrimSpace(a.cfg.BachsWebhookSecret)
	if secret == "" {
		fail(c, http.StatusServiceUnavailable, "webhook_unavailable", "Billing webhooks are not configured.")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil || len(raw) == 0 {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Invalid webhook body.")
		return
	}
	if err := billing.VerifyWebhookSignature(raw, c.Request.Header, secret, time.Now()); err != nil {
		a.log.Warn("bachs webhook signature rejected", "error", err)
		fail(c, http.StatusBadRequest, "invalid_signature", "Invalid webhook signature.")
		return
	}
	if err := a.svc.Billing.ProcessWebhook(c.Request.Context(), raw, c.Request.Header, secret); err != nil {
		a.log.Error("bachs webhook processing failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"received": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (a *API) billingAudit(c *gin.Context, action string, owner billing.Owner, metadata map[string]any) {
	entityID := owner.CompanyID
	if entityID == nil {
		entityID = owner.UserID
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID: actorID(c), Action: action, EntityType: "billing", EntityID: entityID,
		Metadata: metadata, IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
}

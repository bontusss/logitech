// Package billing implements BOL plan subscriptions on top of Bachs.io.
package billing

import (
	"fmt"
	"strings"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	AudienceCustomer = "customer"
	AudienceProvider = "provider"

	StatusTrialing = "trialing"
	StatusActive   = "active"
	StatusPastDue  = "past_due"
	StatusUnpaid   = "unpaid"
	StatusCanceled = "canceled"
	StatusExpired  = "expired"
)

var (
	ErrNotFound          = errors.New("billing: not found")
	ErrPlanUnavailable   = errors.New("billing: plan unavailable")
	ErrProviderDisabled  = errors.New("billing: Bachs is not configured")
	ErrAlreadySubscribed = errors.New("billing: an active subscription already exists")
	ErrNotSubscribed     = errors.New("billing: no paid subscription")
	ErrPlanLimit         = errors.New("billing: plan limit reached")
)

// Owner identifies the entity that pays for a subscription: a provider
// company or a customer account. Exactly one field is set.
type Owner struct {
	CompanyID *uuid.UUID
	UserID    *uuid.UUID
}

func CompanyOwner(id uuid.UUID) Owner  { return Owner{CompanyID: &id} }
func CustomerOwner(id uuid.UUID) Owner { return Owner{UserID: &id} }

func (o Owner) Valid() bool {
	return (o.CompanyID == nil) != (o.UserID == nil)
}

func (o Owner) Audience() string {
	if o.CompanyID != nil {
		return AudienceProvider
	}
	return AudienceCustomer
}

func (o Owner) ID() uuid.UUID {
	if o.CompanyID != nil {
		return *o.CompanyID
	}
	if o.UserID != nil {
		return *o.UserID
	}
	return uuid.Nil
}

type Plan struct {
	ID              uuid.UUID    `json:"id"`
	Code            string       `json:"code"`
	Audience        string       `json:"audience"`
	Name            string       `json:"name"`
	Description     string       `json:"description"`
	PriceAmount     string       `json:"price_amount"`
	Currency        string       `json:"currency"`
	BillingInterval string       `json:"billing_interval"`
	IntervalCount   int          `json:"interval_count"`
	TrialDays       int          `json:"trial_days"`
	Features        []string     `json:"features"`
	Entitlements    Entitlements `json:"entitlements"`
	BachsProductID  *string      `json:"bachs_product_id"`
	IsFree          bool         `json:"is_free"`
	IsActive        bool         `json:"is_active"`
	SortOrder       int          `json:"sort_order"`
}

// Entitlements is the plan entitlement document. Missing keys fall back to the
// free-plan defaults so new limits can be added without breaking stored plans.
type Entitlements map[string]any

func (e Entitlements) Bool(key string) bool {
	value, _ := e[key].(bool)
	return value
}

// Limit returns the numeric limit and whether it is unlimited.
func (e Entitlements) Limit(key string) (int, bool) {
	value, ok := e[key]
	if !ok || value == nil {
		return 0, true
	}
	switch typed := value.(type) {
	case float64:
		return int(typed), false
	case int:
		return typed, false
	case int64:
		return int(typed), false
	}
	return 0, true
}

type Subscription struct {
	ID                     uuid.UUID  `json:"id"`
	CompanyID              *uuid.UUID `json:"company_id,omitempty"`
	UserID                 *uuid.UUID `json:"user_id,omitempty"`
	PlanID                 uuid.UUID  `json:"plan_id"`
	PendingPlanID          *uuid.UUID `json:"pending_plan_id,omitempty"`
	Status                 string     `json:"status"`
	Provider               string     `json:"provider"`
	ProviderCustomerID     *string    `json:"provider_customer_id,omitempty"`
	ProviderSubscriptionID *string    `json:"provider_subscription_id,omitempty"`
	Currency               string     `json:"currency"`
	Amount                 string     `json:"amount"`
	CurrentPeriodStart     *time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd       *time.Time `json:"current_period_end,omitempty"`
	NextBilledAt           *time.Time `json:"next_billed_at,omitempty"`
	CancelAtPeriodEnd      bool       `json:"cancel_at_period_end"`
	CanceledAt             *time.Time `json:"canceled_at,omitempty"`
	TrialEnd               *time.Time `json:"trial_end,omitempty"`
	GraceUntil             *time.Time `json:"grace_until,omitempty"`
	ProviderEventAt        *time.Time `json:"provider_event_at,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	Plan                   *Plan      `json:"plan,omitempty"`
	PendingPlan            *Plan      `json:"pending_plan,omitempty"`
}

// HasAccess reports whether the paid plan should currently be enforced.
func (s *Subscription) HasAccess(now time.Time) bool {
	if s == nil {
		return false
	}
	switch s.Status {
	case StatusTrialing, StatusActive:
		return true
	case StatusPastDue, StatusUnpaid:
		return s.GraceUntil == nil || s.GraceUntil.After(now)
	case StatusCanceled:
		return s.CurrentPeriodEnd != nil && s.CurrentPeriodEnd.After(now)
	default:
		return false
	}
}

type Invoice struct {
	ID                 uuid.UUID  `json:"id"`
	ProviderInvoiceID  *string    `json:"provider_invoice_id,omitempty"`
	Amount             string     `json:"amount"`
	AmountPaid         string     `json:"amount_paid"`
	Currency           string     `json:"currency"`
	Status             string     `json:"status"`
	PeriodStart        *time.Time `json:"period_start,omitempty"`
	PeriodEnd          *time.Time `json:"period_end,omitempty"`
	NextPaymentAttempt *time.Time `json:"next_payment_attempt,omitempty"`
	AttemptCount       int        `json:"attempt_count"`
	PaidAt             *time.Time `json:"paid_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type Summary struct {
	Plan         *Plan         `json:"plan"`
	Subscription *Subscription `json:"subscription"`
	PendingPlan  *Plan         `json:"pending_plan,omitempty"`
	Entitlements Entitlements  `json:"entitlements"`
	Invoices     []Invoice     `json:"invoices"`
	Plans        []Plan        `json:"plans"`
	BachsEnabled bool          `json:"bachs_enabled"`
	GraceDays    int           `json:"grace_days"`
}

type CheckoutResult struct {
	CheckoutURL string `json:"checkout_url,omitempty"`
	CheckoutID  string `json:"checkout_id,omitempty"`
	Free        bool   `json:"free"`
	Scheduled   bool   `json:"scheduled"`
	Message     string `json:"message,omitempty"`
}

type Discount struct {
	ID              uuid.UUID  `json:"id"`
	Code            string     `json:"code"`
	Description     string     `json:"description"`
	PercentOff      *string    `json:"percent_off,omitempty"`
	AmountOff       *string    `json:"amount_off,omitempty"`
	Currency        string     `json:"currency"`
	Audience        *string    `json:"audience,omitempty"`
	MaxRedemptions  *int       `json:"max_redemptions,omitempty"`
	RedemptionCount int        `json:"redemption_count"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	IsActive        bool       `json:"is_active"`
}

type AdminSubscription struct {
	Subscription
	AccountName  string `json:"account_name"`
	AccountEmail string `json:"account_email"`
	PlanCode     string `json:"plan_code"`
	PlanName     string `json:"plan_name"`
}

// FormatMoney renders a currency amount in major units (e.g. 15000 -> "₦15,000.00").
// It supports NGN, USD, GBP, EUR and falls back to the currency code.
func FormatMoney(amount int64, currency string) string {
	value := float64(amount) / 100.0
	symbol, ok := map[string]string{
		"NGN": "₦",
		"USD": "$",
		"GBP": "£",
		"EUR": "€",
	}[strings.ToUpper(strings.TrimSpace(currency))]
	if !ok {
		symbol = strings.ToUpper(strings.TrimSpace(currency))
		if symbol != "" {
			symbol += " "
		}
	}
	signed := ""
	if value < 0 {
		signed = "-"
		value = -value
	}
	// Simple formatting: if value has no decimal part, show as integer, otherwise show 2 decimals
	if value == float64(int64(value)) {
		return fmt.Sprintf("%s%s%d", signed, symbol, int64(value))
	}
	return fmt.Sprintf("%s%s%.2f", signed, symbol, value)
}

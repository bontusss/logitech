package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const signatureTolerance = 5 * time.Minute

// VerifyWebhookSignature validates X-Bachs-Signature-V2 (preferred, supports
// secret rotation) or the legacy timestamp/signature pair.
func VerifyWebhookSignature(raw []byte, headers http.Header, secret string, now time.Time) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("billing: webhook secret is not configured")
	}
	if v2 := headers.Get("X-Bachs-Signature-V2"); v2 != "" {
		parts := strings.Split(v2, ",")
		timestamp := ""
		signatures := []string{}
		for _, part := range parts {
			key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
			if !ok {
				continue
			}
			switch key {
			case "t":
				timestamp = value
			case "v1":
				signatures = append(signatures, value)
			}
		}
		return verifyHMAC(raw, secret, timestamp, signatures, now)
	}
	timestamp := headers.Get("X-Bachs-Timestamp")
	signature := headers.Get("X-Bachs-Signature")
	if timestamp == "" || signature == "" {
		return errors.New("billing: missing webhook signature")
	}
	return verifyHMAC(raw, secret, timestamp, []string{signature}, now)
}

func verifyHMAC(raw []byte, secret, timestamp string, signatures []string, now time.Time) error {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("billing: invalid webhook timestamp")
	}
	sentAt := time.Unix(seconds, 0)
	if now.Sub(sentAt) > signatureTolerance || sentAt.Sub(now) > signatureTolerance {
		return errors.New("billing: webhook timestamp outside tolerance")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(raw)
	expected := hex.EncodeToString(mac.Sum(nil))
	for _, signature := range signatures {
		if hmac.Equal([]byte(expected), []byte(signature)) {
			return nil
		}
	}
	return errors.New("billing: invalid webhook signature")
}

type bachsEvent struct {
	ID             string          `json:"id"`
	Type           string          `json:"type"`
	CreatedAt      time.Time       `json:"created_at"`
	OrganizationID string          `json:"organization_id"`
	Data           json.RawMessage `json:"data"`
}

type subscriptionCustomer struct {
	CustomerID string `json:"customer_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
}

type subscriptionEventData struct {
	SubscriptionID     string               `json:"subscription_id"`
	Customer           subscriptionCustomer `json:"customer"`
	ProductID          string               `json:"product_id"`
	Status             string               `json:"status"`
	Currency           string               `json:"currency"`
	Amount             string               `json:"amount"`
	CurrentPeriodStart *time.Time           `json:"current_period_start"`
	CurrentPeriodEnd   *time.Time           `json:"current_period_end"`
	NextBilledAt       *time.Time           `json:"next_billed_at"`
	TrialEnd           *time.Time           `json:"trial_end"`
	CancelAtPeriodEnd  bool                 `json:"cancel_at_period_end"`
	CanceledAt         *time.Time           `json:"canceled_at"`
	CreatedAt          *time.Time           `json:"created_at"`
	Metadata           map[string]string    `json:"metadata"`
}

type invoiceEventData struct {
	InvoiceID    string `json:"invoice_id"`
	Subscription *struct {
		SubscriptionID string `json:"subscription_id"`
	} `json:"subscription"`
	Customer subscriptionCustomer `json:"customer"`
	Charge   *struct {
		ChargeID string `json:"charge_id"`
		ID       string `json:"id"`
	} `json:"charge"`
	Status             string     `json:"status"`
	Currency           string     `json:"currency"`
	Subtotal           string     `json:"subtotal"`
	Total              string     `json:"total"`
	AmountPaid         string     `json:"amount_paid"`
	AmountRemaining    string     `json:"amount_remaining"`
	PeriodStart        *time.Time `json:"period_start"`
	PeriodEnd          *time.Time `json:"period_end"`
	AttemptCount       int        `json:"attempt_count"`
	NextPaymentAttempt *time.Time `json:"next_payment_attempt"`
}

// ProcessWebhook verifies, deduplicates and applies a Bachs event. Returning an
// error asks Bachs to retry the delivery.
func (s *Service) ProcessWebhook(ctx context.Context, raw []byte, headers http.Header, secret string) error {
	if err := VerifyWebhookSignature(raw, headers, secret, time.Now()); err != nil {
		return err
	}
	var event bachsEvent
	if err := json.Unmarshal(raw, &event); err != nil || event.ID == "" || event.Type == "" {
		return fmt.Errorf("billing: invalid webhook payload")
	}

	tag, err := s.DB.Exec(ctx, `
		INSERT INTO billing_webhook_events (event_id, event_type, provider_created_at, payload)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (event_id) DO NOTHING`, event.ID, event.Type, event.CreatedAt, raw)
	if err != nil {
		return err
	}
	var status string
	if err := s.DB.QueryRow(ctx, `SELECT status FROM billing_webhook_events WHERE event_id = $1`, event.ID).Scan(&status); err != nil {
		return err
	}
	if status == "processed" {
		return nil
	}
	if status == "processing" && tag.RowsAffected() == 0 {
		// A concurrent delivery is handling it.
		return nil
	}
	if _, err := s.DB.Exec(ctx, `UPDATE billing_webhook_events
		SET status = 'processing', attempts = attempts + 1, error = NULL
		WHERE event_id = $1`, event.ID); err != nil {
		return err
	}

	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		switch event.Type {
		case "customer.subscription.created", "customer.subscription.updated", "customer.subscription.deleted":
			return s.applySubscriptionEvent(ctx, tx, event)
		case "invoice.created", "invoice.paid", "invoice.payment_failed":
			return s.applyInvoiceEvent(ctx, tx, event)
		case "checkout.completed", "checkout.expired":
			return s.applyCheckoutEvent(ctx, tx, event)
		default:
			return nil
		}
	})
	if err != nil {
		_, _ = s.DB.Exec(ctx, `UPDATE billing_webhook_events
			SET status = 'failed', error = left($2, 1000), processed_at = now()
			WHERE event_id = $1`, event.ID, err.Error())
		return err
	}
	_, err = s.DB.Exec(ctx, `UPDATE billing_webhook_events
		SET status = 'processed', processed_at = now() WHERE event_id = $1`, event.ID)
	return err
}

func (s *Service) applySubscriptionEvent(ctx context.Context, tx pgx.Tx, event bachsEvent) error {
	var data subscriptionEventData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	if data.SubscriptionID == "" {
		return nil
	}

	var err error
	var existing *Subscription
	row := tx.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions
		WHERE provider_subscription_id = $1`, data.SubscriptionID)
	if sub, err := scanSubscription(row); err == nil {
		existing = sub
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	owner := s.ownerFromMetadata(data.Metadata)
	if !owner.Valid() && existing != nil {
		owner = Owner{CompanyID: existing.CompanyID, UserID: existing.UserID}
	}
	if !owner.Valid() {
		owner = s.ownerFromCustomer(ctx, tx, data.Customer.CustomerID)
	}
	if !owner.Valid() {
		s.Log.Warn("billing webhook could not resolve owner", "event", event.ID, "subscription", data.SubscriptionID)
		return nil
	}

	if existing == nil {
		existing, err = s.subscriptionByOwner(ctx, tx, owner)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			existing = nil
		}
	}
	if existing != nil && existing.ProviderEventAt != nil && event.CreatedAt.Before(*existing.ProviderEventAt) {
		return nil
	}

	plan, err := s.planForEvent(ctx, tx, data, existing)
	if err != nil {
		return err
	}
	if plan == nil {
		s.Log.Warn("billing webhook could not resolve plan", "event", event.ID, "product", data.ProductID)
		return nil
	}

	status := data.Status
	if event.Type == "customer.subscription.deleted" {
		status = StatusCanceled
	}
	currency := data.Currency
	if currency == "" {
		currency = plan.Currency
	}
	now := time.Now()
	wasPastDue := existing != nil && (existing.Status == StatusPastDue || existing.Status == StatusUnpaid)

	// A canceled subscription with a scheduled downgrade moves to its pending
	// plan immediately so free access is never blocked.
	if (status == StatusCanceled || status == StatusExpired) && existing != nil && existing.PendingPlanID != nil {
		pending, err := s.planByID(ctx, *existing.PendingPlanID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE billing_subscriptions
			SET plan_id = $2, pending_plan_id = NULL, status = 'active', provider = 'none',
			    provider_subscription_id = NULL, amount = 0, currency = $3,
			    current_period_start = NULL, current_period_end = NULL, next_billed_at = NULL,
			    cancel_at_period_end = false, canceled_at = NULL, grace_until = NULL,
			    provider_event_at = $4, metadata = $5, updated_at = now()
			WHERE id = $1`, existing.ID, pending.ID, pending.Currency, event.CreatedAt, data.Metadata)
		if err == nil && wasPastDue {
			s.sendEnded(ctx, owner, existing.Plan)
		}
		return err
	}

	graceUntil := (*time.Time)(nil)
	if status == StatusPastDue || status == StatusUnpaid {
		graceUntil = existing.GraceUntil
		if graceUntil == nil || graceUntil.Before(now) {
			until := now.AddDate(0, 0, s.GraceDays)
			graceUntil = &until
		}
	}

	if existing == nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO billing_subscriptions
				(company_id, user_id, plan_id, status, provider, provider_customer_id,
				 provider_subscription_id, currency, amount, current_period_start,
				 current_period_end, next_billed_at, cancel_at_period_end, canceled_at,
				 trial_end, grace_until, provider_event_at, metadata)
			VALUES ($1, $2, $3, $4, 'bachs', NULLIF($5, ''), $6, $7, NULLIF($8, '')::numeric,
			        $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
			owner.CompanyID, owner.UserID, plan.ID, status, data.Customer.CustomerID,
			data.SubscriptionID, currency, data.Amount, data.CurrentPeriodStart,
			data.CurrentPeriodEnd, data.NextBilledAt, data.CancelAtPeriodEnd, data.CanceledAt,
			data.TrialEnd, graceUntil, event.CreatedAt, data.Metadata)
		if err != nil {
			return err
		}
		s.sendConfirmed(ctx, owner, plan, data)
		return nil
	}

	planChanged := existing.PlanID != plan.ID
	_, err = tx.Exec(ctx, `
		UPDATE billing_subscriptions
		SET plan_id = $2, status = $3, provider = 'bachs', provider_customer_id = NULLIF($4, ''),
		    provider_subscription_id = $5, currency = $6, amount = NULLIF($7, '')::numeric,
		    current_period_start = $8, current_period_end = $9, next_billed_at = $10,
		    cancel_at_period_end = $11, canceled_at = $12, trial_end = $13,
		    grace_until = $14, provider_event_at = $15, metadata = $16,
		    pending_plan_id = CASE WHEN $3 = 'active' THEN NULL ELSE pending_plan_id END,
		    canceled_at = CASE WHEN $3 = 'canceled' THEN COALESCE(canceled_at, now()) ELSE canceled_at END,
		    updated_at = now()
		WHERE id = $1`,
		existing.ID, plan.ID, status, data.Customer.CustomerID, data.SubscriptionID,
		currency, data.Amount, data.CurrentPeriodStart, data.CurrentPeriodEnd,
		data.NextBilledAt, data.CancelAtPeriodEnd, data.CanceledAt, data.TrialEnd,
		graceUntil, event.CreatedAt, data.Metadata)
	if err != nil {
		return err
	}
	if planChanged || planChanged && wasPastDue {
		s.sendConfirmed(ctx, owner, plan, data)
	}
	if status == StatusCanceled {
		s.sendEnded(ctx, owner, plan)
	}
	return nil
}

func (s *Service) applyInvoiceEvent(ctx context.Context, tx pgx.Tx, event bachsEvent) error {
	var data invoiceEventData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	if data.InvoiceID == "" {
		return nil
	}
	subID := ""
	if data.Subscription != nil {
		subID = data.Subscription.SubscriptionID
	}
	if subID == "" {
		return nil
	}
	row := tx.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions
		WHERE provider_subscription_id = $1`, subID)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	owner := Owner{CompanyID: sub.CompanyID, UserID: sub.UserID}
	plan, _ := s.planByID(ctx, sub.PlanID)

	status := "open"
	switch event.Type {
	case "invoice.paid":
		status = "paid"
	case "invoice.payment_failed":
		status = "failed"
	}
	chargeID := ""
	if data.Charge != nil {
		if data.Charge.ChargeID != "" {
			chargeID = data.Charge.ChargeID
		} else {
			chargeID = data.Charge.ID
		}
	}
	paidAt := (*time.Time)(nil)
	if status == "paid" {
		now := time.Now()
		paidAt = &now
	}
	amountPaid := data.AmountPaid
	if amountPaid == "" && status == "paid" {
		amountPaid = data.Total
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO billing_invoices
			(company_id, user_id, subscription_id, provider_invoice_id, provider_charge_id,
			 amount, amount_paid, currency, status, period_start, period_end,
			 next_payment_attempt, attempt_count, paid_at, metadata)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, '')::numeric,
		        NULLIF($7, '')::numeric, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (provider_invoice_id) DO UPDATE SET
			amount = EXCLUDED.amount,
			amount_paid = EXCLUDED.amount_paid,
			status = EXCLUDED.status,
			period_start = EXCLUDED.period_start,
			period_end = EXCLUDED.period_end,
			next_payment_attempt = EXCLUDED.next_payment_attempt,
			attempt_count = EXCLUDED.attempt_count,
			paid_at = COALESCE(billing_invoices.paid_at, EXCLUDED.paid_at),
			updated_at = now()`,
		owner.CompanyID, owner.UserID, sub.ID, data.InvoiceID, chargeID,
		data.Total, amountPaid, data.Currency, status, data.PeriodStart, data.PeriodEnd,
		data.NextPaymentAttempt, data.AttemptCount, paidAt, string(event.Data))
	if err != nil {
		return err
	}

	switch status {
	case "paid":
		_, err = tx.Exec(ctx, `UPDATE billing_subscriptions
			SET status = 'active', grace_until = NULL, updated_at = now()
			WHERE id = $1 AND status IN ('past_due', 'unpaid')`, sub.ID)
	case "failed":
		grace := time.Now().AddDate(0, 0, s.GraceDays)
		_, err = tx.Exec(ctx, `UPDATE billing_subscriptions
			SET status = 'past_due',
			    grace_until = CASE WHEN grace_until IS NULL OR grace_until < now() THEN $2 ELSE grace_until END,
			    updated_at = now()
			WHERE id = $1`, sub.ID, grace)
		if err == nil && plan != nil {
			s.sendPaymentFailed(ctx, owner, plan, data.Total, data.Currency)
		}
	}
	return err
}

func (s *Service) applyCheckoutEvent(ctx context.Context, tx pgx.Tx, event bachsEvent) error {
	var data struct {
		CheckoutID string            `json:"checkout_id"`
		Metadata   map[string]string `json:"metadata"`
	}
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return err
	}
	if data.CheckoutID == "" {
		return nil
	}
	status := "completed"
	if event.Type == "checkout.expired" {
		status = "expired"
	}
	_, err := tx.Exec(ctx, `
		UPDATE billing_checkout_sessions
		SET status = $2, completed_at = CASE WHEN $2 = 'completed' THEN now() ELSE completed_at END
		WHERE provider_checkout_id = $1
		   OR (metadata->>'local_checkout_id') = COALESCE($3, '')`,
		data.CheckoutID, status, data.Metadata["local_checkout_id"])
	return err
}

func (s *Service) subscriptionByOwner(ctx context.Context, tx pgx.Tx, owner Owner) (*Subscription, error) {
	var row pgx.Row
	if owner.CompanyID != nil {
		row = tx.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions WHERE company_id = $1`, *owner.CompanyID)
	} else {
		row = tx.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions WHERE user_id = $1`, *owner.UserID)
	}
	return scanSubscription(row)
}

func (s *Service) ownerFromMetadata(metadata map[string]string) Owner {
	id, err := uuid.Parse(strings.TrimSpace(metadata["owner_id"]))
	if err != nil {
		return Owner{}
	}
	switch metadata["owner_type"] {
	case AudienceProvider, "company":
		return CompanyOwner(id)
	case AudienceCustomer, "user":
		return CustomerOwner(id)
	}
	return Owner{}
}

func (s *Service) ownerFromCustomer(ctx context.Context, tx pgx.Tx, customerID string) Owner {
	if customerID == "" {
		return Owner{}
	}
	var owner Owner
	err := tx.QueryRow(ctx, `SELECT company_id, user_id FROM billing_subscriptions
		WHERE provider_customer_id = $1 LIMIT 1`, customerID).Scan(&owner.CompanyID, &owner.UserID)
	if err != nil {
		return Owner{}
	}
	return owner
}

func (s *Service) planForEvent(ctx context.Context, tx pgx.Tx, data subscriptionEventData, existing *Subscription) (*Plan, error) {
	if data.ProductID != "" {
		row := tx.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans WHERE bachs_product_id = $1 LIMIT 1`, data.ProductID)
		if plan, err := scanPlan(row); err == nil {
			return plan, nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	if code := data.Metadata["plan_code"]; code != "" {
		row := tx.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans WHERE code = $1`, code)
		if plan, err := scanPlan(row); err == nil {
			return plan, nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	if existing != nil {
		row := tx.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans WHERE id = $1`, existing.PlanID)
		return scanPlan(row)
	}
	return nil, nil
}

func (s *Service) sendConfirmed(ctx context.Context, owner Owner, plan *Plan, data subscriptionEventData) {
	if s.Mailer == nil || plan == nil {
		return
	}
	name, email, err := s.ownerContact(ctx, owner)
	if err != nil {
		return
	}
	next := ""
	if data.NextBilledAt != nil {
		next = data.NextBilledAt.Format("2 Jan 2006")
	}
	if err := s.Mailer.SendSubscriptionConfirmed(ctx, email, name, plan.Name, data.Amount, data.Currency, next); err != nil {
		s.Log.Warn("could not queue subscription confirmation", "error", err)
	}
}

func (s *Service) sendPaymentFailed(ctx context.Context, owner Owner, plan *Plan, amount, currency string) {
	if s.Mailer == nil {
		return
	}
	name, email, err := s.ownerContact(ctx, owner)
	if err != nil {
		return
	}
	retryURL := s.AppURL + "/dashboard/billing"
	sub, subErr := s.loadSubscription(ctx, owner)
	if subErr == nil && sub.ProviderCustomerID != nil && s.BachsEnabled() {
		if url, portalErr := s.Client.CreatePortalSession(ctx, *sub.ProviderCustomerID); portalErr == nil {
			retryURL = url
		}
	}
	if err := s.Mailer.SendPaymentFailed(ctx, email, name, plan.Name, amount, currency, retryURL); err != nil {
		s.Log.Warn("could not queue payment failure email", "error", err)
	}
}

func (s *Service) sendEnded(ctx context.Context, owner Owner, plan *Plan) {
	if s.Mailer == nil || plan == nil {
		return
	}
	name, email, err := s.ownerContact(ctx, owner)
	if err != nil {
		return
	}
	if err := s.Mailer.SendSubscriptionEnded(ctx, email, name, plan.Name); err != nil {
		s.Log.Warn("could not queue subscription ended email", "error", err)
	}
}

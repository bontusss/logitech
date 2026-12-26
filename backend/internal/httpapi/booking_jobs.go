package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/config"
	"github.com/bol-platform/backend/internal/service"
)

// StartBookingJobs starts the idempotent booking, payment and payout workers.
// It is called once by the API process; every operation is safe to repeat.
func StartBookingJobs(ctx context.Context, cfg *config.Config, svc *service.Service, log *slog.Logger) {
	api := &API{cfg: cfg, svc: svc, log: log}
	go api.bookingJobsLoop(ctx)
}

func (a *API) bookingJobsLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	a.runBookingJobs(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.runBookingJobs(ctx)
		}
	}
}

func (a *API) runBookingJobs(ctx context.Context) {
	a.expireStaleBookings(ctx)
	a.reconcilePendingPayments(ctx)
	a.reconcilePendingPayouts(ctx)
	a.runScheduledPayouts(ctx)
	a.flagStalePartnerLegs(ctx)
	a.cleanupExpiredMarketplaceOptions(ctx)
}

// cleanupExpiredMarketplaceOptions deletes unselected quote options after their
// short retention window. Selected options are already materialized and removed.
func (a *API) cleanupExpiredMarketplaceOptions(ctx context.Context) {
	if _, err := a.svc.DB.Exec(ctx, `DELETE FROM marketplace_search_options WHERE expires_at < now()`); err != nil {
		a.log.Warn("could not clean up expired marketplace search options", "error", err)
	}
}

func (a *API) expireStaleBookings(ctx context.Context) {
	rows, err := a.svc.DB.Query(ctx, `
		UPDATE deliveries d
		SET request_status = 'expired',
		    payment_status = CASE WHEN d.payment_status = 'pending' THEN 'failed' ELSE d.payment_status END,
		    payment_deadline = NULL,
		    provider_response_deadline = NULL,
		    updated_at = now()
		WHERE (
			(d.request_status = 'pending' AND d.provider_response_deadline IS NOT NULL AND d.provider_response_deadline < now())
			OR
			(d.request_status IN ('revised', 'awaiting_payment') AND d.payment_deadline IS NOT NULL AND d.payment_deadline < now())
		)
		  AND NOT d.is_paid
		  AND NOT EXISTS (
			SELECT 1 FROM booking_payments p
			WHERE p.delivery_id = d.id AND p.status = 'successful'
		  )
		RETURNING d.id`)
	if err != nil {
		a.log.Warn("could not expire stale bookings", "error", err)
		return
	}
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		a.notifyBookingEvent(ctx, id, "expired", nil)
	}
}

// reconcilePendingPayments checks checkout attempts whose webhook may have been
// missed. It never confirms without Paystack's verification response.
func (a *API) reconcilePendingPayments(ctx context.Context) {
	if !a.svc.Payments.Configured() {
		return
	}
	rows, err := a.svc.DB.Query(ctx, `
		SELECT p.id, p.delivery_id, p.reference, p.amount_minor
		FROM booking_payments p
		JOIN deliveries d ON d.id = p.delivery_id
		WHERE p.status = 'pending' AND p.created_at < now() - interval '2 minutes'
		  AND d.is_paid = false
		  AND d.request_status = 'awaiting_payment'
		ORDER BY p.created_at
		LIMIT 20`)
	if err != nil {
		return
	}
	type pending struct {
		paymentID, deliveryID uuid.UUID
		reference             string
		amount                int64
	}
	items := make([]pending, 0)
	for rows.Next() {
		var item pending
		if rows.Scan(&item.paymentID, &item.deliveryID, &item.reference, &item.amount) == nil {
			items = append(items, item)
		}
	}
	rows.Close()
	for _, item := range items {
		transaction, err := a.svc.Payments.VerifyCheckout(ctx, item.reference)
		if err != nil {
			continue
		}
		switch transaction.Status {
		case "SUCCESS":
			if transaction.AmountMinor == item.amount {
				if err := a.confirmBookingPayment(ctx, item.deliveryID, item.paymentID, transaction.ID, "reconciliation"); err != nil {
					a.log.Warn("could not reconcile a successful payment", "payment_id", item.paymentID, "error", err)
				}
			}
		case "REFUND", "CANCELLED", "PAYMENT_FAILED", "REVERSED_BY_VENDOR":
			_, _ = a.svc.DB.Exec(ctx, `
				UPDATE booking_payments SET status = 'failed', failure_reason = $2, updated_at = now()
				WHERE id = $1 AND status = 'pending'`, item.paymentID, transaction.Status)
			_, _ = a.svc.DB.Exec(ctx, `
				UPDATE deliveries SET payment_status = 'failed', updated_at = now()
				WHERE id = $1 AND NOT is_paid`, item.deliveryID)
		}
	}
}

func (a *API) reconcilePendingPayouts(ctx context.Context) {
	if !a.svc.Payments.Configured() {
		return
	}
	rows, err := a.svc.DB.Query(ctx, `
		SELECT id FROM provider_payouts
		WHERE status = 'processing'
		  AND (last_checked_at IS NULL OR last_checked_at < now() - interval '2 minutes')
		ORDER BY created_at
		LIMIT 20`)
	if err != nil {
		return
	}
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		a.reconcileProviderPayout(ctx, id)
	}
}

func (a *API) runScheduledPayouts(ctx context.Context) {
	if !a.cfg.PayoutsEnabled || !a.svc.Payments.Configured() {
		return
	}
	loc, err := time.LoadLocation(a.cfg.BusinessTimezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	runAt, err := parseClock(a.cfg.PayoutRunTime)
	if err != nil || now.Hour()*60+now.Minute() < runAt {
		return
	}
	batchID, err := a.createPayoutBatch(ctx, now, nil)
	if err != nil {
		a.log.Warn("could not run the scheduled payout batch", "error", err)
		return
	}
	if err := a.executePayoutBatch(ctx, batchID); err != nil {
		a.log.Warn("scheduled payout batch had errors", "batch_id", batchID, "error", err)
	}
}

func parseClock(value string) (int, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, errors.New("invalid clock")
	}
	hour, err := time.Parse("15:04", value)
	if err != nil {
		return 0, err
	}
	return hour.Hour()*60 + hour.Minute(), nil
}

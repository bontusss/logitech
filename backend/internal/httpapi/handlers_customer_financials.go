package httpapi

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type customerTransaction struct {
	ID               uuid.UUID
	Type             string
	Reference        string
	PaymentReference string
	BookingReference string
	DeliveryID       uuid.UUID
	AmountMinor      int64
	Status           string
	OccurredAt       time.Time
	PickupAddress    string
	DropoffAddress   string
	Provider         string
}

// customerFinancials separates three different money states: actual spend,
// payment obligations on accepted bookings, and quotes that are not yet a
// financial commitment. Refunds only count once Paystack has processed them.
func (a *API) getCustomerFinancials(c *gin.Context) {
	user, _ := currentUser(c)
	ctx := c.Request.Context()

	financial, err := a.loadCustomerFinancialSummary(ctx, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	chart, err := a.loadCustomerSpendingChart(ctx, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	transactions, err := a.loadCustomerTransactions(ctx, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"financial":    financial,
		"chart":        chart,
		"transactions": transactions,
	})
}

func (a *API) loadCustomerFinancialSummary(ctx context.Context, customerID uuid.UUID) (gin.H, error) {
	var (
		totalSpent, pendingAmount, refunds int64
		active, pendingCount, completed    int64
		pendingQuotes, refundCount         int64
		currency                           string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT
		  (SELECT COALESCE(SUM(amount_minor), 0)::bigint FROM booking_payments
		     WHERE customer_id = $1 AND status IN ('successful', 'refund_pending', 'refunded')),
		  (SELECT count(*) FROM deliveries
		     WHERE customer_id = $1 AND is_paid
		       AND status NOT IN ('delivered', 'cancelled')
		       AND request_status NOT IN ('cancelled', 'declined', 'expired')),
		  (SELECT COALESCE(SUM(delivery_price_minor), 0)::bigint FROM deliveries
		     WHERE customer_id = $1 AND request_status = 'awaiting_payment'
		       AND NOT is_paid AND status NOT IN ('delivered', 'cancelled')),
		  (SELECT count(*) FROM deliveries
		     WHERE customer_id = $1 AND request_status = 'awaiting_payment'
		       AND NOT is_paid AND status NOT IN ('delivered', 'cancelled')),
		  (SELECT count(*) FROM deliveries WHERE customer_id = $1 AND status = 'delivered'),
		  (SELECT count(*) FROM deliveries
		     WHERE customer_id = $1 AND request_status IN ('pending', 'revised')
		       AND status NOT IN ('delivered', 'cancelled')),
		  (SELECT COALESCE(SUM(r.amount_minor), 0)::bigint
		     FROM payment_refunds r
		     JOIN booking_payments p ON p.id = r.payment_id
		     WHERE p.customer_id = $1 AND r.status = 'refunded'),
		  (SELECT count(*) FROM payment_refunds r
		     JOIN booking_payments p ON p.id = r.payment_id
		     WHERE p.customer_id = $1 AND r.status = 'refunded'),
		  COALESCE((
		    SELECT cs.currency FROM deliveries d
		    JOIN company_settings cs ON cs.company_id = d.company_id
		    WHERE d.customer_id = $1
		    ORDER BY d.created_at DESC LIMIT 1
		  ), 'NGN')
	`, customerID).Scan(&totalSpent, &active, &pendingAmount, &pendingCount,
		&completed, &pendingQuotes, &refunds, &refundCount, &currency)
	if err != nil {
		return nil, err
	}

	return gin.H{
		"total_spent_minor":      totalSpent,
		"active_shipments":       active,
		"pending_payments_minor": pendingAmount,
		"pending_payments_count": pendingCount,
		"completed_shipments":    completed,
		"pending_quotes":         pendingQuotes,
		"refunds_minor":          refunds,
		"refunds_count":          refundCount,
		"currency":               currency,
	}, nil
}

func (a *API) loadCustomerSpendingChart(ctx context.Context, customerID uuid.UUID) (gin.H, error) {
	loc, err := time.LoadLocation(a.cfg.BusinessTimezone)
	if err != nil {
		loc = time.UTC
	}
	tz := a.cfg.BusinessTimezone
	rows, err := a.svc.DB.Query(ctx, `
		SELECT (COALESCE(paid_at, verified_at, created_at) AT TIME ZONE $2)::date AS day,
		       COALESCE(SUM(amount_minor), 0)::bigint
		FROM booking_payments
		WHERE customer_id = $1 AND status IN ('successful', 'refund_pending', 'refunded')
		  AND COALESCE(paid_at, verified_at, created_at) >= now() - interval '370 days'
		GROUP BY day`, customerID, tz)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byDay := map[string]int64{}
	for rows.Next() {
		var day time.Time
		var amount int64
		if rows.Scan(&day, &amount) == nil {
			byDay[day.In(loc).Format("2006-01-02")] = amount
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	daily := make([]gin.H, 0, 14)
	for i := 13; i >= 0; i-- {
		day := todayStart.AddDate(0, 0, -i)
		daily = append(daily, gin.H{
			"date": day.Format("2006-01-02"), "label": day.Format("Mon"),
			"spent_minor": byDay[day.Format("2006-01-02")],
		})
	}

	weekly := make([]gin.H, 0, 12)
	for i := 11; i >= 0; i-- {
		weekStart := todayStart.AddDate(0, 0, -((int(todayStart.Weekday())+6)%7)-i*7)
		var sum int64
		for d := 0; d < 7; d++ {
			sum += byDay[weekStart.AddDate(0, 0, d).Format("2006-01-02")]
		}
		weekly = append(weekly, gin.H{
			"start": weekStart.Format("2006-01-02"), "label": weekStart.Format("2 Jan"),
			"spent_minor": sum,
		})
	}

	monthly := make([]gin.H, 0, 12)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	for i := 11; i >= 0; i-- {
		start := monthStart.AddDate(0, -i, 0)
		end := start.AddDate(0, 1, 0)
		var sum int64
		for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
			sum += byDay[d.Format("2006-01-02")]
		}
		monthly = append(monthly, gin.H{
			"month": start.Format("2006-01"), "label": start.Format("Jan"),
			"spent_minor": sum,
		})
	}

	return gin.H{"daily": daily, "weekly": weekly, "monthly": monthly}, nil
}

func (a *API) loadCustomerTransactions(ctx context.Context, customerID uuid.UUID) ([]gin.H, error) {
	transactions := make([]customerTransaction, 0, 24)

	paymentRows, err := a.svc.DB.Query(ctx, `
		SELECT p.id, p.reference, COALESCE(d.tracking_code, d.receipt_number, ''),
		       d.id, p.amount_minor, p.status,
		       COALESCE(p.paid_at, p.verified_at, p.created_at),
		       d.pickup_address, d.dropoff_address, p.provider
		FROM booking_payments p
		JOIN deliveries d ON d.id = p.delivery_id
		WHERE p.customer_id = $1
		  AND p.status IN ('successful', 'refund_pending', 'refunded')
		ORDER BY COALESCE(p.paid_at, p.verified_at, p.created_at) DESC
		LIMIT 12`, customerID)
	if err != nil {
		return nil, err
	}
	for paymentRows.Next() {
		var item customerTransaction
		item.Type = "payment"
		if err := paymentRows.Scan(&item.ID, &item.Reference, &item.BookingReference,
			&item.DeliveryID, &item.AmountMinor, &item.Status, &item.OccurredAt,
			&item.PickupAddress, &item.DropoffAddress, &item.Provider); err == nil {
			item.PaymentReference = item.Reference
			transactions = append(transactions, item)
		}
	}
	paymentRows.Close()
	if err := paymentRows.Err(); err != nil {
		return nil, err
	}

	refundRows, err := a.svc.DB.Query(ctx, `
		SELECT r.id, COALESCE(NULLIF(r.provider_reference, ''), p.reference),
		       p.reference, COALESCE(d.tracking_code, d.receipt_number, ''),
		       d.id, r.amount_minor, r.status, r.created_at,
		       d.pickup_address, d.dropoff_address, p.provider
		FROM payment_refunds r
		JOIN booking_payments p ON p.id = r.payment_id
		JOIN deliveries d ON d.id = r.delivery_id
		WHERE p.customer_id = $1
		ORDER BY r.created_at DESC
		LIMIT 12`, customerID)
	if err != nil {
		return nil, err
	}
	for refundRows.Next() {
		var item customerTransaction
		item.Type = "refund"
		if err := refundRows.Scan(&item.ID, &item.Reference, &item.PaymentReference,
			&item.BookingReference, &item.DeliveryID, &item.AmountMinor, &item.Status,
			&item.OccurredAt, &item.PickupAddress, &item.DropoffAddress, &item.Provider); err == nil {
			transactions = append(transactions, item)
		}
	}
	refundRows.Close()
	if err := refundRows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].OccurredAt.After(transactions[j].OccurredAt)
	})
	if len(transactions) > 12 {
		transactions = transactions[:12]
	}

	result := make([]gin.H, 0, len(transactions))
	for _, item := range transactions {
		result = append(result, gin.H{
			"id": item.ID, "type": item.Type, "reference": item.Reference,
			"payment_reference": item.PaymentReference,
			"booking_reference": item.BookingReference,
			"delivery_id":       item.DeliveryID, "amount_minor": item.AmountMinor,
			"status": item.Status, "occurred_at": item.OccurredAt,
			"pickup_address": item.PickupAddress, "dropoff_address": item.DropoffAddress,
			"provider": item.Provider,
		})
	}
	return result, nil
}

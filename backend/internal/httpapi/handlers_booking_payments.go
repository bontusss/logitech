package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/payments"
	"github.com/bol-platform/backend/internal/service"
)

// initiateBookingPayment creates a fresh Paystack checkout for the final
// booking price. Every attempt gets its own reference.
func (a *API) initiateBookingPayment(c *gin.Context) {
	user, _ := currentUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Card and transfer payments are not configured yet.")
		return
	}

	ctx := c.Request.Context()
	var booking bookingSnapshot
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CustomerID == nil || *row.CustomerID != user.ID {
			return pgx.ErrNoRows
		}
		if row.IsPaid || row.RequestStatus == requestConfirmed {
			return errAlreadyPaid
		}
		if row.RequestStatus != requestAwaitingPay {
			return errPaymentNotDue
		}
		if row.PaymentDeadline != nil && time.Now().After(*row.PaymentDeadline) {
			_, _ = tx.Exec(ctx, `UPDATE deliveries SET request_status='expired', updated_at=now() WHERE id=$1`, id)
			return errBookingExpired
		}
		if !validBookingPrice(row.PriceMinor) {
			return errPriceRequired
		}
		booking = row
		return nil
	})
	if err != nil {
		a.handlePaymentError(c, err)
		return
	}

	reference := newPaymentReference(id)
	checkout, err := a.svc.Payments.CreateCheckout(ctx, reference, booking.PriceMinor, booking.Currency,
		user.Email, a.paymentCallbackURL(id))
	if err != nil {
		a.log.Error("could not create Paystack checkout", "error", err, "booking_id", id)
		fail(c, http.StatusBadGateway, "payment_start_failed", "Could not start payment. Please try again.")
		return
	}

	_, err = a.svc.DB.Exec(ctx, `
		INSERT INTO booking_payments
			(delivery_id, company_id, customer_id, reference, amount_minor, currency, status,
			 checkout_url, provider_order_id)
		VALUES ($1, $2, $3, $4, $5, $6, 'pending', $7, $8)`,
		id, booking.CompanyID, user.ID, reference, booking.PriceMinor, booking.Currency,
		checkout.CheckoutLink, checkout.ProviderOrderID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	_, err = a.svc.DB.Exec(ctx, `
		UPDATE deliveries
		SET payment_reference = $2, payment_provider = 'paystack', payment_status = 'pending',
		    updated_at = now()
		WHERE id = $1`, id, reference)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, CompanyID: &booking.CompanyID,
		Action: "customer.payment_initialized", EntityType: "delivery", EntityID: &id,
		Metadata: map[string]any{"reference": reference, "amount_minor": booking.PriceMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusCreated, gin.H{
		"payment": gin.H{
			"reference": reference, "checkout_url": checkout.CheckoutLink,
			"amount_minor": booking.PriceMinor, "currency": booking.Currency,
		},
	})
}

func (a *API) verifyBookingPayment(c *gin.Context) {
	user, _ := currentUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	ctx := c.Request.Context()
	var (
		paymentID uuid.UUID
		reference string
		amount    int64
	)
	err = a.svc.DB.QueryRow(ctx, `
		SELECT p.id, p.reference, p.amount_minor
		FROM booking_payments p
		JOIN deliveries d ON d.id = p.delivery_id
		WHERE p.delivery_id = $1 AND d.customer_id = $2
		  AND p.status IN ('pending', 'successful')
		ORDER BY p.created_at DESC LIMIT 1`, id, user.ID).Scan(&paymentID, &reference, &amount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "payment_not_found", "Start a payment before checking its status.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Payments are not configured yet.")
		return
	}
	transaction, err := a.svc.Payments.VerifyCheckout(ctx, reference)
	if err != nil {
		a.log.Warn("could not verify Paystack payment", "error", err, "reference", reference)
		fail(c, http.StatusBadGateway, "payment_verify_failed", "Could not verify the payment yet. Try again in a moment.")
		return
	}
	if transaction.Status != "SUCCESS" {
		if transaction.Status == "REFUND" || transaction.Status == "REVERSED_BY_VENDOR" {
			_, _ = a.svc.DB.Exec(ctx, `UPDATE booking_payments SET status='reversed', failure_reason=$2 WHERE id=$1`, paymentID, transaction.Status)
		}
		fail(c, http.StatusConflict, "payment_not_successful", "This payment has not completed successfully.")
		return
	}
	if transaction.AmountMinor != amount {
		a.log.Error("Paystack payment amount mismatch", "reference", reference, "expected", amount, "got", transaction.AmountMinor)
		fail(c, http.StatusConflict, "payment_amount_mismatch", "The paid amount does not match this booking.")
		return
	}
	if err := a.confirmBookingPayment(ctx, id, paymentID, transaction.ID, "client_verification"); err != nil {
		a.handlePaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"paid": true, "booking": gin.H{"id": id, "request_status": requestConfirmed}})
}

func (a *API) paymentCallbackURL(bookingID uuid.UUID) string {
	if strings.TrimSpace(a.cfg.PaystackCallbackURL) != "" {
		return a.cfg.PaystackCallbackURL
	}
	return strings.TrimRight(a.cfg.AppURL, "/") + "/dashboard/customer/shipments?booking=" + bookingID.String() + "&payment=return"
}

func newPaymentReference(bookingID uuid.UUID) string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("BOLPAY-%s-%s", strings.ToUpper(bookingID.String()[:8]), strings.ToUpper(hex.EncodeToString(buf)))
}

func newReceiptNumber() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return "BOL-RCPT-" + strings.ToUpper(hex.EncodeToString(buf))
}

// confirmBookingPayment is the only place a booking becomes paid. It is
// idempotent, validates the amount and writes the ledger exactly once.
func (a *API) confirmBookingPayment(ctx context.Context, deliveryID, paymentID uuid.UUID, transactionID, source string) error {
	var (
		companyID    uuid.UUID
		customerID   *uuid.UUID
		price        int64
		currency     string
		isPaid       bool
		alreadyPaid  bool
		paymentState string
		paymentAmt   int64
		paymentRef   string
		trackingCode *string
		plainCode    string
	)
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT company_id, customer_id, delivery_price_minor,
			       COALESCE((SELECT currency FROM company_settings WHERE company_id = d.company_id), 'NGN'),
			       is_paid, payment_status, tracking_code
			FROM deliveries d WHERE id = $1 FOR UPDATE`, deliveryID).Scan(
			&companyID, &customerID, &price, &currency, &isPaid, &paymentState, &trackingCode); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT status, amount_minor, reference FROM booking_payments
			WHERE id = $1 AND delivery_id = $2 FOR UPDATE`, paymentID, deliveryID).Scan(
			&paymentState, &paymentAmt, &paymentRef); err != nil {
			return err
		}
		if paymentAmt != price {
			return errPaymentAmountMismatch
		}
		if isPaid {
			alreadyPaid = true
			if _, err := tx.Exec(ctx, `
				UPDATE booking_payments SET status='successful', paid_at=COALESCE(paid_at, now()),
				       verified_at=COALESCE(verified_at, now()), provider_transaction_id=COALESCE(NULLIF($2, ''), provider_transaction_id),
				       updated_at=now() WHERE id=$1`, paymentID, transactionID); err != nil {
				return err
			}
			return nil
		}

		receiptNumber := newReceiptNumber()
		receiptToken, err := randomReceiptToken()
		if err != nil {
			return err
		}
		code, codeHash, err := a.newDeliveryCode(deliveryID)
		if err != nil {
			return err
		}
		plainCode = code
		cipherCode, err := a.sealDeliveryCode(code)
		if err != nil {
			return err
		}
		commissionBPS := a.effectiveCommissionBPS(ctx, companyID, time.Now())
		fee := price * int64(commissionBPS) / 10_000
		net := price - fee

		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET is_paid = true, paid_at = now(), payment_method = 'paystack', payment_status = 'paid',
			    payment_verified_at = now(), payment_reference = $2,
			    request_status = 'confirmed', status = 'created',
			    receipt_number = $3, receipt_token = $4, receipt_issued_at = now(),
			    commission_minor = $5, provider_amount_minor = $6,
			    delivery_code_hash = $7, delivery_code_cipher = $8,
			    delivery_code_expires_at = now() + $9::interval,
			    delivery_code_attempts = 0, updated_at = now()
			WHERE id = $1`,
			deliveryID, paymentRef, receiptNumber, receiptToken, fee, net,
			codeHash, cipherCode, fmt.Sprintf("%d seconds", int(a.cfg.DeliveryCodeTTL.Seconds())))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE booking_payments
			SET status = 'successful', paid_at = now(), verified_at = now(),
			    provider_transaction_id = NULLIF($2, ''), updated_at = now()
			WHERE id = $1`, paymentID, transactionID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO provider_ledger_entries
				(company_id, delivery_id, payment_id, booking_reference, payment_reference,
				 gross_minor, commission_minor, net_minor, currency, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'pending')
			ON CONFLICT (delivery_id) DO NOTHING`,
			companyID, deliveryID, paymentID, derefString(trackingCode), paymentRef,
			price, fee, net, currency); err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, companyID, deliveryID, "confirmed",
			"Payment confirmed through Paystack", nil)
		return nil
	})
	if err != nil {
		return err
	}

	if !alreadyPaid {
		a.svc.Audit(ctx, service.AuditEntry{
			CompanyID: &companyID, Action: "booking.payment_confirmed",
			EntityType: "delivery", EntityID: &deliveryID,
			Metadata: map[string]any{"payment_id": paymentID, "reference": paymentRef, "source": source},
		})
		a.notifyBookingEvent(ctx, deliveryID, "payment_confirmed", map[string]string{
			"code": plainCode, "amount": formatMinorAmount(price, currency),
		})
	}
	return nil
}

func (a *API) paystackWebhook(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	if !payments.VerifyWebhookSignature(raw, a.cfg.PaystackWebhookKey(), c.Request.Header) {
		a.log.Warn("rejected Paystack webhook with an invalid signature")
		c.Status(http.StatusUnauthorized)
		return
	}
	event, err := payments.ParseWebhook(raw)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	ctx := c.Request.Context()
	switch event.Event {
	case "charge.success":
		reference := event.OrderReference()
		if reference == "" {
			c.Status(http.StatusOK)
			return
		}
		var paymentID, deliveryID uuid.UUID
		var amount int64
		if err := a.svc.DB.QueryRow(ctx, `
			SELECT id, delivery_id, amount_minor FROM booking_payments WHERE reference = $1`,
			reference).Scan(&paymentID, &deliveryID, &amount); err != nil {
			a.log.Warn("Paystack payment webhook for an unknown reference", "reference", reference)
			c.Status(http.StatusOK)
			return
		}
		// Never trust the webhook alone: confirm against Paystack.
		if !a.svc.Payments.Configured() {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		transaction, verifyErr := a.svc.Payments.VerifyCheckout(ctx, reference)
		if verifyErr != nil {
			a.log.Warn("could not verify a Paystack webhook payment", "reference", reference, "error", verifyErr)
			c.Status(http.StatusBadGateway)
			return
		}
		if transaction.Status != "SUCCESS" || transaction.AmountMinor != amount {
			a.log.Warn("Paystack webhook payment did not verify", "reference", reference,
				"status", transaction.Status, "expected", amount, "got", transaction.AmountMinor)
			c.Status(http.StatusOK)
			return
		}
		if err := a.confirmBookingPayment(ctx, deliveryID, paymentID, transaction.ID, "paystack_webhook"); err != nil {
			a.log.Error("could not confirm a verified Paystack payment", "error", err, "reference", reference)
			c.Status(http.StatusInternalServerError)
			return
		}
	case "charge.failed":
		reference := event.OrderReference()
		if reference != "" {
			_, _ = a.svc.DB.Exec(ctx, `
				UPDATE booking_payments SET status = 'failed', failure_reason = $2, updated_at = now()
				WHERE reference = $1 AND status = 'pending'`, reference, "Paystack reported a failed payment")
			_, _ = a.svc.DB.Exec(ctx, `
				UPDATE deliveries SET payment_status = 'failed', updated_at = now()
				WHERE payment_reference = $1 AND NOT is_paid`, reference)
		}
	case "refund.processed":
		reference := event.OrderReference()
		if reference != "" {
			_, _ = a.svc.DB.Exec(ctx, `
				UPDATE booking_payments SET status = 'reversed', updated_at = now()
				WHERE reference = $1`, reference)
		}
	case "transfer.success", "transfer.failed", "transfer.reversed":
		// Payouts are reconciled by verifying the transfer with Paystack, so a
		// forged event can never move money state.
		a.reconcilePayoutFromWebhook(ctx, event.OrderReference())
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

var (
	errAlreadyPaid           = errors.New("booking is already paid")
	errAlreadyRefunding      = errors.New("a refund is already in progress")
	errPaymentNotDue         = errors.New("booking is not awaiting payment")
	errPaymentAmountMismatch = errors.New("payment amount does not match the booking")
)

func (a *API) handlePaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(c, http.StatusNotFound, "booking_not_found", "That booking was not found.")
	case errors.Is(err, errAlreadyPaid):
		fail(c, http.StatusConflict, "already_paid", "This booking is already paid.")
	case errors.Is(err, errPaymentNotDue):
		fail(c, http.StatusConflict, "payment_not_due", "Payment is only available after the provider accepts the final price.")
	case errors.Is(err, errBookingExpired):
		fail(c, http.StatusGone, "booking_expired", "The payment window has closed. Ask the provider to re-quote.")
	case errors.Is(err, errPriceRequired):
		fail(c, http.StatusConflict, "price_required", "The provider has not set a final price yet.")
	case errors.Is(err, errPaymentAmountMismatch):
		fail(c, http.StatusConflict, "payment_amount_mismatch", "The payment does not match the booking amount.")
	default:
		a.handleServiceError(c, err)
	}
}

// requestBookingRefund initiates a Paystack refund for a paid booking. The booking
// is cancelled immediately; a provider that has already been paid leaves an
// auditable recovery record instead of rewriting the original ledger row.
func (a *API) requestBookingRefund(ctx context.Context, deliveryID uuid.UUID, reason string, actor *uuid.UUID) error {
	var (
		paymentID     uuid.UUID
		companyID     uuid.UUID
		amount        int64
		transactionID string
		paymentStatus string
		ledgerStatus  string
		ledgerPaid    bool
		refundID      uuid.UUID
	)
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT p.id, p.company_id, p.amount_minor, COALESCE(p.provider_transaction_id, ''), p.status,
			       COALESCE((SELECT status FROM provider_ledger_entries WHERE delivery_id = d.id), '')
			FROM booking_payments p
			JOIN deliveries d ON d.id = p.delivery_id
			WHERE p.delivery_id = $1 AND p.status IN ('successful', 'refund_pending', 'refunded')
			ORDER BY p.created_at DESC LIMIT 1
			FOR UPDATE OF p`, deliveryID).Scan(&paymentID, &companyID, &amount, &transactionID, &paymentStatus, &ledgerStatus)
		if err != nil {
			return err
		}
		if paymentStatus == "refunded" || paymentStatus == "refund_pending" {
			return errAlreadyRefunding
		}
		ledgerPaid = ledgerStatus == "paid"
		err = tx.QueryRow(ctx, `
			INSERT INTO payment_refunds (payment_id, delivery_id, amount_minor, reason, status, requested_by)
			VALUES ($1, $2, $3, $4, 'refund_pending', $5)
			RETURNING id`, paymentID, deliveryID, amount, strings.TrimSpace(reason), actor).Scan(&refundID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE booking_payments SET status = 'refund_pending', updated_at = now() WHERE id = $1`, paymentID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE deliveries SET payment_status = 'refund_pending', updated_at = now() WHERE id = $1`, deliveryID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE provider_ledger_entries SET status = 'reversed', updated_at = now()
			WHERE delivery_id = $1 AND status IN ('pending', 'available', 'payout_processing')`, deliveryID)
		return err
	})
	if err != nil {
		return err
	}

	refundErr := error(nil)
	if a.svc.Payments.Configured() && transactionID != "" {
		refundErr = a.svc.Payments.Refund(ctx, transactionID, amount, "BOLREF-"+refundID.String()[:8])
	} else {
		refundErr = errors.New("payment has no Paystack transaction reference")
	}

	if refundErr != nil {
		_, _ = a.svc.DB.Exec(ctx, `
			UPDATE payment_refunds SET status = 'refund_pending', failure_reason = $2, updated_at = now()
			WHERE id = $1`, refundID, refundErr.Error())
		_, _ = a.svc.DB.Exec(ctx, `
			UPDATE booking_payments SET status = 'refund_pending', failure_reason = $2, updated_at = now()
			WHERE id = $1`, paymentID, refundErr.Error())
		return nil
	}

	if _, err := a.svc.DB.Exec(ctx, `
		UPDATE payment_refunds SET status = 'refunded', updated_at = now() WHERE id = $1`, refundID); err != nil {
		return err
	}
	_, _ = a.svc.DB.Exec(ctx, `
		UPDATE booking_payments SET status = 'refunded', updated_at = now() WHERE id = $1`, paymentID)
	if ledgerPaid {
		_, _ = a.svc.DB.Exec(ctx, `
			INSERT INTO provider_recoveries (company_id, delivery_id, refund_id, amount_minor, status, note)
			VALUES ($1, $2, $3, $4, 'open', 'Refund issued after provider payout')`,
			companyID, deliveryID, refundID, amount)
	}
	_, _ = a.svc.DB.Exec(ctx, `
		UPDATE deliveries SET payment_status = 'refunded', refunded_at = now(), updated_at = now()
		WHERE id = $1`, deliveryID)
	return nil
}

var _ = db.BookingPayment{}

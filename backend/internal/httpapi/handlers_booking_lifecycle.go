package httpapi

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/service"
)

const (
	requestPending       = "pending"
	requestRevised       = "revised"
	requestAwaitingPay   = "awaiting_payment"
	requestConfirmed     = "confirmed"
	requestDeclined      = "declined"
	requestExpired       = "expired"
	requestCancelled     = "cancelled"
	deliveryCodeMaxTries = 5
)

type bookingSnapshot struct {
	ID                 uuid.UUID
	CompanyID          uuid.UUID
	CustomerID         *uuid.UUID
	Status             string
	RequestStatus      string
	PaymentStatus      string
	BookingSource      string
	TrackingCode       *string
	PriceMinor         int64
	OriginalPriceMinor int64
	RevisedPriceMinor  *int64
	QuoteNote          *string
	ProviderDeadline   *time.Time
	PaymentDeadline    *time.Time
	IsPaid             bool
	SenderName         string
	SenderPhone        string
	ReceiverName       string
	ReceiverPhone      string
	PickupAddress      string
	DropoffAddress     string
	CodeHash           *string
	CodeExpiresAt      *time.Time
	CodeAttempts       int
	CodeUsedAt         *time.Time
	DeliveryVerifiedAt *time.Time
	DisputedAt         *time.Time
	AssignedDriverID   *uuid.UUID
	CustomerEmail      string
	CustomerName       string
	CustomerPhone      string
	ProviderName       string
	Currency           string
}

func loadBookingSnapshot(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bookingSnapshot, error) {
	var b bookingSnapshot
	err := tx.QueryRow(ctx, `
		SELECT d.id, d.company_id, d.customer_id, d.status, d.request_status, d.payment_status,
		       d.booking_source, d.tracking_code, d.delivery_price_minor, d.original_price_minor,
		       d.revised_price_minor, d.quote_note, d.provider_response_deadline, d.payment_deadline,
		       d.is_paid, d.sender_name, d.sender_phone, d.receiver_name, d.receiver_phone,
		       d.pickup_address, d.dropoff_address, d.delivery_code_hash, d.delivery_code_expires_at,
		       d.delivery_code_attempts, d.delivery_code_used_at, d.delivery_verified_at, d.disputed_at,
		       d.assigned_driver_id,
		       COALESCE(u.email::text, ''), COALESCE(u.full_name, ''), COALESCE(u.phone, ''),
		       COALESCE(b.public_name, c.name), COALESCE(cs.currency, 'NGN')
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id AND c.deleted_at IS NULL
		LEFT JOIN company_branding b ON b.company_id = c.id
		LEFT JOIN company_settings cs ON cs.company_id = c.id
		LEFT JOIN users u ON u.id = d.customer_id
		WHERE d.id = $1
		FOR UPDATE OF d`, id).Scan(
		&b.ID, &b.CompanyID, &b.CustomerID, &b.Status, &b.RequestStatus, &b.PaymentStatus,
		&b.BookingSource, &b.TrackingCode, &b.PriceMinor, &b.OriginalPriceMinor,
		&b.RevisedPriceMinor, &b.QuoteNote, &b.ProviderDeadline, &b.PaymentDeadline,
		&b.IsPaid, &b.SenderName, &b.SenderPhone, &b.ReceiverName, &b.ReceiverPhone,
		&b.PickupAddress, &b.DropoffAddress, &b.CodeHash, &b.CodeExpiresAt,
		&b.CodeAttempts, &b.CodeUsedAt, &b.DeliveryVerifiedAt, &b.DisputedAt,
		&b.AssignedDriverID,
		&b.CustomerEmail, &b.CustomerName, &b.CustomerPhone,
		&b.ProviderName, &b.Currency,
	)
	return b, err
}

func (a *API) addBookingEvent(ctx context.Context, tx pgx.Tx, companyID, deliveryID uuid.UUID, status, note string, actor *uuid.UUID) {
	_, _ = tx.Exec(ctx, `
		INSERT INTO delivery_timeline_events (delivery_id, company_id, status, note, created_by)
		VALUES ($1, $2, $3, $4, $5)`, deliveryID, companyID, status, note, actor)
}

func bookingPriceOrDefault(value *int64, fallback int64) int64 {
	if value != nil {
		return *value
	}
	return fallback
}

func validBookingPrice(price int64) bool {
	return price > 0 && price <= 10_000_000_000_00
}

// quoteBookingRequest lets a provider propose a final price instead of
// accepting the listed estimate. The customer must explicitly accept it.
func (a *API) quoteBookingRequest(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "That request id is invalid.")
		return
	}
	var req struct {
		PriceMinor int64  `json:"price_minor"`
		Note       string `json:"note" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !validBookingPrice(req.PriceMinor) {
		fail(c, http.StatusBadRequest, "invalid_price", "Enter a valid final delivery price.")
		return
	}

	ctx := c.Request.Context()
	var booking bookingSnapshot
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CompanyID != tenant.CompanyID {
			return pgx.ErrNoRows
		}
		if row.RequestStatus != requestPending {
			return errRequestNotPending
		}
		if row.ProviderDeadline != nil && time.Now().After(*row.ProviderDeadline) {
			_, _ = tx.Exec(ctx, `UPDATE deliveries SET request_status='expired', updated_at=now() WHERE id=$1`, id)
			return errBookingExpired
		}
		booking = row
		note := strings.TrimSpace(req.Note)
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET revised_price_minor = $3,
			    quote_note = NULLIF($4, ''),
			    quote_proposed_at = now(),
			    request_status = 'revised',
			    price_is_estimate = false,
			    provider_response_deadline = NULL,
			    payment_deadline = now() + $5::interval,
			    updated_at = now()
			WHERE id = $1 AND company_id = $2`,
			id, tenant.CompanyID, req.PriceMinor, note,
			fmt.Sprintf("%d seconds", int(a.cfg.QuoteAcceptanceTTL.Seconds())))
		if err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, tenant.CompanyID, id, "revised",
			"Provider proposed a revised price", actorIDPointer(c))
		return nil
	})
	if err != nil {
		a.handleLifecycleError(c, err)
		return
	}

	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.booking_quote_proposed", EntityType: "delivery", EntityID: &id,
		Metadata: map[string]any{"price_minor": req.PriceMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "revised_price", map[string]string{
		"price":   formatMinorAmount(req.PriceMinor, booking.Currency),
		"note":    strings.TrimSpace(req.Note),
		"expires": formatBookingTime(bookingDeadline(a.cfg.QuoteAcceptanceTTL)),
	})
	c.JSON(http.StatusOK, gin.H{"booking": gin.H{
		"id": id, "request_status": requestRevised, "revised_price_minor": req.PriceMinor,
		"quote_note":       strings.TrimSpace(req.Note),
		"payment_deadline": bookingDeadline(a.cfg.QuoteAcceptanceTTL),
	}})
}

// acceptBookingRequest moves a pending booking to awaiting payment. The listed
// price becomes final unless the provider supplies a corrected amount. Driver
// assignment happens later, after payment is confirmed.
func (a *API) acceptBookingRequest(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "That request id is invalid.")
		return
	}
	var req struct {
		DeliveryPriceMinor *int64 `json:"delivery_price_minor"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.DeliveryPriceMinor != nil && !validBookingPrice(*req.DeliveryPriceMinor) {
		fail(c, http.StatusBadRequest, "invalid_price", "Enter a valid final delivery price.")
		return
	}

	ctx := c.Request.Context()
	var booking bookingSnapshot
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CompanyID != tenant.CompanyID {
			return pgx.ErrNoRows
		}
		if row.RequestStatus != requestPending {
			return errRequestNotPending
		}
		if row.ProviderDeadline != nil && time.Now().After(*row.ProviderDeadline) {
			_, _ = tx.Exec(ctx, `UPDATE deliveries SET request_status='expired', updated_at=now() WHERE id=$1`, id)
			return errBookingExpired
		}
		price := bookingPriceOrDefault(req.DeliveryPriceMinor, row.PriceMinor)
		if !validBookingPrice(price) {
			return errPriceRequired
		}
		booking = row
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET delivery_price_minor = $3,
			    original_price_minor = CASE WHEN original_price_minor = 0 THEN $3 ELSE original_price_minor END,
			    provider_amount_minor = $3,
			    request_status = 'awaiting_payment',
			    status = 'requested',
			    accepted_at = now(),
			    quote_accepted_at = now(),
			    price_is_estimate = false,
			    provider_response_deadline = NULL,
			    payment_deadline = now() + $4::interval,
			    updated_at = now()
			WHERE id = $1 AND company_id = $2`,
			id, tenant.CompanyID, price,
			fmt.Sprintf("%d seconds", int(a.cfg.PaymentTTL.Seconds())))
		if err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, tenant.CompanyID, id, "awaiting_payment",
			"Provider accepted the booking; payment is now due", actorIDPointer(c))
		return nil
	})
	if err != nil {
		a.handleLifecycleError(c, err)
		return
	}

	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.booking_accepted", EntityType: "delivery", EntityID: &id,
		Metadata: map[string]any{"price_minor": bookingPriceOrDefault(req.DeliveryPriceMinor, booking.PriceMinor)},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "accepted", map[string]string{
		"amount":  formatMinorAmount(bookingPriceOrDefault(req.DeliveryPriceMinor, booking.PriceMinor), booking.Currency),
		"expires": formatBookingTime(bookingDeadline(a.cfg.PaymentTTL)),
	})
	c.JSON(http.StatusOK, gin.H{"booking": gin.H{
		"id": id, "request_status": requestAwaitingPay,
		"delivery_price_minor": bookingPriceOrDefault(req.DeliveryPriceMinor, booking.PriceMinor),
		"payment_deadline":     bookingDeadline(a.cfg.PaymentTTL),
	}})
}

// saveQuotedRoute turns the price a provider quoted on a booking into a
// confirmed-price zone route. The next booking on the same lane is priced
// exactly, so the provider answers fewer quote requests and the lane fills in
// on the provider's listing.
func (a *API) saveQuotedRoute(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "That request id is invalid.")
		return
	}

	ctx := c.Request.Context()
	var route db.PricingZoneRate
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CompanyID != tenant.CompanyID {
			return pgx.ErrNoRows
		}
		switch row.RequestStatus {
		case requestRevised, requestAwaitingPay, requestConfirmed:
		default:
			return errQuoteNotPending
		}
		price := row.PriceMinor
		if row.RequestStatus == requestRevised && row.RevisedPriceMinor != nil {
			price = *row.RevisedPriceMinor
		}
		if !validBookingPrice(price) {
			return errPriceRequired
		}

		var (
			originGeoZoneID      *uuid.UUID
			destinationGeoZoneID *uuid.UUID
			weight               pgtype.Numeric
		)
		if err := tx.QueryRow(ctx, `
			SELECT origin_geo_zone_id, destination_geo_zone_id, weight_kg
			FROM deliveries WHERE id = $1 AND company_id = $2`,
			id, tenant.CompanyID).Scan(&originGeoZoneID, &destinationGeoZoneID, &weight); err != nil {
			return err
		}
		if originGeoZoneID == nil || destinationGeoZoneID == nil {
			return errRouteZonesMissing
		}

		q := a.svc.Q.WithTx(tx)
		fromZone, err := q.GetCompanyServiceZoneByGeo(ctx, db.GetCompanyServiceZoneByGeoParams{
			CompanyID: tenant.CompanyID, GeoZoneID: originGeoZoneID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			fromZone, err = q.CreateCompanyServiceZone(ctx, db.CreateCompanyServiceZoneParams{
				CompanyID: tenant.CompanyID, GeoZoneID: *originGeoZoneID,
			})
		}
		if err != nil {
			return err
		}
		toZone, err := q.GetCompanyServiceZoneByGeo(ctx, db.GetCompanyServiceZoneByGeoParams{
			CompanyID: tenant.CompanyID, GeoZoneID: destinationGeoZoneID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			toZone, err = q.CreateCompanyServiceZone(ctx, db.CreateCompanyServiceZoneParams{
				CompanyID: tenant.CompanyID, GeoZoneID: *destinationGeoZoneID,
			})
		}
		if err != nil {
			return err
		}

		route, err = q.UpsertCompanyZoneRoute(ctx, db.UpsertCompanyZoneRouteParams{
			CompanyID:                tenant.CompanyID,
			FromZoneID:               fromZone.ID,
			ToZoneID:                 toZone.ID,
			PriceMinor:               price,
			IncludedWeightKg:         weight,
			AdditionalWeightFeeMinor: 0,
			PickupAvailable:          true,
			DropoffAvailable:         true,
		})
		if err != nil {
			return err
		}
		if err := q.SetDeliverySavedRoute(ctx, db.SetDeliverySavedRouteParams{
			CompanyID: tenant.CompanyID, ID: id, SavedRouteID: uuidPointer(route.ID),
		}); err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, tenant.CompanyID, id, "route_saved",
			"Quoted lane saved as a confirmed-price route", actorIDPointer(c))
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, errRouteZonesMissing):
			fail(c, http.StatusConflict, "route_zones_missing",
				"This request has no saved pickup and drop-off zone, so it cannot become a route yet.")
		default:
			a.handleLifecycleError(c, err)
		}
		return
	}

	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.quoted_route_saved", EntityType: "pricing_zone_rate", EntityID: &route.ID,
		Metadata: map[string]any{"booking_id": id, "price_minor": route.PriceMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"route": gin.H{
		"id":           route.ID,
		"price_minor":  route.PriceMinor,
		"from_zone_id": route.FromZoneID,
		"to_zone_id":   route.ToZoneID,
		"status":       route.Status,
	}})
}

func uuidPointer(value uuid.UUID) *uuid.UUID {
	return &value
}

func (a *API) declineBookingRequest(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "That request id is invalid.")
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		fail(c, http.StatusBadRequest, "invalid_input", "Choose a reason for declining this request.")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		fail(c, http.StatusBadRequest, "reason_required", "Choose a reason for declining this request.")
		return
	}

	ctx := c.Request.Context()
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CompanyID != tenant.CompanyID {
			return pgx.ErrNoRows
		}
		if row.RequestStatus != requestPending && row.RequestStatus != requestRevised {
			return errRequestNotPending
		}
		if row.IsPaid {
			return errCannotDeclinePaid
		}
		note := "Booking request declined: " + reason
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET request_status = 'declined', status = 'cancelled', declined_at = now(),
			    declined_reason = $3,
			    provider_response_deadline = NULL, payment_deadline = NULL, updated_at = now()
			WHERE id = $1 AND company_id = $2`, id, tenant.CompanyID, reason)
		if err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, tenant.CompanyID, id, "declined", note, actorIDPointer(c))
		return nil
	})
	if err != nil {
		a.handleLifecycleError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.booking_declined", EntityType: "delivery", EntityID: &id,
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "declined", map[string]string{"note": reason})
	c.JSON(http.StatusOK, gin.H{"declined": true, "request_status": requestDeclined})
}

func (a *API) customerAcceptRevisedQuote(c *gin.Context) {
	user, _ := currentUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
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
		if row.RequestStatus != requestRevised || row.RevisedPriceMinor == nil {
			return errQuoteNotPending
		}
		if row.PaymentDeadline != nil && time.Now().After(*row.PaymentDeadline) {
			return errBookingExpired
		}
		booking = row
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET delivery_price_minor = revised_price_minor,
			    original_price_minor = CASE WHEN original_price_minor = 0 THEN revised_price_minor ELSE original_price_minor END,
			    provider_amount_minor = revised_price_minor,
			    request_status = 'awaiting_payment',
			    quote_accepted_at = now(),
			    payment_deadline = now() + $3::interval,
			    updated_at = now()
			WHERE id = $1 AND customer_id = $2`,
			id, user.ID, fmt.Sprintf("%d seconds", int(a.cfg.PaymentTTL.Seconds())))
		if err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, row.CompanyID, id, "quote_accepted",
			"Customer accepted the revised price", &user.ID)
		return nil
	})
	if err != nil {
		a.handleLifecycleError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, CompanyID: &booking.CompanyID,
		Action: "customer.booking_quote_accepted", EntityType: "delivery", EntityID: &id,
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "revised_accepted", map[string]string{
		"amount": formatMinorAmount(bookingPriceOrDefault(booking.RevisedPriceMinor, booking.PriceMinor), booking.Currency),
	})
	c.JSON(http.StatusOK, gin.H{"booking": gin.H{
		"id": id, "request_status": requestAwaitingPay,
		"delivery_price_minor": booking.RevisedPriceMinor,
		"payment_deadline":     bookingDeadline(a.cfg.PaymentTTL),
	}})
}

func (a *API) customerRejectRevisedQuote(c *gin.Context) {
	user, _ := currentUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	ctx := c.Request.Context()
	var companyID uuid.UUID
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.CustomerID == nil || *row.CustomerID != user.ID {
			return pgx.ErrNoRows
		}
		if row.RequestStatus != requestRevised {
			return errQuoteNotPending
		}
		companyID = row.CompanyID
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET request_status = 'cancelled', status = 'cancelled',
			    payment_deadline = NULL, updated_at = now()
			WHERE id = $1 AND customer_id = $2`, id, user.ID)
		if err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, row.CompanyID, id, "quote_rejected",
			"Customer rejected the revised price", &user.ID)
		return nil
	})
	if err != nil {
		a.handleLifecycleError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, CompanyID: &companyID,
		Action: "customer.booking_quote_rejected", EntityType: "delivery", EntityID: &id,
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "revised_rejected", nil)
	c.JSON(http.StatusOK, gin.H{"booking": gin.H{"id": id, "request_status": requestCancelled}})
}

// bookingReceipt returns the customer's receipt and a shareable public link.
func (a *API) bookingReceipt(c *gin.Context) {
	user, _ := currentUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	var receiptToken string
	err = a.svc.DB.QueryRow(c.Request.Context(), `
		SELECT receipt_token FROM deliveries
		WHERE id = $1 AND customer_id = $2 AND is_paid = true AND receipt_token IS NOT NULL`,
		id, user.ID).Scan(&receiptToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "receipt_not_found", "A receipt is available after payment is confirmed.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	receipt, err := a.receiptPayload(c.Request.Context(), id)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"receipt": receipt})
}

func (a *API) publicReceipt(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	if token == "" {
		fail(c, http.StatusNotFound, "receipt_not_found", "That receipt was not found.")
		return
	}
	var id uuid.UUID
	if err := a.svc.DB.QueryRow(c.Request.Context(),
		`SELECT id FROM deliveries WHERE receipt_token = $1 AND is_paid = true AND receipt_token IS NOT NULL`,
		token).Scan(&id); err != nil {
		fail(c, http.StatusNotFound, "receipt_not_found", "That receipt was not found.")
		return
	}
	receipt, err := a.receiptPayload(c.Request.Context(), id)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	receipt["share_token"] = token
	c.JSON(http.StatusOK, gin.H{"receipt": receipt})
}

func (a *API) receiptPayload(ctx context.Context, id uuid.UUID) (gin.H, error) {
	var (
		bookingCode, receiptNumber, receiptToken string
		providerName, currency, status           string
		requestStatus, paymentStatus             string
		priceMinor                               int64
		paidAt, issuedAt                         *time.Time
		paymentMethod                            *string
		deliveryVerifiedAt                       *time.Time
		senderName, receiverName                 string
		pickup, dropoff                          string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT d.tracking_code, d.receipt_number, d.receipt_token, d.delivery_price_minor,
		       d.paid_at, d.receipt_issued_at, d.payment_method, d.status, d.request_status,
		       d.payment_status, COALESCE(cs.currency, 'NGN'), COALESCE(b.public_name, c.name),
		       d.sender_name, d.receiver_name, d.pickup_address, d.dropoff_address,
		       d.delivery_verified_at
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN company_branding b ON b.company_id = c.id
		LEFT JOIN company_settings cs ON cs.company_id = c.id
		WHERE d.id = $1`, id).Scan(
		&bookingCode, &receiptNumber, &receiptToken, &priceMinor,
		&paidAt, &issuedAt, &paymentMethod, &status, &requestStatus,
		&paymentStatus, &currency, &providerName,
		&senderName, &receiverName, &pickup, &dropoff, &deliveryVerifiedAt)
	if err != nil {
		return nil, err
	}
	receiptURL := strings.TrimRight(a.cfg.AppURL, "/") + "/receipt/" + receiptToken
	return gin.H{
		"booking_reference": bookingCode, "receipt_number": receiptNumber,
		"provider_name": providerName, "sender_name": senderName, "receiver_name": receiverName,
		"pickup_address": pickup, "dropoff_address": dropoff,
		"amount_minor": priceMinor, "currency": currency,
		"paid_at": paidAt, "issued_at": issuedAt, "payment_method": paymentMethod,
		"payment_status": paymentStatus, "status": status, "request_status": requestStatus,
		"delivery_verified": deliveryVerifiedAt != nil,
		"receipt_url":       receiptURL,
		"whatsapp_share_url": fmt.Sprintf("https://wa.me/?text=%s",
			urlEncode("BOL delivery receipt "+bookingCode+" — "+formatMinorAmount(priceMinor, currency)+" · "+receiptURL)),
	}, nil
}

// verifyDeliveryByProvider completes a delivery when the provider enters the
// receiver's single-use code. The code is never returned by the API.
func (a *API) verifyDeliveryByProvider(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	var req struct {
		Code      string `json:"code" binding:"required,len=6,numeric"`
		ProofURL  string `json:"proof_of_delivery_url" binding:"max=1000"`
		Recipient string `json:"recipient_name" binding:"max=120"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_code", "Enter the six-digit delivery code from the receiver.")
		return
	}
	result, err := a.completeVerifiedDelivery(c.Request.Context(), id, &tenant.CompanyID, req.Code, actorID(c), req.ProofURL, req.Recipient, "provider")
	if err != nil {
		a.handleDeliveryVerificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// verifyDeliveryByDriver is called from the rider portal. The driver never
// receives the code from BOL; the receiver tells it to them at handover.
func (a *API) verifyDeliveryByDriver(c *gin.Context) {
	identity, ok := a.driverIdentityOrFail(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	var req struct {
		Code string `json:"code" binding:"required,len=6,numeric"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_code", "Enter the six-digit delivery code from the receiver.")
		return
	}
	var assigned *uuid.UUID
	if err := a.svc.DB.QueryRow(c.Request.Context(),
		`SELECT assigned_driver_id FROM deliveries WHERE id = $1 AND company_id = $2`,
		id, identity.CompanyID).Scan(&assigned); err != nil || assigned == nil || *assigned != identity.DriverID {
		fail(c, http.StatusNotFound, "delivery_not_found", "That delivery is not assigned to you.")
		return
	}
	result, err := a.completeVerifiedDelivery(c.Request.Context(), id, &identity.CompanyID, req.Code, nil, "", "", "driver")
	if err != nil {
		a.handleDeliveryVerificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// adminVerifyDelivery is the audited exception path for a lost code or a
// receiver who cannot provide it.
func (a *API) adminVerifyDelivery(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot complete deliveries.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	var req struct {
		Note string `json:"note" binding:"required,min=8,max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "reason_required", "Add a note explaining the exception.")
		return
	}
	ctx := c.Request.Context()
	var companyID uuid.UUID
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		companyID = row.CompanyID
		if row.Status == "delivered" {
			return nil
		}
		if !row.IsPaid {
			return errPaymentRequired
		}
		if err := markDeliveryCompleted(ctx, tx, id); err != nil {
			return err
		}
		a.addBookingEvent(ctx, tx, companyID, id, "delivered",
			"Delivery completed by admin exception: "+strings.TrimSpace(req.Note), &user.ID)
		return nil
	})
	if err != nil {
		a.handleDeliveryVerificationError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, CompanyID: &companyID,
		Action: "admin.delivery_verified_exception", EntityType: "delivery", EntityID: &id,
		Metadata: map[string]any{"note": req.Note},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.notifyBookingEvent(ctx, id, "delivered", nil)
	c.JSON(http.StatusOK, gin.H{"verified": true, "status": "delivered"})
}

var (
	errRequestNotPending   = errors.New("booking is no longer awaiting a provider response")
	errPriceRequired       = errors.New("a final delivery price is required")
	errQuoteNotPending     = errors.New("there is no revised quote awaiting a response")
	errBookingExpired      = errors.New("booking has expired")
	errCannotDeclinePaid   = errors.New("a paid booking cannot be declined")
	errPaymentRequired     = errors.New("payment must be confirmed first")
	errInvalidDeliveryCode = errors.New("delivery code is incorrect")
	errDeliveryCodeExpired = errors.New("delivery code has expired")
	errDeliveryCodeUsed    = errors.New("delivery code has already been used")
	errTooManyCodeAttempts = errors.New("too many incorrect delivery code attempts")
	errDeliveryNotStarted  = errors.New("delivery has not started yet")
	errRouteZonesMissing   = errors.New("booking has no pickup and drop-off geo zone")
)

func (a *API) handleLifecycleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(c, http.StatusNotFound, "booking_not_found", "That booking was not found.")
	case errors.Is(err, errRequestNotPending):
		fail(c, http.StatusConflict, "request_not_pending", "This request is no longer awaiting a response.")
	case errors.Is(err, errPriceRequired):
		fail(c, http.StatusBadRequest, "price_required", "Enter the final delivery price before accepting.")
	case errors.Is(err, errQuoteNotPending):
		fail(c, http.StatusConflict, "quote_not_pending", "There is no revised quote to respond to.")
	case errors.Is(err, errBookingExpired):
		fail(c, http.StatusGone, "booking_expired", "This booking has expired. Ask the customer to book again.")
	case errors.Is(err, errCannotDeclinePaid):
		fail(c, http.StatusConflict, "booking_paid", "This booking is already paid. Start a refund instead.")
	default:
		a.handleServiceError(c, err)
	}
}

func (a *API) handleDeliveryVerificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
	case errors.Is(err, errPaymentRequired):
		fail(c, http.StatusConflict, "payment_required", "Payment must be confirmed before delivery completes.")
	case errors.Is(err, errDeliveryNotStarted):
		fail(c, http.StatusConflict, "delivery_not_started", "Assign a driver and start the delivery first.")
	case errors.Is(err, errInvalidDeliveryCode):
		fail(c, http.StatusBadRequest, "invalid_delivery_code", "That delivery code is incorrect.")
	case errors.Is(err, errDeliveryCodeExpired):
		fail(c, http.StatusGone, "delivery_code_expired", "The delivery code has expired. Ask an administrator for an exception.")
	case errors.Is(err, errDeliveryCodeUsed):
		fail(c, http.StatusConflict, "delivery_code_used", "This delivery has already been completed.")
	case errors.Is(err, errTooManyCodeAttempts):
		fail(c, http.StatusTooManyRequests, "delivery_code_locked", "Too many incorrect attempts. Ask an administrator for help.")
	default:
		a.handleServiceError(c, err)
	}
}

func (a *API) completeVerifiedDelivery(ctx context.Context, id uuid.UUID, companyID *uuid.UUID, code string, actor *uuid.UUID, proofURL, recipient, source string) (gin.H, error) {
	var result gin.H
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		row, err := loadBookingSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if companyID != nil && row.CompanyID != *companyID {
			return pgx.ErrNoRows
		}
		if row.Status == "delivered" {
			result = gin.H{"verified": true, "status": "delivered", "already_completed": true}
			return nil
		}
		if row.DisputedAt != nil {
			return errPaymentRequired
		}
		if !row.IsPaid {
			return errPaymentRequired
		}
		if row.Status == "requested" || row.Status == "created" {
			return errDeliveryNotStarted
		}
		if row.CodeHash == nil || row.CodeUsedAt != nil {
			return errDeliveryCodeUsed
		}
		if row.CodeExpiresAt != nil && time.Now().After(*row.CodeExpiresAt) {
			return errDeliveryCodeExpired
		}
		if row.CodeAttempts >= a.cfg.DeliveryCodeAttempts {
			return errTooManyCodeAttempts
		}
		if !a.deliveryCodeMatches(id, code, *row.CodeHash) {
			if _, err := tx.Exec(ctx,
				`UPDATE deliveries SET delivery_code_attempts = delivery_code_attempts + 1, updated_at = now() WHERE id = $1`, id); err != nil {
				return err
			}
			return errInvalidDeliveryCode
		}
		if err := markDeliveryCompleted(ctx, tx, id); err != nil {
			return err
		}
		// Close the current leg of a partner-carrier shipment. Legacy or
		// single-leg deliveries simply have one self leg; no leg is fine too.
		if err := a.completeCurrentDeliveryLeg(ctx, tx, row.CompanyID, id); err != nil {
			return err
		}
		if strings.TrimSpace(proofURL) != "" || strings.TrimSpace(recipient) != "" {
			_, _ = tx.Exec(ctx, `
				UPDATE deliveries SET proof_of_delivery_url = NULLIF($2, ''),
				       recipient_confirmed_name = NULLIF($3, ''), updated_at = now()
				WHERE id = $1`, id, strings.TrimSpace(proofURL), strings.TrimSpace(recipient))
		}
		a.addBookingEvent(ctx, tx, row.CompanyID, id, "delivered",
			"Delivery verified with the receiver's code", actor)
		result = gin.H{"verified": true, "status": "delivered"}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result["already_completed"] == nil {
		a.svc.Audit(ctx, service.AuditEntry{
			ActorID: actor, CompanyID: companyID,
			Action: "delivery.verified", EntityType: "delivery", EntityID: &id,
			Metadata: map[string]any{"source": source},
		})
		a.notifyDeliveredForShipment(ctx, id)
	}
	return result, nil
}

func markDeliveryCompleted(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		UPDATE deliveries
		SET status = 'delivered', request_status = 'confirmed',
		    delivery_verified_at = now(), delivered_at = now(), delivery_code_used_at = now(),
		    updated_at = now()
		WHERE id = $1`, id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE provider_ledger_entries
		SET status = 'available', available_at = now(), updated_at = now()
		WHERE delivery_id = $1 AND status = 'pending'`, id)
	return err
}

func (a *API) deliveryCodeMatches(deliveryID uuid.UUID, code, expectedHash string) bool {
	mac := hmac.New(sha256.New, []byte(a.cfg.JWTSecret))
	mac.Write([]byte(deliveryID.String() + ":" + strings.TrimSpace(code)))
	return hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(expectedHash))
}

// sealDeliveryCode encrypts a delivery code so the shipper can read it later.
// The database never holds the plain code.
func (a *API) sealDeliveryCode(code string) (string, error) {
	key := sha256.Sum256([]byte(a.cfg.JWTSecret + ":delivery-code"))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(code), nil)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (a *API) openDeliveryCode(sealed string) (string, error) {
	key := sha256.Sum256([]byte(a.cfg.JWTSecret + ":delivery-code"))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	raw, err := base64.RawURLEncoding.DecodeString(sealed)
	if err != nil || len(raw) < gcm.NonceSize() {
		return "", errors.New("invalid sealed delivery code")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (a *API) newDeliveryCode(deliveryID uuid.UUID) (string, string, error) {
	limit := big.NewInt(1_000_000)
	number, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", "", err
	}
	code := fmt.Sprintf("%06d", number.Int64())
	mac := hmac.New(sha256.New, []byte(a.cfg.JWTSecret))
	mac.Write([]byte(deliveryID.String() + ":" + code))
	return code, hex.EncodeToString(mac.Sum(nil)), nil
}

func randomReceiptToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func bookingDeadline(ttl time.Duration) time.Time {
	return time.Now().Add(ttl)
}

func formatMinorAmount(minor int64, currency string) string {
	if currency == "" {
		currency = "NGN"
	}
	return fmt.Sprintf("%s %.2f", currency, float64(minor)/100)
}

func formatBookingTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func urlEncode(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, " ", "%20"), "&", "%26")
}

// compile-time guard for the sqlc row type used by other lifecycle handlers.
var _ = db.Delivery{}

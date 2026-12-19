package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/service"
)

type customerBookingDTO struct {
	ID                     uuid.UUID  `json:"id"`
	Status                 string     `json:"status"`
	RequestStatus          string     `json:"request_status"`
	TrackingCode           *string    `json:"tracking_code"`
	TrackingURL            *string    `json:"tracking_url"`
	PickupAddress          string     `json:"pickup_address"`
	DropoffAddress         string     `json:"dropoff_address"`
	PackageCategory        string     `json:"package_category"`
	ItemDescription        string     `json:"item_description"`
	WeightKg               float64    `json:"weight_kg"`
	DeliveryPriceMinor     int64      `json:"delivery_price_minor"`
	DeclaredValueMinor     int64      `json:"declared_value_minor"`
	PriceIsEstimate        bool       `json:"price_is_estimate"`
	DeliverySpeed          string     `json:"delivery_speed"`
	DistanceKm             float64    `json:"distance_km"`
	OriginalPriceMinor     int64      `json:"original_price_minor"`
	RevisedPriceMinor      *int64     `json:"revised_price_minor"`
	QuoteNote              *string    `json:"quote_note"`
	DeclinedReason         *string    `json:"declined_reason"`
	ProviderDeadline       *time.Time `json:"provider_response_deadline"`
	PaymentDeadline        *time.Time `json:"payment_deadline"`
	PaymentStatus          string     `json:"payment_status"`
	PaymentReference       *string    `json:"payment_reference"`
	ReceiptNumber          *string    `json:"receipt_number"`
	ReceiptToken           *string    `json:"receipt_token"`
	ReceiptIssuedAt        *time.Time `json:"receipt_issued_at"`
	CommissionMinor        int64      `json:"commission_minor"`
	ProviderAmountMinor    int64      `json:"provider_amount_minor"`
	DeliveredAt            *time.Time `json:"delivered_at"`
	DeliveryVerifiedAt     *time.Time `json:"delivery_verified_at"`
	DeliveryCodeSentAt     *time.Time `json:"delivery_code_sent_at"`
	DeliveryCodeExpiresAt  *time.Time `json:"delivery_code_expires_at"`
	DeliveryCode           *string    `json:"delivery_code"`
	DisputedAt             *time.Time `json:"disputed_at"`
	RefundedAt             *time.Time `json:"refunded_at"`
	SenderName             string     `json:"sender_name"`
	SenderPhone            string     `json:"sender_phone"`
	ReceiverName           string     `json:"receiver_name"`
	ReceiverPhone          string     `json:"receiver_phone"`
	Payer                  string     `json:"payer"`
	IsPaid                 bool       `json:"is_paid"`
	PaidAt                 *time.Time `json:"paid_at"`
	PaymentMethod          *string    `json:"payment_method"`
	AdditionalInstructions string     `json:"additional_instructions"`
	PackagePhotoURL        *string    `json:"package_photo_url"`
	BookingSource          string     `json:"booking_source"`
	PickupLatitude         float64    `json:"pickup_latitude"`
	PickupLongitude        float64    `json:"pickup_longitude"`
	DropoffLatitude        float64    `json:"dropoff_latitude"`
	DropoffLongitude       float64    `json:"dropoff_longitude"`
	ProviderID             uuid.UUID  `json:"provider_id"`
	ProviderSlug           string     `json:"provider_slug"`
	ProviderPhone          string     `json:"provider_phone"`
	ProviderName           string     `json:"provider_name"`
	ProviderLogoURL        *string    `json:"provider_logo_url"`
	Currency               string     `json:"currency"`
	CanCancel              bool       `json:"can_cancel"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

func customerBookingDTOFromListRow(row db.ListCustomerBookingsRow, appURL string) customerBookingDTO {
	return customerBookingDTO{
		ID:                     row.ID,
		Status:                 row.Status,
		RequestStatus:          row.RequestStatus,
		TrackingCode:           row.TrackingCode,
		TrackingURL:            customerBookingTrackingURL(row.TrackingCode, appURL),
		PickupAddress:          row.PickupAddress,
		DropoffAddress:         row.DropoffAddress,
		PackageCategory:        row.PackageCategory,
		ItemDescription:        row.ItemDescription,
		WeightKg:               numericToFloat64(row.WeightKg),
		DeliveryPriceMinor:     row.DeliveryPriceMinor,
		DeclaredValueMinor:     row.DeclaredValueMinor,
		PriceIsEstimate:        row.PriceIsEstimate,
		DeliverySpeed:          row.DeliverySpeed,
		DistanceKm:             numericToFloat64(row.DistanceKm),
		OriginalPriceMinor:     row.OriginalPriceMinor,
		RevisedPriceMinor:      int8Pointer(row.RevisedPriceMinor),
		QuoteNote:              row.QuoteNote,
		DeclinedReason:         row.DeclinedReason,
		ProviderDeadline:       row.ProviderResponseDeadline,
		PaymentDeadline:        row.PaymentDeadline,
		PaymentStatus:          row.PaymentStatus,
		PaymentReference:       row.PaymentReference,
		ReceiptNumber:          row.ReceiptNumber,
		ReceiptToken:           row.ReceiptToken,
		ReceiptIssuedAt:        row.ReceiptIssuedAt,
		CommissionMinor:        row.CommissionMinor,
		ProviderAmountMinor:    row.ProviderAmountMinor,
		DeliveredAt:            row.DeliveredAt,
		DeliveryVerifiedAt:     row.DeliveryVerifiedAt,
		DeliveryCodeSentAt:     row.DeliveryCodeSentAt,
		DeliveryCodeExpiresAt:  row.DeliveryCodeExpiresAt,
		DisputedAt:             row.DisputedAt,
		RefundedAt:             row.RefundedAt,
		SenderName:             row.SenderName,
		SenderPhone:            row.SenderPhone,
		ReceiverName:           row.ReceiverName,
		ReceiverPhone:          row.ReceiverPhone,
		Payer:                  row.Payer,
		IsPaid:                 row.IsPaid,
		PaidAt:                 row.PaidAt,
		PaymentMethod:          row.PaymentMethod,
		AdditionalInstructions: row.AdditionalInstructions,
		PackagePhotoURL:        row.PackagePhotoUrl,
		BookingSource:          row.BookingSource,
		PickupLatitude:         numericToFloat64(row.PickupLatitude),
		PickupLongitude:        numericToFloat64(row.PickupLongitude),
		DropoffLatitude:        numericToFloat64(row.DropoffLatitude),
		DropoffLongitude:       numericToFloat64(row.DropoffLongitude),
		ProviderID:             row.CompanyID,
		ProviderSlug:           row.CompanySlug,
		ProviderPhone:          row.CompanyPhone,
		ProviderName:           row.CompanyName,
		ProviderLogoURL:        row.CompanyLogoUrl,
		Currency:               row.Currency,
		CanCancel:              (row.Status == "requested" || row.Status == "created") && (row.RequestStatus == "pending" || row.RequestStatus == "revised" || row.RequestStatus == "awaiting_payment" || row.RequestStatus == "confirmed"),
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
}

func customerBookingDTOFromGetRow(row db.GetCustomerBookingRow, appURL string) customerBookingDTO {
	return customerBookingDTO{
		ID:                     row.ID,
		Status:                 row.Status,
		RequestStatus:          row.RequestStatus,
		TrackingCode:           row.TrackingCode,
		TrackingURL:            customerBookingTrackingURL(row.TrackingCode, appURL),
		PickupAddress:          row.PickupAddress,
		DropoffAddress:         row.DropoffAddress,
		PackageCategory:        row.PackageCategory,
		ItemDescription:        row.ItemDescription,
		WeightKg:               numericToFloat64(row.WeightKg),
		DeliveryPriceMinor:     row.DeliveryPriceMinor,
		DeclaredValueMinor:     row.DeclaredValueMinor,
		PriceIsEstimate:        row.PriceIsEstimate,
		DeliverySpeed:          row.DeliverySpeed,
		DistanceKm:             numericToFloat64(row.DistanceKm),
		OriginalPriceMinor:     row.OriginalPriceMinor,
		RevisedPriceMinor:      int8Pointer(row.RevisedPriceMinor),
		QuoteNote:              row.QuoteNote,
		DeclinedReason:         row.DeclinedReason,
		ProviderDeadline:       row.ProviderResponseDeadline,
		PaymentDeadline:        row.PaymentDeadline,
		PaymentStatus:          row.PaymentStatus,
		PaymentReference:       row.PaymentReference,
		ReceiptNumber:          row.ReceiptNumber,
		ReceiptToken:           row.ReceiptToken,
		ReceiptIssuedAt:        row.ReceiptIssuedAt,
		CommissionMinor:        row.CommissionMinor,
		ProviderAmountMinor:    row.ProviderAmountMinor,
		DeliveredAt:            row.DeliveredAt,
		DeliveryVerifiedAt:     row.DeliveryVerifiedAt,
		DeliveryCodeSentAt:     row.DeliveryCodeSentAt,
		DeliveryCodeExpiresAt:  row.DeliveryCodeExpiresAt,
		DisputedAt:             row.DisputedAt,
		RefundedAt:             row.RefundedAt,
		SenderName:             row.SenderName,
		SenderPhone:            row.SenderPhone,
		ReceiverName:           row.ReceiverName,
		ReceiverPhone:          row.ReceiverPhone,
		Payer:                  row.Payer,
		IsPaid:                 row.IsPaid,
		PaidAt:                 row.PaidAt,
		PaymentMethod:          row.PaymentMethod,
		AdditionalInstructions: row.AdditionalInstructions,
		PackagePhotoURL:        row.PackagePhotoUrl,
		BookingSource:          row.BookingSource,
		PickupLatitude:         numericToFloat64(row.PickupLatitude),
		PickupLongitude:        numericToFloat64(row.PickupLongitude),
		DropoffLatitude:        numericToFloat64(row.DropoffLatitude),
		DropoffLongitude:       numericToFloat64(row.DropoffLongitude),
		ProviderID:             row.CompanyID,
		ProviderSlug:           row.CompanySlug,
		ProviderPhone:          row.CompanyPhone,
		ProviderName:           row.CompanyName,
		ProviderLogoURL:        row.CompanyLogoUrl,
		Currency:               row.Currency,
		CanCancel:              (row.Status == "requested" || row.Status == "created") && (row.RequestStatus == "pending" || row.RequestStatus == "revised" || row.RequestStatus == "awaiting_payment" || row.RequestStatus == "confirmed"),
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
}

func customerBookingTrackingURL(code *string, appURL string) *string {
	if code == nil {
		return nil
	}
	value := strings.TrimRight(appURL, "/") + "/track/" + *code
	return &value
}

func (a *API) listCustomerBookings(c *gin.Context) {
	user, _ := currentUser(c)
	rows, err := a.svc.Q.ListCustomerBookings(c.Request.Context(), &user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	result := make([]customerBookingDTO, 0, len(rows))
	for _, row := range rows {
		booking := customerBookingDTOFromListRow(row, a.cfg.AppURL)
		a.revealDeliveryCode(c.Request.Context(), &booking)
		result = append(result, booking)
	}
	c.JSON(http.StatusOK, gin.H{"bookings": result})
}

func (a *API) getCustomerBooking(c *gin.Context) {
	user, _ := currentUser(c)
	bookingID, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	row, err := a.svc.Q.GetCustomerBooking(c.Request.Context(), db.GetCustomerBookingParams{
		ID:         bookingID,
		CustomerID: &user.ID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "booking_not_found", "That booking was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	booking := customerBookingDTOFromGetRow(row, a.cfg.AppURL)
	a.revealDeliveryCode(c.Request.Context(), &booking)
	response := gin.H{"booking": booking}
	if shipment, shipErr := a.shipmentTimelineForDelivery(c.Request.Context(), bookingID); shipErr != nil {
		a.log.Warn("could not build customer shipment timeline", "delivery_id", bookingID, "error", shipErr)
	} else {
		response["shipment"] = shipment
	}
	c.JSON(http.StatusOK, response)
}

// revealDeliveryCode attaches the handover code to a paid booking. Bookings
// created before the encrypted copy was stored get one fresh code.
func (a *API) revealDeliveryCode(ctx context.Context, booking *customerBookingDTO) {
	if booking == nil || !booking.IsPaid || booking.DeliveryVerifiedAt != nil ||
		booking.Status == "delivered" || booking.Status == "cancelled" {
		return
	}
	var (
		cipherText *string
		hash       *string
		usedAt     *time.Time
	)
	if err := a.svc.DB.QueryRow(ctx,
		`SELECT delivery_code_cipher, delivery_code_hash, delivery_code_used_at FROM deliveries WHERE id = $1`,
		booking.ID).Scan(&cipherText, &hash, &usedAt); err != nil {
		return
	}
	if hash == nil || usedAt != nil {
		return
	}
	if code, err := a.deliveryCodeValue(ctx, booking.ID, cipherText); err == nil {
		booking.DeliveryCode = &code
	}
}

func (a *API) deliveryCodeValue(ctx context.Context, deliveryID uuid.UUID, cipherText *string) (string, error) {
	if cipherText != nil && strings.TrimSpace(*cipherText) != "" {
		return a.openDeliveryCode(*cipherText)
	}
	code, codeHash, err := a.newDeliveryCode(deliveryID)
	if err != nil {
		return "", err
	}
	sealed, err := a.sealDeliveryCode(code)
	if err != nil {
		return "", err
	}
	if _, err := a.svc.DB.Exec(ctx, `
		UPDATE deliveries
		SET delivery_code_hash = $2, delivery_code_cipher = $3,
		    delivery_code_expires_at = now() + $4::interval,
		    delivery_code_attempts = 0, updated_at = now()
		WHERE id = $1`, deliveryID, codeHash, sealed,
		fmt.Sprintf("%d seconds", int(a.cfg.DeliveryCodeTTL.Seconds()))); err != nil {
		return "", err
	}
	return code, nil
}

func (a *API) cancelCustomerBooking(c *gin.Context) {
	user, _ := currentUser(c)
	bookingID, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	ctx := c.Request.Context()
	var wasPaid bool
	_ = a.svc.DB.QueryRow(ctx, `SELECT is_paid FROM deliveries WHERE id = $1 AND customer_id = $2`, bookingID, user.ID).Scan(&wasPaid)
	tx, err := a.svc.DB.Begin(ctx)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	qtx := a.svc.Q.WithTx(tx)
	row, err := qtx.CancelCustomerBooking(ctx, db.CancelCustomerBookingParams{
		ID:         bookingID,
		CustomerID: &user.ID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusConflict, "cancellation_not_allowed", "This shipment has already moved and can no longer be cancelled online. Contact the provider for help.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	_, err = qtx.AddDeliveryTimelineEvent(ctx, db.AddDeliveryTimelineEventParams{
		DeliveryID: bookingID,
		CompanyID:  row.CompanyID,
		Status:     "cancelled",
		Note:       ptrString("Cancelled by the customer from their dashboard."),
		CreatedBy:  &user.ID,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID:    &user.ID,
		CompanyID:  &row.CompanyID,
		Action:     "customer.booking_cancelled",
		EntityType: "delivery",
		EntityID:   &bookingID,
		Metadata:   map[string]any{"tracking_code": row.TrackingCode, "paid": wasPaid},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	if wasPaid {
		if err := a.requestBookingRefund(ctx, bookingID, "Customer cancelled before pickup", &user.ID); err != nil {
			a.log.Error("could not start refund for cancelled booking", "booking_id", bookingID, "error", err)
		}
	}
	a.notifyBookingEvent(ctx, bookingID, "cancelled", nil)
	c.JSON(http.StatusOK, gin.H{
		"booking": gin.H{
			"id":     row.ID,
			"status": row.Status,
		},
	})
}

func publicBookingSummary(row db.GetBookingForClaimRow, appURL string) gin.H {
	summary := gin.H{
		"reference":      row.ID,
		"request_status": row.RequestStatus,
	}
	if row.TrackingCode != nil {
		summary["tracking_code"] = *row.TrackingCode
		summary["tracking_url"] = strings.TrimRight(appURL, "/") + "/track/" + *row.TrackingCode
	}
	return summary
}

// claimPublicBooking links a booking made on a provider's public page to a
// customer account. Anonymous visitors create their account in the same step;
// signed-in customers simply attach the booking to the active session.
func (a *API) claimPublicBooking(c *gin.Context) {
	reference, err := uuid.Parse(strings.TrimSpace(c.Param("reference")))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}

	ctx := c.Request.Context()
	booking, err := a.svc.Q.GetBookingForClaim(ctx, reference)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "booking_not_found", "That booking was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	if booking.CustomerID != nil {
		user, ok := currentUser(c)
		if ok && user.ID == *booking.CustomerID {
			c.JSON(http.StatusOK, gin.H{
				"linked":  true,
				"booking": publicBookingSummary(booking, a.cfg.AppURL),
			})
			return
		}
		fail(c, http.StatusConflict, "booking_already_claimed", "This booking is already linked to a customer account.")
		return
	}

	user, signedIn := currentUser(c)
	var session service.Session
	if !signedIn {
		var req struct {
			FullName string `json:"full_name" binding:"required,min=2,max=120"`
			Email    string `json:"email" binding:"required,email,max=254"`
			Phone    string `json:"phone" binding:"omitempty,max=30"`
			Password string `json:"password" binding:"required,min=8,max=128"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_input", "Enter your name, email and a password of at least 8 characters.")
			return
		}

		session, err = a.svc.RegisterCustomer(ctx, req.FullName, req.Email, req.Password, req.Phone, c.ClientIP(), c.Request.UserAgent())
		if err != nil {
			a.handleServiceError(c, err)
			return
		}
		a.setSessionCookies(c, session)
		user = session.User
	}

	claimed, err := a.svc.Q.ClaimBookingForCustomer(ctx, db.ClaimBookingForCustomerParams{
		ID:         reference,
		CustomerID: &user.ID,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if claimed == 0 {
		fail(c, http.StatusConflict, "booking_already_claimed", "This booking is already linked to a customer account.")
		return
	}

	a.svc.Audit(ctx, service.AuditEntry{
		ActorID:    &user.ID,
		CompanyID:  &booking.CompanyID,
		Action:     "customer.booking_linked",
		EntityType: "delivery",
		EntityID:   &reference,
		Metadata:   map[string]any{"registered": !signedIn},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	providerName := ""
	if company, compErr := a.svc.Q.GetCompanyByID(ctx, booking.CompanyID); compErr != nil {
		a.svc.Log.Warn("could not load the provider for the booking confirmation", "company_id", booking.CompanyID, "error", compErr)
	} else {
		providerName = company.Name
		a.notifyClaimedBooking(ctx, user.ID, user.Email, stringValue(user.Phone), user.FullName, company.Name, booking.TrackingCode)
	}
	a.notifyBookingClaimed(ctx, user.ID, providerName, reference, booking.TrackingCode)

	payload := gin.H{
		"linked":  true,
		"booking": publicBookingSummary(booking, a.cfg.AppURL),
	}
	status := http.StatusOK
	if !signedIn {
		status = http.StatusCreated
		sessionDTO := toSessionDTO(session)
		payload["user"] = sessionDTO.User
		payload["companies"] = sessionDTO.Companies
		payload["access_token"] = sessionDTO.AccessToken
		payload["expires_in"] = sessionDTO.ExpiresIn
		if sessionDTO.DevVerificationToken != "" {
			payload["dev_verification_token"] = sessionDTO.DevVerificationToken
		}
	}
	c.JSON(status, payload)
}

func (a *API) listCompanyCustomers(c *gin.Context) {
	tenant, _ := currentTenant(c)
	rows, err := a.svc.Q.ListCompanyCustomers(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"customers": rows})
}

func (a *API) listCompanyCustomerBookings(c *gin.Context) {
	tenant, _ := currentTenant(c)
	customerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_customer", "That customer id is invalid.")
		return
	}
	rows, err := a.svc.Q.ListCompanyCustomerDeliveries(c.Request.Context(), db.ListCompanyCustomerDeliveriesParams{
		CompanyID:  tenant.CompanyID,
		CustomerID: &customerID,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	result := make([]deliveryDTO, 0, len(rows))
	for _, row := range rows {
		result = append(result, deliveryDTO{
			ID:                     row.ID,
			SenderName:             row.SenderName,
			SenderPhone:            row.SenderPhone,
			ReceiverName:           row.ReceiverName,
			ReceiverPhone:          row.ReceiverPhone,
			PickupAddress:          row.PickupAddress,
			DropoffAddress:         row.DropoffAddress,
			ItemDescription:        row.ItemDescription,
			DeclaredValueMinor:     row.DeclaredValueMinor,
			DeliveryPriceMinor:     row.DeliveryPriceMinor,
			Payer:                  row.Payer,
			IsPaid:                 row.IsPaid,
			PaidAt:                 row.PaidAt,
			PaymentMethod:          row.PaymentMethod,
			AssignedDriverID:       row.AssignedDriverID,
			AssignedDriverName:     row.AssignedDriverName,
			PackageCategory:        row.PackageCategory,
			WeightKg:               numericToFloat64(row.WeightKg),
			AdditionalInstructions: row.AdditionalInstructions,
			PackagePhotoURL:        row.PackagePhotoUrl,
			PriceIsEstimate:        row.PriceIsEstimate,
			BookingSource:          row.BookingSource,
			DeliverySpeed:          row.DeliverySpeed,
			DistanceKm:             numericToFloat64(row.DistanceKm),
			Status:                 row.Status,
			RequestStatus:          row.RequestStatus,
			TrackingCode:           row.TrackingCode,
			RiderLinkToken:         row.RiderLinkToken,
			TrackingURL:            deliveryTrackingURL(row.TrackingCode, a.cfg.AppURL),
			CreatedAt:              row.CreatedAt,
			UpdatedAt:              row.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"deliveries": result})
}

package httpapi

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/mailer"
	"github.com/bol-platform/backend/internal/whatsapp"
)

// trackingDetails returns the tracking code and public tracking URL for a
// delivery, both empty when no code exists yet.
func trackingDetails(appURL string, code *string) (string, string) {
	if code == nil {
		return "", ""
	}
	value := strings.TrimSpace(*code)
	if value == "" {
		return "", ""
	}
	return value, strings.TrimRight(appURL, "/") + "/track/" + value
}

// notifyBookingCreated sends the confirmation for a booking made while signed
// in. Anonymous booking-page requests are confirmed when the customer claims
// the booking. Email and WhatsApp both go through their shared notifier.
func (a *API) notifyBookingCreated(ctx context.Context, to, phone, fullName, providerName string, delivery db.Delivery, currency string) {
	code, trackingURL := trackingDetails(a.cfg.AppURL, delivery.TrackingCode)
	amount := ""
	if delivery.DeliveryPriceMinor > 0 {
		amount = mailer.FormatAmount(delivery.DeliveryPriceMinor, currency)
	}
	a.notifyBookingConfirmation(ctx, to, mailer.BookingEmail{
		FullName:       fullName,
		ProviderName:   providerName,
		TrackingCode:   code,
		TrackingURL:    trackingURL,
		PickupAddress:  delivery.PickupAddress,
		DropoffAddress: delivery.DropoffAddress,
		PriceMinor:     delivery.DeliveryPriceMinor,
		Currency:       currency,
	})
	a.svc.SendWhatsAppBookingConfirmation(ctx, phone, whatsapp.BookingConfirmation{
		FullName:       fullName,
		ProviderName:   providerName,
		TrackingCode:   code,
		TrackingURL:    trackingURL,
		PickupAddress:  delivery.PickupAddress,
		DropoffAddress: delivery.DropoffAddress,
		Amount:         amount,
	})
}

// notifyClaimedBooking confirms a booking that was created anonymously and has
// now been linked to a customer account.
func (a *API) notifyClaimedBooking(ctx context.Context, to, phone, fullName, providerName string, code *string) {
	trackingCode, trackingURL := trackingDetails(a.cfg.AppURL, code)
	a.notifyBookingConfirmation(ctx, to, mailer.BookingEmail{
		FullName:     fullName,
		ProviderName: providerName,
		TrackingCode: trackingCode,
		TrackingURL:  trackingURL,
	})
	a.svc.SendWhatsAppBookingConfirmation(ctx, phone, whatsapp.BookingConfirmation{
		FullName:     fullName,
		ProviderName: providerName,
		TrackingCode: trackingCode,
		TrackingURL:  trackingURL,
	})
}

func (a *API) notifyBookingConfirmation(ctx context.Context, to string, email mailer.BookingEmail) {
	if strings.TrimSpace(to) == "" {
		return
	}
	if err := a.svc.Mailer.SendBookingConfirmation(ctx, to, email); err != nil {
		a.log.Error("could not send booking confirmation", "tracking_code", email.TrackingCode, "error", err)
	}
}

// notifyProviderBookingRequest alerts the provider's business email when a new
// booking request arrives.
func (a *API) notifyProviderBookingRequest(ctx context.Context, to, companyName string, delivery db.Delivery, currency string) {
	if strings.TrimSpace(to) == "" {
		return
	}
	code, _ := trackingDetails(a.cfg.AppURL, delivery.TrackingCode)
	if err := a.svc.Mailer.SendBookingRequestAlert(ctx, to, mailer.BookingRequestEmail{
		CompanyName:     companyName,
		CustomerName:    delivery.SenderName,
		CustomerPhone:   delivery.SenderPhone,
		PickupAddress:   delivery.PickupAddress,
		DropoffAddress:  delivery.DropoffAddress,
		PackageCategory: delivery.PackageCategory,
		WeightKg:        numericToFloat64(delivery.WeightKg),
		PriceMinor:      delivery.DeliveryPriceMinor,
		Currency:        currency,
		TrackingCode:    code,
		RequestsURL:     strings.TrimRight(a.cfg.AppURL, "/") + "/dashboard/requests",
	}); err != nil {
		a.log.Error("could not send booking request alert", "tracking_code", code, "error", err)
	}
}

// notifyDeliveryStatus notifies the linked customer about a delivery change by
// email and, when a phone number is known, by WhatsApp. Deliveries without an
// email fall back to the phone supplied on the booking.
func (a *API) notifyDeliveryStatus(ctx context.Context, companyID, deliveryID uuid.UUID, status string) {
	var (
		email                         string
		phone                         string
		fullName                      string
		providerName                  string
		bookingPageSlug               string
		pickupAddress, dropoffAddress string
		trackingCode                  *string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT COALESCE(u.email::text, ''), COALESCE(NULLIF(u.phone, ''), d.sender_phone, ''),
		       COALESCE(u.full_name, ''), COALESCE(b.public_name, c.name), COALESCE(bp.slug, ''),
		       d.tracking_code, d.pickup_address, d.dropoff_address
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN company_branding b ON b.company_id = c.id
		LEFT JOIN booking_pages bp ON bp.company_id = c.id AND bp.is_published
		LEFT JOIN users u ON u.id = d.customer_id
		WHERE d.id = $1 AND d.company_id = $2`, deliveryID, companyID).
		Scan(&email, &phone, &fullName, &providerName, &bookingPageSlug, &trackingCode, &pickupAddress, &dropoffAddress)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not load the delivery customer for notification", "delivery_id", deliveryID, "error", err)
		}
		return
	}

	code, trackingURL := trackingDetails(a.cfg.AppURL, trackingCode)
	if strings.TrimSpace(email) != "" {
		// Reviews live on the provider's public booking page, so a delivered
		// delivery without one falls back to the standard delivered update.
		if status == "delivered" && strings.TrimSpace(bookingPageSlug) != "" {
			if err := a.svc.Mailer.SendReviewRequest(ctx, email, mailer.ReviewEmail{
				FullName:     fullName,
				ProviderName: providerName,
				TrackingCode: code,
				ReviewURL:    strings.TrimRight(a.cfg.AppURL, "/") + "/book/" + bookingPageSlug,
			}); err != nil {
				a.log.Error("could not send review request", "delivery_id", deliveryID, "error", err)
			}
		} else if err := a.svc.Mailer.SendDeliveryUpdate(ctx, email, mailer.DeliveryEmail{
			FullName:       fullName,
			ProviderName:   providerName,
			TrackingCode:   code,
			TrackingURL:    trackingURL,
			Status:         status,
			PickupAddress:  pickupAddress,
			DropoffAddress: dropoffAddress,
		}); err != nil {
			a.log.Error("could not send delivery update", "delivery_id", deliveryID, "status", status, "error", err)
		}
	}

	a.svc.SendWhatsAppDeliveryStatus(ctx, phone, whatsapp.DeliveryUpdate{
		FullName:       fullName,
		ProviderName:   providerName,
		TrackingCode:   code,
		TrackingURL:    trackingURL,
		Status:         status,
		PickupAddress:  pickupAddress,
		DropoffAddress: dropoffAddress,
	})
}

package httpapi

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/mailer"
	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/whatsapp"
)

// createNotification stores an in-app notification and dispatches Web Push.
// Failures never block the underlying business action.
func (a *API) createNotification(ctx context.Context, userID uuid.UUID, input notifications.Input) {
	if a.svc.Notifications == nil || userID == uuid.Nil {
		return
	}
	if _, err := a.svc.Notifications.Create(ctx, userID, input); err != nil {
		a.log.Warn("could not create notification", "error", err, "user_id", userID, "kind", input.Kind)
	}
}

// companyMemberIDs returns the active members of a company so an event can be
// shown to every staff member in their in-app feed.
func (a *API) companyMemberIDs(ctx context.Context, companyID uuid.UUID) []uuid.UUID {
	rows, err := a.svc.DB.Query(ctx, `
		SELECT user_id FROM company_members
		WHERE company_id = $1 AND deleted_at IS NULL AND status = 'active'`, companyID)
	if err != nil {
		a.log.Warn("could not load company members for notification", "company_id", companyID, "error", err)
		return nil
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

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
func (a *API) notifyBookingCreated(ctx context.Context, userID uuid.UUID, to, phone, fullName, providerName string, delivery db.Delivery, currency string) {
	code, trackingURL := trackingDetails(a.cfg.AppURL, delivery.TrackingCode)
	amount := ""
	if delivery.DeliveryPriceMinor > 0 {
		amount = mailer.FormatAmount(delivery.DeliveryPriceMinor, currency)
	}
	if a.svc.Notifications.Allows(ctx, userID, "bookings", "email") {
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
	}
	if a.svc.Notifications.Allows(ctx, userID, "bookings", "whatsapp") {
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
}

// notifyClaimedBooking confirms a booking that was created anonymously and has
// now been linked to a customer account.
func (a *API) notifyClaimedBooking(ctx context.Context, userID uuid.UUID, to, phone, fullName, providerName string, code *string) {
	trackingCode, trackingURL := trackingDetails(a.cfg.AppURL, code)
	if a.svc.Notifications.Allows(ctx, userID, "bookings", "email") {
		a.notifyBookingConfirmation(ctx, to, mailer.BookingEmail{
			FullName:     fullName,
			ProviderName: providerName,
			TrackingCode: trackingCode,
			TrackingURL:  trackingURL,
		})
	}
	if a.svc.Notifications.Allows(ctx, userID, "bookings", "whatsapp") {
		a.svc.SendWhatsAppBookingConfirmation(ctx, phone, whatsapp.BookingConfirmation{
			FullName:     fullName,
			ProviderName: providerName,
			TrackingCode: trackingCode,
			TrackingURL:  trackingURL,
		})
	}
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

	// The business address is company-level, so the owner decides whether it is
	// used, while every member still controls their own in-app and push alerts.
	emailAllowed := true
	var ownerID uuid.UUID
	if err := a.svc.DB.QueryRow(ctx, `SELECT owner_user_id FROM companies WHERE id = $1`, delivery.CompanyID).Scan(&ownerID); err != nil {
		a.log.Warn("could not load the company owner for the booking alert", "company_id", delivery.CompanyID, "error", err)
	} else {
		emailAllowed = a.svc.Notifications.Allows(ctx, ownerID, "bookings", "email")
	}
	if emailAllowed {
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

	body := delivery.SenderName + " · " + delivery.PickupAddress + " → " + delivery.DropoffAddress
	for _, memberID := range a.companyMemberIDs(ctx, delivery.CompanyID) {
		a.createNotification(ctx, memberID, notifications.Input{
			Kind:  "booking_request",
			Title: "New booking request",
			Body:  body,
			URL:   "/dashboard/requests",
			Data:  map[string]any{"delivery_id": delivery.ID, "tracking_code": code},
		})
	}
}

// notifySupportReport alerts the customer that their report was received and
// shows it to every active member of the provider company.
func (a *API) notifySupportReport(ctx context.Context, issue db.DeliveryIssue) {
	var (
		companyID                     uuid.UUID
		trackingCode                  *string
		pickupAddress, dropoffAddress string
		companyName                   string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT d.company_id, d.tracking_code, d.pickup_address, d.dropoff_address,
		       COALESCE(b.public_name, c.name)
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN company_branding b ON b.company_id = c.id
		WHERE d.id = $1`, issue.DeliveryID).
		Scan(&companyID, &trackingCode, &pickupAddress, &dropoffAddress, &companyName)
	if err != nil {
		a.log.Warn("could not load the delivery for a support notification", "delivery_id", issue.DeliveryID, "error", err)
		return
	}

	code, _ := trackingDetails(a.cfg.AppURL, trackingCode)
	issueLabel := strings.ReplaceAll(issue.IssueType, "_", " ")
	data := map[string]any{"issue_id": issue.ID, "delivery_id": issue.DeliveryID, "tracking_code": code}

	a.createNotification(ctx, issue.CustomerID, notifications.Input{
		Kind:  "support_report",
		Title: "Support report received",
		Body:  issueLabel + " · " + companyName,
		URL:   "/dashboard/customer/support",
		Data:  data,
	})

	for _, memberID := range a.companyMemberIDs(ctx, companyID) {
		if memberID == issue.CustomerID {
			continue
		}
		a.createNotification(ctx, memberID, notifications.Input{
			Kind:  "support_report",
			Title: "New support report",
			Body:  issueLabel + " · " + pickupAddress + " → " + dropoffAddress,
			URL:   "/dashboard/deliveries",
			Data:  data,
		})
	}
}

// notifyBookingClaimed confirms in-app that an anonymous booking now belongs to
// the signed-in customer.
func (a *API) notifyBookingClaimed(ctx context.Context, userID uuid.UUID, providerName string, deliveryID uuid.UUID, trackingCode *string) {
	code, _ := trackingDetails(a.cfg.AppURL, trackingCode)
	body := strings.TrimSpace(providerName)
	if code != "" {
		if body != "" {
			body += " · "
		}
		body += "Tracking " + code
	}
	a.createNotification(ctx, userID, notifications.Input{
		Kind:  "booking_claimed",
		Title: "Booking linked to your account",
		Body:  body,
		URL:   "/dashboard/customer/shipments?booking=" + deliveryID.String(),
		Data:  map[string]any{"delivery_id": deliveryID, "tracking_code": code},
	})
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
		customerID                    *uuid.UUID
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT COALESCE(u.email::text, ''), COALESCE(NULLIF(u.phone, ''), d.sender_phone, ''),
		       COALESCE(u.full_name, ''), COALESCE(b.public_name, c.name), COALESCE(bp.slug, ''),
		       d.tracking_code, d.pickup_address, d.dropoff_address, d.customer_id
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN company_branding b ON b.company_id = c.id
		LEFT JOIN booking_pages bp ON bp.company_id = c.id AND bp.is_published
		LEFT JOIN users u ON u.id = d.customer_id
		WHERE d.id = $1 AND d.company_id = $2`, deliveryID, companyID).
		Scan(&email, &phone, &fullName, &providerName, &bookingPageSlug, &trackingCode, &pickupAddress, &dropoffAddress, &customerID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not load the delivery customer for notification", "delivery_id", deliveryID, "error", err)
		}
		return
	}

	code, trackingURL := trackingDetails(a.cfg.AppURL, trackingCode)
	if customerID != nil {
		title, description := deliveryStatusNotification(status)
		url := trackingURL
		if url == "" {
			url = "/dashboard/customer/shipments"
		}
		if strings.TrimSpace(description) != "" {
			description += " · " + providerName
		} else {
			description = providerName
		}
		a.createNotification(ctx, *customerID, notifications.Input{
			Kind:  "delivery_status",
			Title: title,
			Body:  description,
			URL:   url,
			Data:  map[string]any{"delivery_id": deliveryID, "status": status, "tracking_code": code},
		})
	}
	emailAllowed, whatsappAllowed := true, true
	if customerID != nil {
		emailAllowed = a.svc.Notifications.Allows(ctx, *customerID, "deliveries", "email")
		whatsappAllowed = a.svc.Notifications.Allows(ctx, *customerID, "deliveries", "whatsapp")
	}
	if emailAllowed && strings.TrimSpace(email) != "" {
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

	if whatsappAllowed {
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
}

func deliveryStatusNotification(status string) (title, body string) {
	switch status {
	case "assigned":
		return "A driver is assigned", "Your package has a driver and pickup is next."
	case "picked_up":
		return "Your package was picked up", "The driver has collected your package."
	case "in_transit":
		return "Your package is in transit", "Follow the latest progress with the tracking link."
	case "delivered":
		return "Your package was delivered", "The delivery is complete."
	case "cancelled":
		return "Your delivery was cancelled", "Contact the provider if you need to rebook."
	case "created":
		return "Delivery created", "Your delivery has been recorded."
	default:
		return "Your delivery was updated", ""
	}
}

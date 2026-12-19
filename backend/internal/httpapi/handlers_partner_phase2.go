package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/mailer"
	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/whatsapp"
)

// pickupPointSnapshot is stored on deliveries.pickup_point_snapshot when the
// customer chooses collection. It freezes the final-leg collection address.
type pickupPointSnapshot struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Hours    string `json:"hours,omitempty"`
	Operator string `json:"operator"`
}

const (
	milestonePickedUp           = "picked_up"
	milestoneHandedToPartner    = "handed_to_partner"
	milestoneArrivedDestination = "arrived_destination"
	milestoneOutForDelivery     = "out_for_delivery"
	milestoneReadyForCollection = "ready_for_collection"
	milestoneDelivered          = "delivered"
)

// quoteLegSummary returns the customer-safe leg city pairs for a multi-leg
// route. Carrier names stay hidden until the customer books.
func (a *API) quoteLegSummary(ctx context.Context, companyID, routeID uuid.UUID) (bool, []service.CustomerLegSummary) {
	enabled, err := a.svc.Q.PartnerCarriersEnabledForCompany(ctx, companyID)
	if err != nil || !enabled {
		return false, nil
	}
	rows, err := a.svc.Q.ListRouteLegsByRoute(ctx, db.ListRouteLegsByRouteParams{CompanyID: companyID, RouteID: routeID})
	if err != nil || len(rows) < 2 {
		return false, nil
	}
	return true, customerLegSummaries(rows)
}

func customerLegSummaries(rows []db.ListRouteLegsByRouteRow) []service.CustomerLegSummary {
	legs := make([]service.CustomerLegSummary, 0, len(rows))
	for i, row := range rows {
		legs = append(legs, service.CustomerLegSummary{
			Sequence: i + 1,
			From:     row.RouteLeg.FromLabel,
			To:       row.RouteLeg.ToLabel,
		})
	}
	return legs
}

// routeMultiLegInfo loads the configured legs of a route and resolves the
// final-leg collection point (manual pickup address, or the partner's handover
// address). A route with fewer than two legs is a normal single-leg route.
func (a *API) routeMultiLegInfo(ctx context.Context, companyID, routeID uuid.UUID) (bool, []service.CustomerLegSummary, *pickupPointSnapshot, error) {
	rows, err := a.svc.Q.ListRouteLegsByRoute(ctx, db.ListRouteLegsByRouteParams{CompanyID: companyID, RouteID: routeID})
	if err != nil {
		return false, nil, nil, err
	}
	if len(rows) < 2 {
		return false, nil, nil, nil
	}
	final := rows[len(rows)-1]
	selfName := a.providerDisplayName(ctx, companyID)
	operatorName := selfName
	partnerAddress, partnerHours := "", ""
	if final.RouteLeg.OperatorType == service.OperatorPartner && final.RouteLeg.PartnerID != nil {
		operatorName = strings.TrimSpace(final.PartnerName)
		partner, partnerErr := a.svc.Q.GetPartner(ctx, db.GetPartnerParams{ID: *final.RouteLeg.PartnerID, CompanyID: companyID})
		if partnerErr == nil {
			if operatorName == "" {
				operatorName = strings.TrimSpace(partner.Name)
			}
			partnerAddress, partnerHours = partner.HandoverAddress, partner.HandoverHours
		}
	}
	if operatorName == "" {
		operatorName = "Carrier"
	}
	address, hours := service.ResolveCollectionPoint(final.RouteLeg.PickupAddress, final.RouteLeg.PickupHours, partnerAddress, partnerHours)
	var point *pickupPointSnapshot
	if strings.TrimSpace(address) != "" {
		point = &pickupPointSnapshot{
			Name:     operatorName,
			Address:  strings.TrimSpace(address),
			Hours:    strings.TrimSpace(hours),
			Operator: operatorName,
		}
	}
	return true, customerLegSummaries(rows), point, nil
}

// shipmentTimelineForDelivery builds the customer-safe unified timeline:
// current custodian, stale flag, legs and events. No costs or margins.
func (a *API) shipmentTimelineForDelivery(ctx context.Context, deliveryID uuid.UUID) (gin.H, error) {
	d, err := a.svc.Q.GetDeliveryFull(ctx, deliveryID)
	if err != nil {
		return nil, err
	}
	legs, err := a.svc.Q.ListDeliveryLegs(ctx, db.ListDeliveryLegsParams{DeliveryID: d.ID, CompanyID: d.CompanyID})
	if err != nil {
		return nil, err
	}
	handovers, err := a.svc.Q.ListLegHandovers(ctx, db.ListLegHandoversParams{DeliveryID: d.ID, CompanyID: d.CompanyID})
	if err != nil {
		return nil, err
	}
	events, err := a.svc.Q.ListTimelineEventsWithLeg(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	providerName := a.providerDisplayName(ctx, d.CompanyID)
	handoverByLeg := make(map[uuid.UUID]db.LegHandover, len(handovers))
	for _, handover := range handovers {
		handoverByLeg[handover.ToLegID] = handover
	}

	legItems := make([]gin.H, 0, len(legs))
	currentCustodian := providerName
	var estimated *time.Time
	stale := false
	if d.IsMultiLeg {
		for _, leg := range legs {
			item := gin.H{
				"sequence":      leg.Sequence,
				"from":          leg.FromLabel,
				"to":            leg.ToLabel,
				"operator":      leg.OperatorName,
				"operator_type": leg.OperatorType,
				"tracking_mode": leg.TrackingMode,
				"status":        leg.Status,
				"is_current":    leg.IsCurrent,
				"started_at":    leg.StartedAt,
				"expected_by":   leg.ExpectedBy,
				"completed_at":  leg.CompletedAt,
				"stale":         leg.IsCurrent && service.LegIsStale(now, leg.ExpectedBy, leg.CompletedAt),
			}
			if handover, ok := handoverByLeg[leg.ID]; ok {
				if handover.WaybillReference != "" {
					item["waybill_reference"] = handover.WaybillReference
				}
				if handover.PartnerTrackingUrl != "" {
					item["tracking_url"] = handover.PartnerTrackingUrl
				}
				item["handed_over_at"] = handover.HandedOverAt
			}
			if leg.IsCurrent {
				currentCustodian = leg.OperatorName
				estimated = leg.ExpectedBy
				stale = service.LegIsStale(now, leg.ExpectedBy, leg.CompletedAt)
			}
			legItems = append(legItems, item)
		}
	}

	lastUpdate := d.UpdatedAt
	lastSource := "system"
	if d.DeliveredAt != nil {
		lastUpdate = *d.DeliveredAt
	}
	eventItems := make([]gin.H, 0, len(events))
	for i, event := range events {
		source := event.Source
		if source == "" {
			source = "provider"
		}
		eventItems = append(eventItems, gin.H{
			"status":            event.Status,
			"note":              event.Note,
			"created_at":        event.CreatedAt,
			"custodian":         event.CustodianName,
			"source":            source,
			"leg_sequence":      event.LegSequence,
			"waybill_reference": event.WaybillReference,
			"tracking_url":      event.TrackingUrl,
			"proof_attached":    event.ProofAttached,
		})
		if i == len(events)-1 {
			lastUpdate = event.CreatedAt
			lastSource = source
		}
	}

	var pickupPoint any
	if len(d.PickupPointSnapshot) > 0 {
		_ = json.Unmarshal(d.PickupPointSnapshot, &pickupPoint)
	}
	return gin.H{
		"current_status":       d.Status,
		"request_status":       d.RequestStatus,
		"is_multi_leg":         d.IsMultiLeg,
		"final_delivery_mode":  d.FinalDeliveryMode,
		"pickup_point":         pickupPoint,
		"current_custodian":    currentCustodian,
		"last_update_at":       lastUpdate,
		"last_update_source":   lastSource,
		"estimated_delivery":   estimated,
		"stale":                stale,
		"stale_since_expected": stale,
		"legs":                 legItems,
		"events":               eventItems,
	}, nil
}

// reissueCollectionCode creates a fresh delivery code for collection. It keeps
// the same hashed code checks and attempt limits as the doorstep flow.
func (a *API) reissueCollectionCode(ctx context.Context, companyID, deliveryID uuid.UUID) string {
	code, hash, err := a.newDeliveryCode(deliveryID)
	if err != nil {
		a.log.Warn("could not create collection code", "delivery_id", deliveryID, "error", err)
		return ""
	}
	cipher, err := a.sealDeliveryCode(code)
	if err != nil {
		a.log.Warn("could not seal collection code", "delivery_id", deliveryID, "error", err)
		return ""
	}
	ttl := a.cfg.DeliveryCodeTTL
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	err = a.svc.Q.ReissueDeliveryCode(ctx, db.ReissueDeliveryCodeParams{
		ID:                 deliveryID,
		CompanyID:          companyID,
		DeliveryCodeHash:   &hash,
		DeliveryCodeCipher: &cipher,
		Column5:            pgtype.Interval{Microseconds: ttl.Microseconds(), Valid: true},
	})
	if err != nil {
		a.log.Warn("could not store collection code", "delivery_id", deliveryID, "error", err)
		return ""
	}
	return code
}

// handleLegStatusMilestones sends customer milestone notices after a leg
// status update. Each milestone is deduped per shipment.
func (a *API) handleLegStatusMilestones(ctx context.Context, companyID, deliveryID uuid.UUID, updatedLeg db.DeliveryLeg, status string) {
	legs, err := a.svc.Q.ListDeliveryLegs(ctx, db.ListDeliveryLegsParams{DeliveryID: deliveryID, CompanyID: companyID})
	if err != nil || len(legs) == 0 {
		return
	}
	lastSequence := legs[len(legs)-1].Sequence
	isLast := updatedLeg.Sequence == lastSequence
	switch status {
	case service.LegStatusPickedUp:
		if updatedLeg.Sequence == 1 {
			a.notifyShipmentMilestone(ctx, companyID, deliveryID, milestonePickedUp, nil)
		}
	case service.LegStatusArrivedAtHub:
		if isLast {
			a.notifyShipmentMilestone(ctx, companyID, deliveryID, milestoneArrivedDestination,
				map[string]string{"city": updatedLeg.ToLabel})
		}
	case service.LegStatusOutForDelivery:
		if isLast {
			a.notifyShipmentMilestone(ctx, companyID, deliveryID, milestoneOutForDelivery, nil)
		}
	case service.LegStatusReadyForCollection:
		delivery, deliveryErr := a.svc.Q.GetPartnerCarrierDelivery(ctx, db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: companyID})
		if deliveryErr != nil {
			return
		}
		extras := map[string]string{"name": "Pickup point"}
		if len(delivery.PickupPointSnapshot) > 0 {
			var point pickupPointSnapshot
			if json.Unmarshal(delivery.PickupPointSnapshot, &point) == nil {
				extras["name"] = nonEmpty(point.Name, "Pickup point")
				extras["address"] = point.Address
				extras["hours"] = point.Hours
				extras["operator"] = point.Operator
			}
		}
		// Claim first so a repeated ready_for_collection does not replace the
		// collection code after the customer already got it.
		if _, claimErr := a.svc.Q.ClaimShipmentNotification(ctx, db.ClaimShipmentNotificationParams{
			DeliveryID: deliveryID, CompanyID: companyID, Milestone: milestoneReadyForCollection,
		}); claimErr != nil {
			if !errors.Is(claimErr, pgx.ErrNoRows) {
				a.log.Warn("could not claim ready-for-collection notification", "delivery_id", deliveryID, "error", claimErr)
			}
			return
		}
		if code := a.reissueCollectionCode(ctx, companyID, deliveryID); code != "" {
			extras["code"] = code
		}
		a.sendShipmentMilestone(ctx, companyID, deliveryID, milestoneReadyForCollection, extras)
	}
}

// notifyDeliveredForShipment sends the single final "delivered" message. A
// multi-leg shipment gets the proof summary here and the old booking message
// skips its customer part; single-leg deliveries keep the old message.
func (a *API) notifyDeliveredForShipment(ctx context.Context, deliveryID uuid.UUID) {
	full, err := a.svc.Q.GetDeliveryFull(ctx, deliveryID)
	if err != nil {
		a.log.Warn("could not load delivery for final notification", "delivery_id", deliveryID, "error", err)
		a.notifyBookingEvent(ctx, deliveryID, "delivered", nil)
		return
	}
	if !full.IsMultiLeg {
		a.notifyBookingEvent(ctx, deliveryID, "delivered", nil)
		return
	}
	extras := map[string]string{}
	if full.ProofOfDeliveryUrl != nil && strings.TrimSpace(*full.ProofOfDeliveryUrl) != "" {
		extras["proof"] = "1"
	}
	if full.RecipientConfirmedName != nil && strings.TrimSpace(*full.RecipientConfirmedName) != "" {
		extras["recipient"] = strings.TrimSpace(*full.RecipientConfirmedName)
	}
	a.notifyShipmentMilestone(ctx, full.CompanyID, deliveryID, milestoneDelivered, extras)
	a.notifyBookingEvent(ctx, deliveryID, "delivered", map[string]string{"skip_customer": "1"})
}

// notifyShipmentMilestone claims the milestone in shipment_notification_log so
// it is sent once, then sends in-app, email and WhatsApp notices.
func (a *API) notifyShipmentMilestone(ctx context.Context, companyID, deliveryID uuid.UUID, milestone string, extras map[string]string) {
	if _, err := a.svc.Q.ClaimShipmentNotification(ctx, db.ClaimShipmentNotificationParams{
		DeliveryID: deliveryID, CompanyID: companyID, Milestone: milestone,
	}); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not claim shipment notification", "delivery_id", deliveryID, "milestone", milestone, "error", err)
		}
		return
	}
	a.sendShipmentMilestone(ctx, companyID, deliveryID, milestone, extras)
}

// sendShipmentMilestone sends an already-claimed milestone message.
func (a *API) sendShipmentMilestone(ctx context.Context, companyID, deliveryID uuid.UUID, milestone string, extras map[string]string) {
	delivery, err := a.svc.Q.GetDeliveryFull(ctx, deliveryID)
	if err != nil {
		a.log.Warn("could not load delivery for milestone notification", "delivery_id", deliveryID, "error", err)
		return
	}
	var (
		email        string
		phone        string
		fullName     string
		providerName string
	)
	err = a.svc.DB.QueryRow(ctx, `
		SELECT COALESCE(u.email::text, ''), COALESCE(NULLIF(u.phone, ''), d.sender_phone, ''),
		       COALESCE(u.full_name, ''), COALESCE(b.public_name, c.name)
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN company_branding b ON b.company_id = c.id
		LEFT JOIN users u ON u.id = d.customer_id
		WHERE d.id = $1`, deliveryID).Scan(&email, &phone, &fullName, &providerName)
	if err != nil {
		a.log.Warn("could not load milestone notification target", "delivery_id", deliveryID, "error", err)
		return
	}
	if strings.TrimSpace(providerName) == "" {
		providerName = a.providerDisplayName(ctx, companyID)
	}
	title, body, mailStatus, note := milestoneCopy(milestone, delivery, extras)
	code, trackingURL := trackingDetails(a.cfg.AppURL, delivery.TrackingCode)
	link := trackingURL
	if link == "" {
		link = "/dashboard/customer/shipments?booking=" + deliveryID.String()
	}
	if delivery.CustomerID != nil {
		a.createNotification(ctx, *delivery.CustomerID, notifications.Input{
			Kind:  "shipment_update",
			Title: title,
			Body:  body,
			URL:   link,
			Data: map[string]any{
				"delivery_id": deliveryID, "milestone": milestone, "tracking_code": code,
			},
		})
	}
	emailAllowed, whatsappAllowed := true, true
	if delivery.CustomerID != nil {
		emailAllowed = a.svc.Notifications.Allows(ctx, *delivery.CustomerID, "deliveries", "email")
		whatsappAllowed = a.svc.Notifications.Allows(ctx, *delivery.CustomerID, "deliveries", "whatsapp")
	}
	if emailAllowed && strings.TrimSpace(email) != "" {
		if err := a.svc.Mailer.SendDeliveryUpdate(ctx, email, mailer.DeliveryEmail{
			FullName: fullName, ProviderName: providerName, TrackingCode: code,
			TrackingURL: trackingURL, Status: mailStatus, Note: note,
			PickupAddress: delivery.PickupAddress, DropoffAddress: delivery.DropoffAddress,
		}); err != nil {
			a.log.Warn("could not send milestone email", "delivery_id", deliveryID, "milestone", milestone, "error", err)
		}
	}
	if whatsappAllowed && strings.TrimSpace(phone) != "" {
		a.svc.SendWhatsAppDeliveryStatus(ctx, phone, whatsapp.DeliveryUpdate{
			FullName: fullName, ProviderName: providerName, TrackingCode: code,
			TrackingURL: trackingURL, Status: mailStatus, Note: note,
			PickupAddress: delivery.PickupAddress, DropoffAddress: delivery.DropoffAddress,
		})
	}
}

func nonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

// milestoneCopy builds the customer wording for one milestone.
func milestoneCopy(milestone string, delivery db.Delivery, extras map[string]string) (title, body, mailStatus, note string) {
	switch milestone {
	case milestonePickedUp:
		return "Your package was picked up",
			"The provider has collected your package.",
			"picked_up", ""
	case milestoneHandedToPartner:
		carrier := nonEmpty(extras["carrier"], "the carrier")
		body = "Your package is now with " + carrier + "."
		noteParts := []string{"Carrier: " + carrier}
		if waybill := strings.TrimSpace(extras["waybill"]); waybill != "" {
			body += " Waybill " + waybill + "."
			noteParts = append(noteParts, "Waybill: "+waybill)
		}
		if url := strings.TrimSpace(extras["tracking_url"]); url != "" {
			noteParts = append(noteParts, "Carrier tracking: "+url)
		}
		return "Handed to " + carrier, body, "handed_to_partner", strings.Join(noteParts, " · ")
	case milestoneArrivedDestination:
		city := nonEmpty(extras["city"], "the destination city")
		return "Arrived in " + city,
			"Your package arrived in " + city + ".",
			"arrived_destination", ""
	case milestoneOutForDelivery:
		return "Out for delivery",
			"Your package is on the way to you.",
			"out_for_delivery", ""
	case milestoneReadyForCollection:
		name := nonEmpty(extras["name"], "Pickup point")
		address := strings.TrimSpace(extras["address"])
		hours := strings.TrimSpace(extras["hours"])
		code := strings.TrimSpace(extras["code"])
		where := name
		if address != "" {
			where += ", " + address
		}
		if hours != "" {
			where += " (" + hours + ")"
		}
		body = "Collect your package at " + where + "."
		if code != "" {
			body += " Collection code: " + code + "."
		}
		note = "Pickup point: " + where + "."
		if code != "" {
			note += " Your collection code is " + code + ". Share it only at the pickup point."
		}
		return "Ready for collection", body, "ready_for_collection", note
	case milestoneDelivered:
		body = "Your delivery is complete and verified with the receiver's code."
		noteParts := []string{}
		if recipient := strings.TrimSpace(extras["recipient"]); recipient != "" {
			body += " Received by " + recipient + "."
			noteParts = append(noteParts, "Received by "+recipient+".")
		}
		if extras["proof"] == "1" {
			body += " Proof of delivery was recorded."
			noteParts = append(noteParts, "Proof of delivery is saved on your booking.")
		}
		return "Delivered", body, "delivered", strings.Join(noteParts, " ")
	default:
		return "Shipment update", "Your shipment has a new update.", "in_transit", ""
	}
}

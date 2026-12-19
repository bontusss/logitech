package httpapi_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

type publicZoneRoutesResponse struct {
	Routes []struct {
		ID         string `json:"id"`
		IsMultiLeg bool   `json:"is_multi_leg"`
		Legs       []struct {
			Sequence int    `json:"sequence"`
			From     string `json:"from"`
			To       string `json:"to"`
		} `json:"legs"`
		CollectionPoint *struct {
			Name    string `json:"name"`
			Address string `json:"address"`
			Hours   string `json:"hours"`
		} `json:"collection_point"`
	} `json:"routes"`
}

type marketplaceQuoteView struct {
	QuoteReference  string `json:"quote_reference"`
	ProviderName    string `json:"provider_name"`
	TotalPriceMinor int64  `json:"total_price_minor"`
	IsMultiLeg      bool   `json:"is_multi_leg"`
	Legs            []struct {
		Sequence int    `json:"sequence"`
		From     string `json:"from"`
		To       string `json:"to"`
	} `json:"legs"`
}

func countShipmentMilestones(t *testing.T, env *testEnv, deliveryID string) int {
	t.Helper()
	var count int
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM shipment_notification_log WHERE delivery_id = $1`, deliveryID).Scan(&count))
	return count
}

func milestoneSent(t *testing.T, env *testEnv, deliveryID, milestone string) bool {
	t.Helper()
	var count int
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM shipment_notification_log WHERE delivery_id = $1 AND milestone = $2`,
		deliveryID, milestone).Scan(&count))
	return count == 1
}

func customerNotificationCount(t *testing.T, env *testEnv, userID, title string) int {
	t.Helper()
	var count int
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM notifications WHERE user_id = $1 AND title = $2`, userID, title).Scan(&count))
	return count
}

func TestPartnerCarrierPhase2QuoteBookingAndTimeline(t *testing.T) {
	env := newTestEnv(t)

	owner := registerCompany(t, env, "Aba Multi Freight", "phase2-quote@example.com")
	companyID := owner.Companies[0].CompanyID
	verifyCompany(t, env, companyID)
	enablePartnerCarriers(t, env, companyID)

	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/booking-page", owner.AccessToken, companyID, map[string]any{
		"slug": "aba-lagos-express", "is_published": true,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	aba := geoZoneForLga(t, env, owner.AccessToken, companyID, "Abia", "Aba South")
	lagos := geoZoneForLga(t, env, owner.AccessToken, companyID, "Lagos", "Lagos Mainland")
	originZone := createServiceZone(t, env, owner.AccessToken, companyID, aba)
	destZone := createServiceZone(t, env, owner.AccessToken, companyID, lagos)
	routeID := createRoute(t, env, owner.AccessToken, companyID, originZone, destZone, 1_000_000)

	gigID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "GIG Logistics", "partner_type": "interstate_carrier",
		"handover_address": "5 GIG Way, Lagos", "handover_hours": "Mon-Sat 8-6",
	})
	galopinID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "Galopin", "partner_type": "destination_courier",
		"handover_address": "9 Marina Road, Lagos", "handover_hours": "Mon-Sat 9-6",
	})
	routeLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 300_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2, "tracking_mode": "reference_only"},
		{"operator_type": "partner", "partner_id": galopinID, "to_geo_zone_id": lagos, "agreed_cost_minor": 150_000, "estimated_duration_hours": 3, "handover_buffer_hours": 1},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": routeLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// The provider must be listed to appear in marketplace search.
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/marketplace", owner.AccessToken, companyID, map[string]any{
		"is_listed": true, "public_description": "Multi-leg parcel delivery across Nigeria.",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	search := map[string]any{
		"service_mode": "pickup", "origin_zone_id": aba, "destination_zone_id": lagos,
		"origin_area": "Ariaria", "destination_area": "Yaba", "weight_kg": 2, "category": "other",
	}
	rec = do(t, env.router, http.MethodPost, "/api/v1/marketplace/search", "", "", search)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	// Carrier names are hidden in search results.
	require.NotContains(t, rec.Body.String(), "GIG Logistics")
	require.NotContains(t, rec.Body.String(), "Galopin")
	var found struct {
		Quotes []marketplaceQuoteView `json:"quotes"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &found))
	require.Len(t, found.Quotes, 1)
	require.True(t, found.Quotes[0].IsMultiLeg)
	require.Len(t, found.Quotes[0].Legs, 3)
	require.Equal(t, "Aba South, Abia", found.Quotes[0].Legs[0].From)
	require.Equal(t, "Lagos Mainland, Lagos", found.Quotes[0].Legs[2].To)
	require.NotContains(t, rec.Body.String(), "agreed_cost_minor")
	quoteReference := found.Quotes[0].QuoteReference

	// Public route choices show the collection point without the carrier name.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/book/aba-lagos-express/zone-routes", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "GIG Logistics")
	require.NotContains(t, rec.Body.String(), "Galopin")
	var zoneRoutes publicZoneRoutesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &zoneRoutes))
	require.Len(t, zoneRoutes.Routes, 1)
	require.True(t, zoneRoutes.Routes[0].IsMultiLeg)
	require.Len(t, zoneRoutes.Routes[0].Legs, 3)
	require.NotNil(t, zoneRoutes.Routes[0].CollectionPoint)
	require.Equal(t, "Pickup point", zoneRoutes.Routes[0].CollectionPoint.Name)
	require.Equal(t, "9 Marina Road, Lagos", zoneRoutes.Routes[0].CollectionPoint.Address)
	require.Equal(t, "Mon-Sat 9-6", zoneRoutes.Routes[0].CollectionPoint.Hours)

	// Customer books collection at the final-leg pickup point.
	customer := registerCustomer(t, env, "phase2-quote-customer@example.com")
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/book/aba-lagos-express/bookings", customer.AccessToken, "", map[string]any{
		"selected_zone_route_id": routeID,
		"origin_zone_id":         originZone,
		"destination_zone_id":    destZone,
		"sender_name":            "Ada Sender",
		"sender_phone":           "+2348011111111",
		"receiver_name":          "Bola Receiver",
		"receiver_phone":         "+2348022222222",
		"pickup_address":         "1 Aba Road, Aba",
		"dropoff_address":        "2 Marina Road, Lagos",
		"package_category":       "cloth",
		"declared_value_minor":   100_000,
		"weight_kg":              2,
		"delivery_speed":         "standard",
		"service_mode":           "pickup",
		"final_delivery_mode":    "pickup_point",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var booking struct {
		Booking struct {
			Reference     string `json:"reference"`
			TrackingCode  string `json:"tracking_code"`
			IsMultiLeg    bool   `json:"is_multi_leg"`
			FinalDelivery string `json:"final_delivery_mode"`
			PickupPoint   *struct {
				Name     string `json:"name"`
				Address  string `json:"address"`
				Hours    string `json:"hours"`
				Operator string `json:"operator"`
			} `json:"pickup_point"`
		} `json:"booking"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &booking))
	deliveryID := booking.Booking.Reference
	require.True(t, booking.Booking.IsMultiLeg)
	require.Equal(t, "pickup_point", booking.Booking.FinalDelivery)
	require.NotNil(t, booking.Booking.PickupPoint)
	require.Equal(t, "Galopin", booking.Booking.PickupPoint.Operator)
	require.Equal(t, "9 Marina Road, Lagos", booking.Booking.PickupPoint.Address)

	// The delivery row stores the collection choice and point snapshot.
	var (
		finalMode   *string
		snapshotRaw []byte
		dropoff     string
		isMulti     bool
	)
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT final_delivery_mode, pickup_point_snapshot, dropoff_address, is_multi_leg
		FROM deliveries WHERE id = $1`, deliveryID).Scan(&finalMode, &snapshotRaw, &dropoff, &isMulti))
	require.NotNil(t, finalMode)
	require.Equal(t, "pickup_point", *finalMode)
	require.True(t, isMulti)
	require.Equal(t, "9 Marina Road, Lagos", dropoff)
	var snapshot struct {
		Name     string `json:"name"`
		Address  string `json:"address"`
		Hours    string `json:"hours"`
		Operator string `json:"operator"`
	}
	require.NoError(t, json.Unmarshal(snapshotRaw, &snapshot))
	require.Equal(t, "Galopin", snapshot.Name)
	require.Equal(t, "9 Marina Road, Lagos", snapshot.Address)
	require.Equal(t, "Mon-Sat 9-6", snapshot.Hours)

	// Public tracking keeps old keys and adds the unified shipment object.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/tracking/"+booking.Booking.TrackingCode, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "agreed_cost_minor")
	var track map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &track))
	for _, key := range []string{"tracking_code", "status", "request_status", "pickup_address", "dropoff_address", "updated_at", "timeline", "shipment"} {
		require.Contains(t, track, key)
	}
	shipment, ok := track["shipment"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, true, shipment["is_multi_leg"])
	require.Equal(t, "pickup_point", shipment["final_delivery_mode"])
	require.NotNil(t, shipment["pickup_point"])
	legs, ok := shipment["legs"].([]any)
	require.True(t, ok)
	require.Len(t, legs, 3)
	lastLeg, ok := legs[2].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "Galopin", lastLeg["operator"])
	_, ok = shipment["events"].([]any)
	require.True(t, ok)

	// Customer booking detail carries the same shipment object.
	rec = do(t, env.router, http.MethodGet, "/api/v1/customer/bookings/"+deliveryID, customer.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var detail struct {
		Shipment map[string]any `json:"shipment"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.Equal(t, true, detail.Shipment["is_multi_leg"])
	require.NotEmpty(t, detail.Shipment["current_custodian"])

	// Editing the route legs after the search and booking does not change the
	// saved quote snapshot or the shipment.
	noPointID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "No Point Couriers", "partner_type": "destination_courier",
	})
	changedLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 1, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
		{"operator_type": "partner", "partner_id": noPointID, "to_geo_zone_id": lagos, "agreed_cost_minor": 2, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": changedLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(t, env.router, http.MethodGet, "/api/v1/marketplace/quotes/"+quoteReference, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var savedQuote struct {
		Quote marketplaceQuoteView `json:"quote"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &savedQuote))
	require.True(t, savedQuote.Quote.IsMultiLeg)
	require.Len(t, savedQuote.Quote.Legs, 3)

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var legsPayload struct {
		IsMultiLeg bool `json:"is_multi_leg"`
		Legs       []struct {
			Sequence int `json:"sequence"`
		} `json:"legs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.True(t, legsPayload.IsMultiLeg)
	require.Len(t, legsPayload.Legs, 3)

	// Collection is rejected on a route that no longer has a collection point.
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/book/aba-lagos-express/bookings", customer.AccessToken, "", map[string]any{
		"selected_zone_route_id": routeID, "origin_zone_id": originZone, "destination_zone_id": destZone,
		"sender_name": "Ada Sender", "sender_phone": "+2348011111111",
		"receiver_name": "Bola Receiver", "receiver_phone": "+2348022222222",
		"pickup_address": "1 Aba Road, Aba", "dropoff_address": "2 Marina Road, Lagos",
		"package_category": "cloth", "declared_value_minor": 100_000, "weight_kg": 2,
		"delivery_speed": "standard", "service_mode": "pickup", "final_delivery_mode": "pickup_point",
	})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "collection_point_unavailable")
}

func TestPartnerCarrierPhase2MilestonesDedupeAndCollection(t *testing.T) {
	env := newTestEnv(t)

	owner := registerCompany(t, env, "Two Leg Freight", "phase2-milestones@example.com")
	companyID := owner.Companies[0].CompanyID
	verifyCompany(t, env, companyID)
	enablePartnerCarriers(t, env, companyID)

	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/booking-page", owner.AccessToken, companyID, map[string]any{
		"slug": "two-leg-express", "is_published": true,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	aba := geoZoneForLga(t, env, owner.AccessToken, companyID, "Abia", "Aba South")
	lagos := geoZoneForLga(t, env, owner.AccessToken, companyID, "Lagos", "Lagos Mainland")
	originZone := createServiceZone(t, env, owner.AccessToken, companyID, aba)
	destZone := createServiceZone(t, env, owner.AccessToken, companyID, lagos)
	routeID := createRoute(t, env, owner.AccessToken, companyID, originZone, destZone, 1_000_000)

	gigID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "GIG Logistics", "partner_type": "interstate_carrier",
		"handover_address": "5 GIG Way, Lagos", "handover_hours": "Mon-Sat 8-6",
	})
	routeLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
		{
			"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos,
			"agreed_cost_minor": 300_000, "estimated_duration_hours": 2, "handover_buffer_hours": 0,
			"tracking_mode":  "provider_reported",
			"pickup_address": "12 Marina Collect Point, Lagos", "pickup_hours": "Mon-Sun 9-7",
		},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": routeLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	customer := registerCustomer(t, env, "phase2-milestones-customer@example.com")
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/book/two-leg-express/bookings", customer.AccessToken, "", map[string]any{
		"selected_zone_route_id": routeID, "origin_zone_id": originZone, "destination_zone_id": destZone,
		"sender_name": "Ada Sender", "sender_phone": "+2348011111111",
		"receiver_name": "Bola Receiver", "receiver_phone": "+2348022222222",
		"pickup_address": "1 Aba Road, Aba", "dropoff_address": "2 Marina Road, Lagos",
		"package_category": "cloth", "declared_value_minor": 100_000, "weight_kg": 2,
		"delivery_speed": "standard", "service_mode": "pickup", "final_delivery_mode": "pickup_point",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var booking struct {
		Booking struct {
			Reference    string `json:"reference"`
			TrackingCode string `json:"tracking_code"`
		} `json:"booking"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &booking))
	deliveryID := booking.Booking.Reference

	// Mark the booking paid as the Paystack callback would.
	_, err := env.pool.Exec(t.Context(), `
		UPDATE deliveries
		SET is_paid = true, payment_method = 'paystack', paid_at = now(), payment_verified_at = now(),
		    payment_status = 'paid', request_status = 'confirmed', status = 'created'
		WHERE id = $1`, deliveryID)
	require.NoError(t, err)

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var legsPayload struct {
		Legs []struct {
			ID       string `json:"id"`
			Sequence int    `json:"sequence"`
		} `json:"legs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.Len(t, legsPayload.Legs, 2)
	leg1, leg2 := legsPayload.Legs[0], legsPayload.Legs[1]

	postLegStatus := func(legID, status string) {
		t.Helper()
		res := do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+legID+"/status",
			owner.AccessToken, companyID, map[string]any{"status": status})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	}

	// Picked up.
	postLegStatus(leg1.ID, "picked_up")
	require.True(t, milestoneSent(t, env, deliveryID, "picked_up"))
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Your package was picked up"))

	// Handed to the partner (first partner handover).
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/handover",
		owner.AccessToken, companyID, map[string]any{
			"location": "Aba park", "waybill_reference": "GIG-100",
			"partner_tracking_url": "https://gig.example/GIG-100",
		})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.True(t, milestoneSent(t, env, deliveryID, "handed_to_partner"))
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Handed to GIG Logistics"))
	var handoverBody string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT body FROM notifications WHERE user_id = $1 AND title = 'Handed to GIG Logistics'`, customer.User.ID).Scan(&handoverBody))
	require.Contains(t, handoverBody, "GIG-100")

	// Arrived in the destination city (last leg), then out for delivery.
	postLegStatus(leg2.ID, "arrived_at_hub")
	require.True(t, milestoneSent(t, env, deliveryID, "arrived_destination"))
	postLegStatus(leg2.ID, "out_for_delivery")
	require.True(t, milestoneSent(t, env, deliveryID, "out_for_delivery"))

	// Ready for collection: one message with the point, hours and a fresh code.
	postLegStatus(leg2.ID, "ready_for_collection")
	require.True(t, milestoneSent(t, env, deliveryID, "ready_for_collection"))
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Ready for collection"))
	var readyBody string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT body FROM notifications WHERE user_id = $1 AND title = 'Ready for collection'`, customer.User.ID).Scan(&readyBody))
	require.Contains(t, readyBody, "GIG Logistics, 12 Marina Collect Point, Lagos (Mon-Sun 9-7)")
	codeMatch := regexp.MustCompile(`Collection code: (\d{6})`).FindStringSubmatch(readyBody)
	require.Len(t, codeMatch, 2, readyBody)
	collectionCode := codeMatch[1]

	var codeHash string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT delivery_code_hash FROM deliveries WHERE id = $1`, deliveryID).Scan(&codeHash))

	// Repeating the same status must not send a second message or replace the
	// collection code the customer already received.
	postLegStatus(leg2.ID, "ready_for_collection")
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Ready for collection"))
	var codeHashAfterRepeat string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT delivery_code_hash FROM deliveries WHERE id = $1`, deliveryID).Scan(&codeHashAfterRepeat))
	require.Equal(t, codeHash, codeHashAfterRepeat)
	require.Equal(t, 5, countShipmentMilestones(t, env, deliveryID))

	// The pickup point verifies the collection code to release the parcel.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/verify-delivery",
		owner.AccessToken, companyID, map[string]any{
			"code": collectionCode, "recipient_name": "Bola Receiver",
			"proof_of_delivery_url": "https://files.example/proofs/bola.jpg",
		})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.True(t, milestoneSent(t, env, deliveryID, "delivered"))
	require.Equal(t, 6, countShipmentMilestones(t, env, deliveryID))
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Delivered"))
	var deliveredBody string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT body FROM notifications WHERE user_id = $1 AND title = 'Delivered'`, customer.User.ID).Scan(&deliveredBody))
	require.Contains(t, deliveredBody, "Received by Bola Receiver")
	require.Contains(t, deliveredBody, "Proof of delivery was recorded")

	// A second verification does nothing and sends no duplicate message.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/verify-delivery",
		owner.AccessToken, companyID, map[string]any{"code": collectionCode})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, 1, customerNotificationCount(t, env, customer.User.ID, "Delivered"))
	require.Equal(t, 6, countShipmentMilestones(t, env, deliveryID))

	// Final public timeline shows the complete multi-leg story.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/tracking/"+booking.Booking.TrackingCode, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "agreed_cost_minor")
	var track struct {
		Shipment struct {
			CurrentStatus    string `json:"current_status"`
			FinalDelivery    string `json:"final_delivery_mode"`
			CurrentCustodian string `json:"current_custodian"`
			Stale            bool   `json:"stale"`
			Legs             []struct {
				Sequence int    `json:"sequence"`
				Operator string `json:"operator"`
				Status   string `json:"status"`
			} `json:"legs"`
			Events []struct {
				Status    string `json:"status"`
				Source    string `json:"source"`
				Custodian string `json:"custodian"`
			} `json:"events"`
		} `json:"shipment"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &track))
	require.Equal(t, "delivered", track.Shipment.CurrentStatus)
	require.Equal(t, "pickup_point", track.Shipment.FinalDelivery)
	require.False(t, track.Shipment.Stale)
	require.Len(t, track.Shipment.Legs, 2)
	require.Equal(t, "GIG Logistics", track.Shipment.Legs[1].Operator)
	require.Equal(t, "delivered", track.Shipment.Legs[1].Status)
	require.NotEmpty(t, track.Shipment.Events)
}

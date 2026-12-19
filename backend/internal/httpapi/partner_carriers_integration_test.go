package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func verifyCompany(t *testing.T, env *testEnv, companyID string) {
	t.Helper()
	_, err := env.pool.Exec(t.Context(), `
		UPDATE companies SET status = 'verified', onboarding_status = 'complete', verified_at = now()
		WHERE id = $1`, companyID)
	require.NoError(t, err)
}

func enablePartnerCarriers(t *testing.T, env *testEnv, companyID string) {
	t.Helper()
	_, err := env.pool.Exec(t.Context(), `UPDATE companies SET partner_carriers_enabled = true WHERE id = $1`, companyID)
	require.NoError(t, err)
}

func geoZoneForLga(t *testing.T, env *testEnv, token, companyID, state, lga string) string {
	t.Helper()
	rec := do(t, env.router, http.MethodGet, "/api/v1/companies/me/geo/zones?state="+state, token, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var zones geoZonesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &zones))
	for _, zone := range zones.Zones {
		if zone.ParentID == nil && zone.Lga == lga {
			return zone.ID
		}
	}
	t.Fatalf("geo zone %s, %s not found", state, lga)
	return ""
}

func createPartner(t *testing.T, env *testEnv, token, companyID string, body map[string]any) string {
	t.Helper()
	rec := do(t, env.router, http.MethodPost, "/api/v1/companies/me/partners", token, companyID, body)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var parsed struct {
		Partner struct {
			ID                 string `json:"id"`
			Name               string `json:"name"`
			VerificationStatus string `json:"verification_status"`
			Status             string `json:"status"`
		} `json:"partner"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
	require.NotEmpty(t, parsed.Partner.ID)
	require.Equal(t, "unverified", parsed.Partner.VerificationStatus)
	require.Equal(t, "active", parsed.Partner.Status)
	return parsed.Partner.ID
}

func setPartnerStatus(t *testing.T, env *testEnv, token, companyID, partnerID, status string) {
	t.Helper()
	rec := do(t, env.router, http.MethodPatch, "/api/v1/companies/me/partners/"+partnerID+"/status", token, companyID, map[string]any{"status": status})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

type routeLegsResponse struct {
	IsMultiLeg      bool     `json:"is_multi_leg"`
	WindowHours     float64  `json:"delivery_window_hours"`
	TotalLegCost    int64    `json:"total_leg_cost_minor"`
	Warnings        []string `json:"warnings"`
	Route           struct {
		FromGeoZoneID string `json:"from_geo_zone_id"`
		ToGeoZoneID   string `json:"to_geo_zone_id"`
	} `json:"route"`
	Legs []struct {
		ID            string `json:"id"`
		Sequence      int    `json:"sequence"`
		OperatorType  string `json:"operator_type"`
		PartnerName   string `json:"partner_name"`
		FromLabel     string `json:"from_label"`
		ToLabel       string `json:"to_label"`
		AgreedCost    int64  `json:"agreed_cost_minor"`
		TrackingMode  string `json:"tracking_mode"`
		PickupAddress string `json:"pickup_address"`
	} `json:"legs"`
	Margins []struct {
		Speed       string `json:"speed"`
		SellPrice   int64  `json:"sell_price_minor"`
		MarginMinor int64  `json:"margin_minor"`
		Negative    bool   `json:"negative"`
	} `json:"margins"`
}

func createRoute(t *testing.T, env *testEnv, token, companyID, fromZoneID, toZoneID string, price int64) string {
	t.Helper()
	rec := do(t, env.router, http.MethodPost, "/api/v1/companies/me/zone-routes", token, companyID, map[string]any{
		"from_zone_id":                fromZoneID,
		"to_zone_id":                  toZoneID,
		"price_minor":                 price,
		"included_weight_kg":          5,
		"additional_weight_fee_minor": 10_000,
		"pickup_available":            true,
		"dropoff_available":           true,
		"estimated_pickup_hours":      2,
		"estimated_delivery_hours":    30,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var parsed struct {
		Route struct {
			ID string `json:"id"`
		} `json:"route"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
	require.NotEmpty(t, parsed.Route.ID)
	return parsed.Route.ID
}

func TestPartnerDirectoryFeatureGateAndIsolation(t *testing.T) {
	env := newTestEnv(t)

	ownerA := registerCompany(t, env, "Aba Last Mile", "partner-a@example.com")
	companyA := ownerA.Companies[0].CompanyID
	verifyCompany(t, env, companyA)

	// Feature is off by default.
	rec := do(t, env.router, http.MethodGet, "/api/v1/companies/me/partners", ownerA.AccessToken, companyA, nil)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "partner_carriers_disabled")

	enablePartnerCarriers(t, env, companyA)

	partnerID := createPartner(t, env, ownerA.AccessToken, companyA, map[string]any{
		"name":             "GIG Logistics",
		"partner_type":     "interstate_carrier",
		"contact_person":   "Tunde",
		"contact_phone":    "+2348030000001",
		"cities_served":    []string{"Lagos", "Abuja", " lagos "},
		"handover_address": "5 GIG Way, Lagos",
		"handover_hours":   "Mon-Sat 8:00-18:00",
		"notes":            "Agreed rate 4000 per parcel",
	})

	// List returns the partner with unverified label and cleaned cities.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/partners", ownerA.AccessToken, companyA, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var list struct {
		Partners []struct {
			ID                 string   `json:"id"`
			Name               string   `json:"name"`
			CitiesServed       []string `json:"cities_served"`
			VerificationStatus string   `json:"verification_status"`
		} `json:"partners"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list.Partners, 1)
	require.Equal(t, "unverified", list.Partners[0].VerificationStatus)
	require.Equal(t, []string{"Lagos", "Abuja"}, list.Partners[0].CitiesServed)

	// Edit works and keeps the unverified label.
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/partners/"+partnerID, ownerA.AccessToken, companyA, map[string]any{
		"name":             "GIG Logistics Ltd",
		"partner_type":     "interstate_carrier",
		"handover_address": "6 GIG Way, Lagos",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "GIG Logistics Ltd")
	require.Contains(t, rec.Body.String(), "unverified")

	// Another provider cannot see or change this partner.
	ownerB := registerCompany(t, env, "Other Freight", "partner-b@example.com")
	companyB := ownerB.Companies[0].CompanyID
	verifyCompany(t, env, companyB)
	enablePartnerCarriers(t, env, companyB)

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/partners", ownerB.AccessToken, companyB, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var listB struct {
		Partners []map[string]any `json:"partners"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listB))
	require.Empty(t, listB.Partners)

	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/partners/"+partnerID, ownerB.AccessToken, companyB, map[string]any{
		"name": "Hijacked", "partner_type": "motor_park",
	})
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/partners/"+partnerID+"/status", ownerB.AccessToken, companyB, map[string]any{"status": "inactive"})
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())

	// Deactivate and reactivate.
	setPartnerStatus(t, env, ownerA.AccessToken, companyA, partnerID, "inactive")
	setPartnerStatus(t, env, ownerA.AccessToken, companyA, partnerID, "active")

	// Invalid type is rejected.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/partners", ownerA.AccessToken, companyA, map[string]any{
		"name": "Bad Type", "partner_type": "airline",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

func TestPartnerCarrierRouteLegsAndMargin(t *testing.T) {
	env := newTestEnv(t)

	owner := registerCompany(t, env, "Aba Last Mile", "route-legs@example.com")
	companyID := owner.Companies[0].CompanyID
	verifyCompany(t, env, companyID)
	enablePartnerCarriers(t, env, companyID)

	aba := geoZoneForLga(t, env, owner.AccessToken, companyID, "Abia", "Aba South")
	lagos := geoZoneForLga(t, env, owner.AccessToken, companyID, "Lagos", "Lagos Mainland")
	originZone := createServiceZone(t, env, owner.AccessToken, companyID, aba)
	destZone := createServiceZone(t, env, owner.AccessToken, companyID, lagos)
	routeID := createRoute(t, env, owner.AccessToken, companyID, originZone, destZone, 500_000)

	gigID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "GIG Logistics", "partner_type": "interstate_carrier",
		"handover_address": "5 GIG Way, Lagos", "handover_hours": "Mon-Sat 8-6",
	})
	galopinID := createPartner(t, env, owner.AccessToken, companyID, map[string]any{
		"name": "Galopin", "partner_type": "destination_courier",
	})
	setPartnerStatus(t, env, owner.AccessToken, companyID, galopinID, "inactive")

	positiveLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 300_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2, "tracking_mode": "reference_only"},
	}
	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": positiveLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var parsed routeLegsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
	require.True(t, parsed.IsMultiLeg)
	require.Len(t, parsed.Legs, 2)
	require.Equal(t, int64(400_000), parsed.TotalLegCost)
	require.Equal(t, 15.0, parsed.WindowHours)
	require.Empty(t, parsed.Warnings)
	require.Equal(t, "GIG Logistics", parsed.Legs[1].PartnerName)
	require.Equal(t, "reference_only", parsed.Legs[1].TrackingMode)
	require.NotEmpty(t, parsed.Margins)
	require.Equal(t, int64(100_000), parsed.Margins[0].MarginMinor)
	require.False(t, parsed.Margins[0].Negative)

	// Route window is written back to the route for search and booking.
	var estimatedHours float64
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT estimated_delivery_hours FROM pricing_zone_rates WHERE id = $1`, routeID).Scan(&estimatedHours))
	require.Equal(t, 15.0, estimatedHours)

	// Negative margin is a warning, never a block.
	expensiveLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 400_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 300_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": expensiveLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
	require.Equal(t, int64(700_000), parsed.TotalLegCost)
	require.Contains(t, parsed.Warnings, "negative_margin")
	require.True(t, parsed.Margins[0].Negative)
	require.Equal(t, int64(-200_000), parsed.Margins[0].MarginMinor)

	// Inactive partner is rejected.
	withInactive := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
		{"operator_type": "partner", "partner_id": galopinID, "to_geo_zone_id": lagos, "agreed_cost_minor": 100_000, "estimated_duration_hours": 4, "handover_buffer_hours": 1},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": withInactive})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())

	// Another company's partner cannot be used on this route.
	ownerB := registerCompany(t, env, "Other Freight", "route-legs-b@example.com")
	companyB := ownerB.Companies[0].CompanyID
	verifyCompany(t, env, companyB)
	enablePartnerCarriers(t, env, companyB)
	foreignPartner := createPartner(t, env, ownerB.AccessToken, companyB, map[string]any{"name": "Foreign Carriers", "partner_type": "interstate_carrier"})
	foreignLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
		{"operator_type": "partner", "partner_id": foreignPartner, "to_geo_zone_id": lagos, "agreed_cost_minor": 100_000, "estimated_duration_hours": 4, "handover_buffer_hours": 1},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": foreignLegs})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())

	// A self-operated final leg needs a manual pickup address.
	selfFinal := []map[string]any{
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 300_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2},
		{"operator_type": "self", "to_geo_zone_id": lagos, "agreed_cost_minor": 50_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": selfFinal})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "pickup_address_required")
	selfFinal[1]["pickup_address"] = "12 Market Road, Ikeja"
	selfFinal[1]["pickup_hours"] = "Mon-Sat 9-6"
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": selfFinal})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// A chain that does not start at the route origin is rejected.
	brokenChain := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": "00000000-0000-0000-0000-000000000000", "agreed_cost_minor": 0, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 0, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": brokenChain})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())

	// A single leg is not a multi-leg route.
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": positiveLegs[:1]})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())

	// An empty list clears the legs and turns the route back into a single-leg route.
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": []map[string]any{}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &parsed))
	require.False(t, parsed.IsMultiLeg)
	require.Empty(t, parsed.Legs)

	// Feature gate also covers route legs.
	_, err := env.pool.Exec(t.Context(), `UPDATE companies SET partner_carriers_enabled = false WHERE id = $1`, companyID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestPartnerCarrierShipmentLegsHandoverAndSnapshot(t *testing.T) {
	env := newTestEnv(t)

	owner := registerCompany(t, env, "Aba Last Mile", "shipment-legs@example.com")
	companyID := owner.Companies[0].CompanyID
	verifyCompany(t, env, companyID)
	enablePartnerCarriers(t, env, companyID)

	// Booking page for the provider.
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
		{"operator_type": "partner", "partner_id": gigID, "to_geo_zone_id": lagos, "agreed_cost_minor": 400_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2, "tracking_mode": "reference_only"},
		{"operator_type": "partner", "partner_id": galopinID, "to_geo_zone_id": lagos, "agreed_cost_minor": 150_000, "estimated_duration_hours": 3, "handover_buffer_hours": 1},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": routeLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var savedLegs routeLegsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &savedLegs))
	require.Len(t, savedLegs.Legs, 3)

	// Customer books the multi-leg route on the booking page.
	customer := registerCustomer(t, env, "legs-customer@example.com")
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
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var booking struct {
		Booking struct {
			Reference      string `json:"reference"`
			TrackingCode   string `json:"tracking_code"`
			DeliveryPrice  int64  `json:"delivery_price_minor"`
			PriceBreakdown struct {
				Total int64 `json:"total"`
			} `json:"price_breakdown"`
		} `json:"booking"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &booking))
	deliveryID := booking.Booking.Reference
	require.NotEmpty(t, deliveryID)
	require.NotEmpty(t, booking.Booking.TrackingCode)

	// The shipment keeps one price and a frozen copy of the three legs.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var legsPayload struct {
		IsMultiLeg bool   `json:"is_multi_leg"`
		CurrentLeg string `json:"current_leg_id"`
		Legs       []struct {
			ID           string  `json:"id"`
			Sequence     int     `json:"sequence"`
			OperatorType string  `json:"operator_type"`
			OperatorName string  `json:"operator_name"`
			AgreedCost   int64   `json:"agreed_cost_minor"`
			Status       string  `json:"status"`
			IsCurrent    bool    `json:"is_current"`
			StartedAt    *string `json:"started_at"`
			ExpectedBy   *string `json:"expected_by"`
			Stale        bool    `json:"no_recent_update"`
		} `json:"legs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.True(t, legsPayload.IsMultiLeg)
	require.Len(t, legsPayload.Legs, 3)
	leg1, leg2, leg3 := legsPayload.Legs[0], legsPayload.Legs[1], legsPayload.Legs[2]
	require.True(t, leg1.IsCurrent)
	require.Equal(t, leg1.ID, legsPayload.CurrentLeg)
	require.Equal(t, "GIG Logistics", leg2.OperatorName)
	require.Equal(t, "Galopin", leg3.OperatorName)
	require.Equal(t, int64(400_000), leg2.AgreedCost)
	require.Equal(t, "pending", leg1.Status)

	// Editing or deactivating a partner and editing the route legs must not
	// change an existing shipment.
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/partners/"+gigID, owner.AccessToken, companyID, map[string]any{
		"name": "GIG Renamed", "partner_type": "interstate_carrier", "handover_address": "New Address, Lagos",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	setPartnerStatus(t, env, owner.AccessToken, companyID, gigID, "inactive")
	changedRouteLegs := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": aba, "agreed_cost_minor": 1, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
		{"operator_type": "partner", "partner_id": galopinID, "to_geo_zone_id": lagos, "agreed_cost_minor": 2, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
	}
	rec = do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+routeID+"/legs", owner.AccessToken, companyID, map[string]any{"legs": changedRouteLegs})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.Len(t, legsPayload.Legs, 3)
	require.Equal(t, "GIG Logistics", legsPayload.Legs[1].OperatorName)
	require.Equal(t, "Galopin", legsPayload.Legs[2].OperatorName)
	require.Equal(t, int64(400_000), legsPayload.Legs[1].AgreedCost)
	require.Equal(t, int64(150_000), legsPayload.Legs[2].AgreedCost)

	// Operator can change before a leg starts; the customer price stays put.
	lagosRiders := createPartner(t, env, owner.AccessToken, companyID, map[string]any{"name": "Lagos Riders", "partner_type": "destination_courier"})
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/operator", owner.AccessToken, companyID, map[string]any{
		"operator_type": "partner", "partner_id": lagosRiders, "agreed_cost_minor": 180_000,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "Lagos Riders")
	// Inactive partners cannot be assigned.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/operator", owner.AccessToken, companyID, map[string]any{
		"operator_type": "partner", "partner_id": gigID, "agreed_cost_minor": 100_000,
	})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())

	// Only the current leg accepts updates.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "in_transit"})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "leg_not_current")

	// Start leg 1; expected time is duration plus buffer from the start.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "picked_up", "note": "Collected from sender"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Handover needs a waybill number or a proof photo.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/handover", owner.AccessToken, companyID, map[string]any{"location": "Aba park"})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "handover_proof_required")

	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/handover", owner.AccessToken, companyID, map[string]any{
		"location": "Aba park", "waybill_reference": "GIG-88213", "partner_tracking_url": "gigtrack.example/GIG-88213",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var handoverResp struct {
		Handover struct {
			ToLegID            string `json:"to_leg_id"`
			WaybillReference   string `json:"waybill_reference"`
			PartnerTrackingURL string `json:"partner_tracking_url"`
		} `json:"handover"`
		CurrentLegID string `json:"current_leg_id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &handoverResp))
	require.Equal(t, leg2.ID, handoverResp.Handover.ToLegID)
	require.Equal(t, leg2.ID, handoverResp.CurrentLegID)
	require.Equal(t, "GIG-88213", handoverResp.Handover.WaybillReference)
	require.Equal(t, "https://gigtrack.example/GIG-88213", handoverResp.Handover.PartnerTrackingURL)

	// The first leg is closed and cannot accept updates or another handover.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.False(t, legsPayload.Legs[0].IsCurrent)
	require.True(t, legsPayload.Legs[1].IsCurrent)
	require.Equal(t, int64(180_000), func() int64 {
		var cost int64
		require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT agreed_cost_minor FROM delivery_legs WHERE id = $1`, leg3.ID).Scan(&cost))
		return cost
	}())
	require.NotNil(t, legsPayload.Legs[0].StartedAt)
	require.NotNil(t, legsPayload.Legs[0].ExpectedBy)
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "in_transit"})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())

	// Leg 2 is reported by the provider (partner is now inactive, shipment
	// continues) and handed over to leg 3 with the destination carrier.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "in_transit", "note": "Left Aba park"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/handover", owner.AccessToken, companyID, map[string]any{
		"location": "Lagos terminal", "waybill_reference": "GAL-55120",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "arrived_at_hub"})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())

	// Final leg cannot be "handed over" and cannot skip the delivery code.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/handover", owner.AccessToken, companyID, map[string]any{"waybill_reference": "X"})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "delivered"})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "delivery_verification_required")

	// The final leg accepts provider updates; an overdue leg is shown as stale.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/status", owner.AccessToken, companyID, map[string]any{"status": "out_for_delivery"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	_, err := env.pool.Exec(t.Context(), `UPDATE delivery_legs SET expected_by = now() - interval '2 hours' WHERE id = $1`, leg3.ID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.True(t, legsPayload.Legs[2].Stale)
	require.Contains(t, rec.Body.String(), `"no_recent_update":true`)

	// Old tracking still works and keeps its old keys for a multi-leg shipment.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/tracking/"+booking.Booking.TrackingCode, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var track map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &track))
	require.Equal(t, booking.Booking.TrackingCode, track["tracking_code"])
	require.NotNil(t, track["timeline"])
	require.NotNil(t, track["status"])

	// A normal dashboard delivery gets one self leg snapshot.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries", owner.AccessToken, companyID, map[string]any{
		"sender_name": "Ada Sender", "sender_phone": "+2348011111111",
		"receiver_name": "Bola Receiver", "receiver_phone": "+2348022222222",
		"pickup_address": "1 Aba Road, Aba", "dropoff_address": "2 Marina Road, Lagos",
		"item_description": "Documents", "declared_value_minor": 5000, "delivery_price_minor": 250000,
		"payer": "sender", "is_paid": false,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Delivery struct {
			ID string `json:"id"`
		} `json:"delivery"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+created.Delivery.ID+"/legs", owner.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &legsPayload))
	require.False(t, legsPayload.IsMultiLeg)
	require.Len(t, legsPayload.Legs, 1)
	require.Equal(t, "self", legsPayload.Legs[0].OperatorType)
	require.True(t, legsPayload.Legs[0].IsCurrent)

	// Provider B cannot read this shipment's legs.
	ownerB := registerCompany(t, env, "Other Freight", "shipment-legs-b@example.com")
	companyB := ownerB.Companies[0].CompanyID
	verifyCompany(t, env, companyB)
	enablePartnerCarriers(t, env, companyB)
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", ownerB.AccessToken, companyB, nil)
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
}

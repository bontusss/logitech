package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type phase3RouteSetup struct {
	owner      authResponse
	companyID  string
	aba        string
	lagos      string
	originZone string
	destZone   string
	routeID    string
	gigID      string
	galopinID  string
}

func setupPhase3Route(t *testing.T, env *testEnv, name, email, slug string) phase3RouteSetup {
	t.Helper()
	owner := registerCompany(t, env, name, email)
	companyID := owner.Companies[0].CompanyID
	verifyCompany(t, env, companyID)
	enablePartnerCarriers(t, env, companyID)
	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/booking-page", owner.AccessToken, companyID, map[string]any{
		"slug": slug, "is_published": true,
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
	return phase3RouteSetup{owner, companyID, aba, lagos, originZone, destZone, routeID, gigID, galopinID}
}

func phase3RouteLegs(s phase3RouteSetup, extra map[string]any) []map[string]any {
	leg1 := map[string]any{
		"operator_type": "self", "to_geo_zone_id": s.aba,
		"agreed_cost_minor": 100_000, "estimated_duration_hours": 1, "handover_buffer_hours": 0,
	}
	leg2 := map[string]any{
		"operator_type": "partner", "partner_id": s.gigID, "to_geo_zone_id": s.lagos,
		"agreed_cost_minor": 300_000, "estimated_duration_hours": 2, "handover_buffer_hours": 0,
		"tracking_mode":  "provider_reported",
		"pickup_address": "12 Marina Collect Point, Lagos", "pickup_hours": "Mon-Sun 9-7",
	}
	if extra != nil {
		for k, v := range extra {
			leg2[k] = v
		}
	}
	return []map[string]any{leg1, leg2}
}

type phase3Leg struct {
	ID       string `json:"id"`
	Sequence int    `json:"sequence"`
}

func phase3DeliveryLegs(t *testing.T, env *testEnv, token, companyID, deliveryID string) []phase3Leg {
	t.Helper()
	rec := do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs", token, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var payload struct {
		Legs []phase3Leg `json:"legs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	return payload.Legs
}

func phase3Book(t *testing.T, env *testEnv, s phase3RouteSetup, slug string, customer authResponse, finalMode string) (string, string) {
	t.Helper()
	body := map[string]any{
		"selected_zone_route_id": s.routeID, "origin_zone_id": s.originZone, "destination_zone_id": s.destZone,
		"sender_name": "Ada Sender", "sender_phone": "+2348011111111",
		"receiver_name": "Bola Receiver", "receiver_phone": "+2348022222222",
		"pickup_address": "1 Aba Road, Aba", "dropoff_address": "2 Marina Road, Lagos",
		"package_category": "cloth", "declared_value_minor": 100_000, "weight_kg": 2,
		"delivery_speed": "standard", "service_mode": "pickup",
	}
	if finalMode != "" {
		body["final_delivery_mode"] = finalMode
	}
	rec := do(t, env.router, http.MethodPost, "/api/v1/public/book/"+slug+"/bookings", customer.AccessToken, "", body)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var booking struct {
		Booking struct {
			Reference    string `json:"reference"`
			TrackingCode string `json:"tracking_code"`
		} `json:"booking"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &booking))
	return booking.Booking.Reference, booking.Booking.TrackingCode
}

func TestPartnerCarrierPhase3SettlementAndExceptions(t *testing.T) {
	env := newTestEnv(t)
	s := setupPhase3Route(t, env, "Phase3 Ledger Freight", "phase3-ledger@example.com", "phase3-ledger")
	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+s.routeID+"/legs", s.owner.AccessToken, s.companyID, map[string]any{"legs": phase3RouteLegs(s, nil)})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	customer := registerCustomer(t, env, "phase3-ledger-customer@example.com")
	deliveryID, _ := phase3Book(t, env, s, "phase3-ledger", customer, "pickup_point")
	legs := phase3DeliveryLegs(t, env, s.owner.AccessToken, s.companyID, deliveryID)
	require.Len(t, legs, 2)
	leg2 := legs[1]

	// Provider adds the partner leg to the ledger before completion.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/settlements/legs", s.owner.AccessToken, s.companyID, map[string]any{"leg_id": leg2.ID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Settlement struct {
			ID string `json:"id"`
		} `json:"settlement"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	settlementID := created.Settlement.ID

	// Changing the leg operator before start updates the owed record.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/operator",
		s.owner.AccessToken, s.companyID, map[string]any{
			"operator_type": "partner", "partner_id": s.galopinID, "agreed_cost_minor": 120_000,
		})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/settlements/legs", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var ledger struct {
		Settlements []struct {
			ID           string `json:"id"`
			PartnerID    string `json:"partner_id"`
			PartnerName  string `json:"partner_name"`
			AmountMinor  int64  `json:"amount_minor"`
			Status       string `json:"status"`
			IsAdjustment bool   `json:"is_adjustment"`
		} `json:"settlements"`
		TotalsByPartner []struct {
			PartnerID string `json:"partner_id"`
			OwedMinor int64  `json:"owed_minor"`
			PaidMinor int64  `json:"paid_minor"`
			Disputed  int64  `json:"disputed_minor"`
		} `json:"totals_by_partner"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ledger))
	require.Len(t, ledger.Settlements, 1)
	require.Equal(t, settlementID, ledger.Settlements[0].ID)
	require.Equal(t, s.galopinID, ledger.Settlements[0].PartnerID)
	require.Equal(t, "Galopin", ledger.Settlements[0].PartnerName)
	require.Equal(t, int64(120_000), ledger.Settlements[0].AmountMinor)
	require.Equal(t, "owed", ledger.Settlements[0].Status)
	require.False(t, ledger.Settlements[0].IsAdjustment)
	require.Len(t, ledger.TotalsByPartner, 1)
	require.Equal(t, int64(120_000), ledger.TotalsByPartner[0].OwedMinor)

	// Paid record is protected.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/settlements/legs/"+settlementID, s.owner.AccessToken, s.companyID, map[string]any{
		"status": "paid", "note": "Paid by transfer", "paid_at": "2026-12-01T10:00:00Z",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var paid struct {
		Settlement struct {
			Status string `json:"status"`
			PaidAt string `json:"paid_at"`
		} `json:"settlement"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &paid))
	require.Equal(t, "paid", paid.Settlement.Status)
	paidAt, parseErr := time.Parse(time.RFC3339, paid.Settlement.PaidAt)
	require.NoError(t, parseErr)
	require.Equal(t, 10, paidAt.UTC().Hour())
	require.Equal(t, 2026, paidAt.UTC().Year())
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/settlements/legs/"+settlementID, s.owner.AccessToken, s.companyID, map[string]any{"status": "disputed"})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "paid_settlement_locked")
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/settlements/legs", s.owner.AccessToken, s.companyID, map[string]any{"leg_id": leg2.ID})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "settlement_locked")

	// Filters and totals work.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/settlements/legs?status=paid&partner_id="+s.galopinID+"&from=2026-01-01&to=2026-12-31", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ledger))
	require.Len(t, ledger.Settlements, 1)
	require.Equal(t, "paid", ledger.Settlements[0].Status)
	require.Len(t, ledger.TotalsByPartner, 1)
	require.Equal(t, int64(120_000), ledger.TotalsByPartner[0].PaidMinor)

	// Second booking: loss on a partner leg defaults to disputed, provider can mark owed.
	delivery2, tracking2 := phase3Book(t, env, s, "phase3-ledger", customer, "pickup_point")
	legs2 := phase3DeliveryLegs(t, env, s.owner.AccessToken, s.companyID, delivery2)
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+delivery2+"/legs/"+legs2[0].ID+"/status", s.owner.AccessToken, s.companyID, map[string]any{"status": "picked_up"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+delivery2+"/legs/"+legs2[0].ID+"/handover", s.owner.AccessToken, s.companyID, map[string]any{"waybill_reference": "GIG-77"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+delivery2+"/exceptions", s.owner.AccessToken, s.companyID, map[string]any{
		"leg_id": legs2[1].ID, "exception_type": "loss", "note": "Parcel missing at terminal",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var exceptionResp struct {
		Exception struct {
			ID            string `json:"id"`
			CustodianName string `json:"custodian_name"`
			ExceptionType string `json:"exception_type"`
			Status        string `json:"status"`
			FeeMinor      int64  `json:"fee_minor"`
		} `json:"exception"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &exceptionResp))
	require.Equal(t, "GIG Logistics", exceptionResp.Exception.CustodianName)
	require.Equal(t, "loss", exceptionResp.Exception.ExceptionType)
	require.Equal(t, "open", exceptionResp.Exception.Status)

	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/settlements/legs?status=disputed&partner_id="+s.gigID, s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ledger))
	require.Len(t, ledger.Settlements, 1)
	require.Equal(t, int64(300_000), ledger.Settlements[0].AmountMinor)
	require.Equal(t, "disputed", ledger.Settlements[0].Status)
	disputedID := ledger.Settlements[0].ID

	// Provider decides to pay the partner after a loss.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/settlements/legs/"+disputedID, s.owner.AccessToken, s.companyID, map[string]any{"status": "owed", "note": "Provider will pay"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Failed delivery copies the delivery's failed delivery fee from the route.
	_, err := env.pool.Exec(t.Context(), `UPDATE deliveries SET failed_delivery_fee_minor = 50000 WHERE id = $1`, delivery2)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+delivery2+"/exceptions", s.owner.AccessToken, s.companyID, map[string]any{
		"leg_id": legs2[1].ID, "exception_type": "failed_delivery", "note": "Receiver absent",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &exceptionResp))
	require.Equal(t, int64(50_000), exceptionResp.Exception.FeeMinor)
	failedID := exceptionResp.Exception.ID

	// List and resolve.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/deliveries/"+delivery2+"/exceptions", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var list struct {
		Exceptions []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"exceptions"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list.Exceptions, 2)
	rec = do(t, env.router, http.MethodPatch, "/api/v1/companies/me/deliveries/"+delivery2+"/exceptions/"+failedID, s.owner.AccessToken, s.companyID, map[string]any{"status": "resolved", "note": "Handled"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &exceptionResp))
	require.Equal(t, "resolved", exceptionResp.Exception.Status)

	// Public timeline shows the exception event and status.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/tracking/"+tracking2, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"current_status":"exception"`)
	require.Contains(t, rec.Body.String(), "Parcel missing at terminal")

	// Analytics per partner.
	rec = do(t, env.router, http.MethodGet, "/api/v1/companies/me/partner-carriers/analytics", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var analytics struct {
		Partners []struct {
			PartnerID        string `json:"partner_id"`
			LegsTotal        int64  `json:"legs_total"`
			PartnerCostMinor int64  `json:"partner_cost_minor"`
			ExceptionsTotal  int64  `json:"exceptions_total"`
			ExceptionsOpen   int64  `json:"exceptions_open"`
			AttributedMargin int64  `json:"attributed_margin_minor"`
		} `json:"partners"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &analytics))
	var sawGalopin, sawGig bool
	for _, p := range analytics.Partners {
		switch p.PartnerID {
		case s.galopinID:
			sawGalopin = true
			require.Equal(t, int64(1), p.LegsTotal)
			require.Equal(t, int64(120_000), p.PartnerCostMinor)
			require.Equal(t, int64(780_000), p.AttributedMargin)
		case s.gigID:
			sawGig = true
			require.Equal(t, int64(1), p.LegsTotal)
			require.Equal(t, int64(300_000), p.PartnerCostMinor)
			require.Equal(t, int64(2), p.ExceptionsTotal)
			require.Equal(t, int64(1), p.ExceptionsOpen)
		}
	}
	require.True(t, sawGalopin)
	require.True(t, sawGig)
}

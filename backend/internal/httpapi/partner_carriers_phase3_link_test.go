package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/httpapi"
)

func TestPartnerCarrierPhase3PartnerLink(t *testing.T) {
	env := newTestEnv(t)
	s := setupPhase3Route(t, env, "Phase3 Link Freight", "phase3-link@example.com", "phase3-link")
	legsSetup := []map[string]any{
		{"operator_type": "self", "to_geo_zone_id": s.aba, "agreed_cost_minor": 100_000, "estimated_duration_hours": 1, "handover_buffer_hours": 0},
		{"operator_type": "partner", "partner_id": s.gigID, "to_geo_zone_id": s.lagos, "agreed_cost_minor": 300_000, "estimated_duration_hours": 10, "handover_buffer_hours": 2, "tracking_mode": "reference_only"},
		{"operator_type": "partner", "partner_id": s.galopinID, "to_geo_zone_id": s.lagos, "agreed_cost_minor": 150_000, "estimated_duration_hours": 2, "handover_buffer_hours": 1, "tracking_mode": "provider_reported"},
	}
	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+s.routeID+"/legs", s.owner.AccessToken, s.companyID, map[string]any{"legs": legsSetup})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	customer := registerCustomer(t, env, "phase3-link-customer@example.com")
	deliveryID, _ := phase3Book(t, env, s, "phase3-link", customer, "doorstep")
	legs := phase3DeliveryLegs(t, env, s.owner.AccessToken, s.companyID, deliveryID)
	require.Len(t, legs, 3)
	leg1, leg2, leg3 := legs[0], legs[1], legs[2]

	// Create the partner link for leg 2.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg2.ID+"/link", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var linkResp struct {
		Link struct {
			Token string `json:"token"`
			URL   string `json:"url"`
			LegID string `json:"leg_id"`
		} `json:"link"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &linkResp))
	require.NotEmpty(t, linkResp.Link.Token)
	require.Contains(t, linkResp.Link.URL, "/partner-leg/"+linkResp.Link.Token)
	token := linkResp.Link.Token

	// Public view shows only the leg cities and reference. No customer details
	// or money values.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/partner-leg/"+token, "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := rec.Body.String()
	require.Contains(t, body, "Aba South, Abia")
	require.Contains(t, body, "Lagos Mainland, Lagos")
	require.NotContains(t, body, "Ada Sender")
	require.NotContains(t, body, "+2348011111111")
	require.NotContains(t, body, "1 Aba Road, Aba")
	require.NotContains(t, body, "2 Marina Road, Lagos")
	require.NotContains(t, body, "pickup_address")
	require.NotContains(t, body, "dropoff_address")
	require.NotContains(t, body, "agreed_cost")
	require.NotContains(t, body, "price")

	// A leg that is not current yet cannot be started from the link.
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+token+"/received", "", "", map[string]any{})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())

	// Hand over leg 1 so leg 2 becomes the current leg.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/status", s.owner.AccessToken, s.companyID, map[string]any{"status": "picked_up"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg1.ID+"/handover", s.owner.AccessToken, s.companyID, map[string]any{"waybill_reference": "ABA-1"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Partner receives the parcel through the link. The provider is notified.
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+token+"/received", "", "", map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, 1, customerNotificationCount(t, env, s.owner.User.ID, "Partner update on leg 2"))
	var partnerView struct {
		ReceivedAt *string `json:"received_at"`
		Leg        struct {
			Status     string `json:"status"`
			CanDeliver bool   `json:"can_deliver"`
		} `json:"leg"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &partnerView))
	require.NotNil(t, partnerView.ReceivedAt)
	require.Equal(t, "in_transit", partnerView.Leg.Status)
	require.True(t, partnerView.Leg.CanDeliver)

	// Timeline marks the update as partner-reported.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/tracking/"+mustTrackingCode(t, env, deliveryID), "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"source":"partner"`)
	require.Contains(t, rec.Body.String(), "Received by partner via link")

	// Delivering the non-final leg needs a waybill and hands over to the next leg.
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+token+"/delivered", "", "", map[string]any{})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "waybill_required")
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+token+"/delivered", "", "", map[string]any{"waybill_reference": "GIG-555"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "Galopin")

	// Leg 2 is closed, leg 3 is current, handover is saved and the ledger row
	// for GIG is created.
	legs = phase3DeliveryLegs(t, env, s.owner.AccessToken, s.companyID, deliveryID)
	require.Len(t, legs, 3)
	var leg2Completed *time.Time
	var leg3Current bool
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT completed_at FROM delivery_legs WHERE id = $1`, leg2.ID).Scan(&leg2Completed))
	require.NotNil(t, leg2Completed)
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT is_current FROM delivery_legs WHERE id = $1`, leg3.ID).Scan(&leg3Current))
	require.True(t, leg3Current)
	var waybill, toName string
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT waybill_reference, to_operator_name FROM leg_handovers WHERE from_leg_id = $1 AND to_leg_id = $2`, leg2.ID, leg3.ID).Scan(&waybill, &toName))
	require.Equal(t, "GIG-555", waybill)
	require.Equal(t, "Galopin", toName)
	var owed int64
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT amount_minor FROM leg_settlements WHERE leg_id = $1 AND status = 'owed'`, leg2.ID).Scan(&owed))
	require.Equal(t, int64(300_000), owed)

	// The link is single-use after the delivery submit.
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/partner-leg/"+token, "", "", nil)
	require.Equal(t, http.StatusGone, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "link_used")
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+token+"/delivered", "", "", map[string]any{"waybill_reference": "GIG-556"})
	require.Equal(t, http.StatusGone, rec.Code, rec.Body.String())

	// Final leg link: rotate, revoke and expiry checks.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/link", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &linkResp))
	firstToken := linkResp.Link.Token
	rec = do(t, env.router, http.MethodDelete, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/link", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/partner-leg/"+firstToken, "", "", nil)
	require.Equal(t, http.StatusGone, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "link_revoked")

	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/link", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &linkResp))
	finalToken := linkResp.Link.Token
	// Expired links are rejected.
	_, err := env.pool.Exec(t.Context(), `UPDATE partner_leg_links SET expires_at = now() - interval '1 hour' WHERE leg_id = $1`, leg3.ID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/partner-leg/"+finalToken, "", "", nil)
	require.Equal(t, http.StatusGone, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "link_expired")
	// Rotate again to get a fresh token.
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/link", s.owner.AccessToken, s.companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &linkResp))
	finalToken = linkResp.Link.Token

	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+finalToken+"/received", "", "", map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Final leg delivery still needs the receiver's code.
	_, err = env.pool.Exec(t.Context(), `
		UPDATE deliveries
		SET is_paid = true, payment_method = 'paystack', paid_at = now(), payment_verified_at = now(),
		    payment_status = 'paid', request_status = 'confirmed'
		WHERE id = $1`, deliveryID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+leg3.ID+"/status", s.owner.AccessToken, s.companyID, map[string]any{"status": "ready_for_collection"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var readyBody string
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT body FROM notifications WHERE user_id = $1 AND title = 'Ready for collection' ORDER BY created_at DESC LIMIT 1`, customer.User.ID).Scan(&readyBody))
	codeMatch := regexp.MustCompile(`Collection code: (\d{6})`).FindStringSubmatch(readyBody)
	require.Len(t, codeMatch, 2, readyBody)
	collectionCode := codeMatch[1]

	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+finalToken+"/delivered", "", "", map[string]any{"waybill_reference": "GAL-9"})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "delivery_code_required")
	rec = do(t, env.router, http.MethodPost, "/api/v1/public/partner-leg/"+finalToken+"/delivered", "", "", map[string]any{
		"waybill_reference": "GAL-9", "delivery_code": collectionCode, "recipient_name": "Bola Receiver",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"status":"delivered"`)

	// Delivery is closed, final partner ledger row exists, link is used.
	var deliveryStatus string
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT status FROM deliveries WHERE id = $1`, deliveryID).Scan(&deliveryStatus))
	require.Equal(t, "delivered", deliveryStatus)
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT amount_minor FROM leg_settlements WHERE leg_id = $1 AND status = 'owed'`, leg3.ID).Scan(&owed))
	require.Equal(t, int64(150_000), owed)
	rec = do(t, env.router, http.MethodGet, "/api/v1/public/partner-leg/"+finalToken, "", "", nil)
	require.Equal(t, http.StatusGone, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "link_used")
}

func mustTrackingCode(t *testing.T, env *testEnv, deliveryID string) string {
	t.Helper()
	var code string
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT tracking_code FROM deliveries WHERE id = $1`, deliveryID).Scan(&code))
	return code
}

func waitFor(t *testing.T, timeout time.Duration, check func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if check() {
			return true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return false
}

func TestPartnerCarrierPhase3StaleEscalation(t *testing.T) {
	env := newTestEnv(t)
	s := setupPhase3Route(t, env, "Phase3 Stale Freight", "phase3-stale@example.com", "phase3-stale")
	rec := do(t, env.router, http.MethodPut, "/api/v1/companies/me/zone-routes/"+s.routeID+"/legs", s.owner.AccessToken, s.companyID, map[string]any{"legs": phase3RouteLegs(s, nil)})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	customer := registerCustomer(t, env, "phase3-stale-customer@example.com")
	deliveryID, _ := phase3Book(t, env, s, "phase3-stale", customer, "pickup_point")
	legs := phase3DeliveryLegs(t, env, s.owner.AccessToken, s.companyID, deliveryID)
	require.Len(t, legs, 2)
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+legs[0].ID+"/status", s.owner.AccessToken, s.companyID, map[string]any{"status": "picked_up"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/companies/me/deliveries/"+deliveryID+"/legs/"+legs[0].ID+"/handover", s.owner.AccessToken, s.companyID, map[string]any{"waybill_reference": "STALE-1"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// Leg 2 is current and already past its expected time.
	_, err := env.pool.Exec(t.Context(), `
		UPDATE delivery_legs
		SET started_at = now() - interval '3 hours', expected_by = now() - interval '2 hours', status = 'in_transit'
		WHERE id = $1`, legs[1].ID)
	require.NoError(t, err)

	// A platform admin receives escalation alerts.
	admin := registerCustomer(t, env, "phase3-admin@example.com")
	_, err = env.pool.Exec(t.Context(), `UPDATE users SET account_type = 'platform', platform_role = 'admin' WHERE id = $1`, admin.User.ID)
	require.NoError(t, err)

	// First job run: flag the leg and alert the provider, but do not escalate yet.
	ctx1, cancel1 := context.WithCancel(context.Background())
	httpapi.StartBookingJobs(ctx1, env.cfg, env.svc, env.log)
	flagged := waitFor(t, 3*time.Second, func() bool {
		var flaggedAt *time.Time
		_ = env.pool.QueryRow(context.Background(), `SELECT reporting_stale_flagged_at FROM delivery_legs WHERE id = $1`, legs[1].ID).Scan(&flaggedAt)
		return flaggedAt != nil
	})
	cancel1()
	require.True(t, flagged)
	require.Eventually(t, func() bool {
		return customerNotificationCount(t, env, s.owner.User.ID, "No recent update on a partner leg") == 1
	}, 2*time.Second, 25*time.Millisecond)
	require.Equal(t, 0, customerNotificationCount(t, env, admin.User.ID, "Partner leg overdue"))
	var escalatedAt *time.Time
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT reporting_escalated_at FROM delivery_legs WHERE id = $1`, legs[1].ID).Scan(&escalatedAt))
	require.Nil(t, escalatedAt)

	// Backdate the flag past the 4-hour grace period and run again.
	_, err = env.pool.Exec(t.Context(), `UPDATE delivery_legs SET reporting_stale_flagged_at = now() - interval '5 hours' WHERE id = $1`, legs[1].ID)
	require.NoError(t, err)
	ctx2, cancel2 := context.WithCancel(context.Background())
	httpapi.StartBookingJobs(ctx2, env.cfg, env.svc, env.log)
	escalated := waitFor(t, 3*time.Second, func() bool {
		var at *time.Time
		_ = env.pool.QueryRow(context.Background(), `SELECT reporting_escalated_at FROM delivery_legs WHERE id = $1`, legs[1].ID).Scan(&at)
		return at != nil
	})
	cancel2()
	require.True(t, escalated)
	require.Eventually(t, func() bool {
		return customerNotificationCount(t, env, admin.User.ID, "Partner leg overdue") == 1
	}, 2*time.Second, 25*time.Millisecond)

	// Admin stale list shows the escalated leg.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/partner-carriers/stale", admin.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var staleList struct {
		Legs []struct {
			ID          string `json:"id"`
			DeliveryID  string `json:"delivery_id"`
			CompanyName string `json:"company_name"`
			Sequence    int    `json:"sequence"`
		} `json:"legs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &staleList))
	require.Len(t, staleList.Legs, 1)
	require.Equal(t, legs[1].ID, staleList.Legs[0].ID)
	require.Equal(t, deliveryID, staleList.Legs[0].DeliveryID)
	require.Equal(t, "Phase3 Stale Freight", staleList.Legs[0].CompanyName)
	require.Equal(t, 2, staleList.Legs[0].Sequence)

	// Another run must not escalate or alert twice.
	ctx3, cancel3 := context.WithCancel(context.Background())
	httpapi.StartBookingJobs(ctx3, env.cfg, env.svc, env.log)
	time.Sleep(400 * time.Millisecond)
	cancel3()
	require.Equal(t, 1, customerNotificationCount(t, env, admin.User.ID, "Partner leg overdue"))
	require.Equal(t, 1, customerNotificationCount(t, env, s.owner.User.ID, "No recent update on a partner leg"))

	// Provider alert count stays at one and data is already flagged.
	var flaggedAt *time.Time
	require.NoError(t, env.pool.QueryRow(t.Context(), `SELECT reporting_stale_flagged_at FROM delivery_legs WHERE id = $1`, legs[1].ID).Scan(&flaggedAt))
	require.NotNil(t, flaggedAt)
}

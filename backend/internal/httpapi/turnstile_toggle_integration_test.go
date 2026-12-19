package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminTurnstileToggle(t *testing.T) {
	env := newTestEnv(t)
	t.Cleanup(func() {
		_, _ = env.pool.Exec(t.Context(), `UPDATE platform_settings SET turnstile_enabled = true WHERE id = true`)
	})

	admin := registerCustomer(t, env, "turnstile-admin@example.com")
	_, err := env.pool.Exec(t.Context(), `UPDATE users SET account_type = 'platform', platform_role = 'admin' WHERE id = $1`, admin.User.ID)
	require.NoError(t, err)

	// Defaults: Turnstile on for auth pages.
	rec := do(t, env.router, http.MethodGet, "/api/v1/admin/settings", admin.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var settingsResp struct {
		Settings struct {
			PlatformCommissionBPS  int  `json:"platform_commission_bps"`
			FoundingCommissionBPS  int  `json:"founding_partner_commission_bps"`
			FoundingPartnerMonths  int  `json:"founding_partner_months"`
			PartnerCarriersEnabled bool `json:"partner_carriers_enabled"`
			PartnerStaleGraceHours int  `json:"partner_stale_grace_hours"`
			TurnstileEnabled       bool `json:"turnstile_enabled"`
		} `json:"settings"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &settingsResp))
	require.True(t, settingsResp.Settings.TurnstileEnabled)

	rec = do(t, env.router, http.MethodGet, "/api/v1/public/config", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var publicConfig struct {
		Turnstile struct {
			Enabled bool `json:"enabled"`
		} `json:"turnstile"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &publicConfig))
	require.True(t, publicConfig.Turnstile.Enabled)

	// Admin turns Turnstile off on auth pages.
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", admin.AccessToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 100,
		"founding_partner_months":         6,
		"partner_carriers_enabled":        false,
		"partner_stale_grace_hours":       4,
		"turnstile_enabled":               false,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &settingsResp))
	require.False(t, settingsResp.Settings.TurnstileEnabled)

	rec = do(t, env.router, http.MethodGet, "/api/v1/public/config", "", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &publicConfig))
	require.False(t, publicConfig.Turnstile.Enabled)

	// Old clients that omit the partner fields still work and keep the toggle.
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", admin.AccessToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 100,
		"founding_partner_months":         6,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &settingsResp))
	require.False(t, settingsResp.Settings.TurnstileEnabled)

	// Turn it back on.
	rec = do(t, env.router, http.MethodPut, "/api/v1/admin/settings", admin.AccessToken, "", map[string]any{
		"platform_commission_bps":         250,
		"founding_partner_commission_bps": 100,
		"founding_partner_months":         6,
		"turnstile_enabled":               true,
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &settingsResp))
	require.True(t, settingsResp.Settings.TurnstileEnabled)
}

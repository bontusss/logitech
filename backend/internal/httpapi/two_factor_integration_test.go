package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/auth"
)

type loginChallengeResponse struct {
	TwoFactorRequired bool   `json:"two_factor_required"`
	ChallengeID       string `json:"challenge_id"`
	Method            string `json:"method"`
	DevCode           string `json:"dev_code"`
}

func startProviderLogin(t *testing.T, env *testEnv, email string) loginChallengeResponse {
	t.Helper()
	rec := do(t, env.router, http.MethodPost, "/api/v1/auth/login", "", "", map[string]any{
		"email":    email,
		"password": "supersecret123",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, cookieValue(t, rec, "bol_refresh"), "password alone must not start a session")

	var challenge loginChallengeResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &challenge))
	require.True(t, challenge.TwoFactorRequired)
	require.NotEmpty(t, challenge.ChallengeID)
	return challenge
}

func verifyLogin(t *testing.T, env *testEnv, challengeID, code string) *httptest.ResponseRecorder {
	t.Helper()
	return do(t, env.router, http.MethodPost, "/api/v1/auth/login/verify", "", "", map[string]any{
		"challenge_id": challengeID,
		"code":         code,
	})
}

func sessionToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var session authResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &session))
	require.NotEmpty(t, session.AccessToken)
	return session.AccessToken
}

func TestProviderOTPAndTOTPEnrollment(t *testing.T) {
	env := newTestEnv(t)
	const email = "twofactor@example.com"
	registerCompany(t, env, "Factor Freight", email)

	// A provider cannot sign in with only a password.
	challenge := startProviderLogin(t, env, email)
	require.Equal(t, "email", challenge.Method)
	require.NotEmpty(t, challenge.DevCode)

	bad := verifyLogin(t, env, challenge.ChallengeID, "000000")
	require.Equal(t, http.StatusUnauthorized, bad.Code, bad.Body.String())

	verified := verifyLogin(t, env, challenge.ChallengeID, challenge.DevCode)
	token := sessionToken(t, verified)
	require.NotEmpty(t, cookieValue(t, verified, "bol_refresh"))

	// Replaying the used code must fail.
	replay := verifyLogin(t, env, challenge.ChallengeID, challenge.DevCode)
	require.Equal(t, http.StatusGone, replay.Code, replay.Body.String())

	// Enrol an authenticator and keep the one-time recovery codes.
	setup := do(t, env.router, http.MethodPost, "/api/v1/auth/2fa/setup", token, "", map[string]any{})
	require.Equal(t, http.StatusOK, setup.Code, setup.Body.String())
	var setupBody struct {
		Secret     string `json:"secret"`
		OtpauthURL string `json:"otpauth_url"`
	}
	require.NoError(t, json.Unmarshal(setup.Body.Bytes(), &setupBody))
	require.NotEmpty(t, setupBody.Secret)
	require.Contains(t, setupBody.OtpauthURL, "otpauth://totp/BOL:"+email)

	code, err := auth.TOTPCode(setupBody.Secret, time.Now())
	require.NoError(t, err)

	enable := do(t, env.router, http.MethodPost, "/api/v1/auth/2fa/enable", token, "", map[string]any{
		"code": code,
	})
	require.Equal(t, http.StatusOK, enable.Code, enable.Body.String())
	var enabled struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}
	require.NoError(t, json.Unmarshal(enable.Body.Bytes(), &enabled))
	require.Len(t, enabled.RecoveryCodes, 8)

	status := do(t, env.router, http.MethodGet, "/api/v1/auth/2fa", token, "", nil)
	require.Equal(t, http.StatusOK, status.Code, status.Body.String())
	var statusBody struct {
		Enabled                bool `json:"enabled"`
		RecoveryCodesRemaining int  `json:"recovery_codes_remaining"`
	}
	require.NoError(t, json.Unmarshal(status.Body.Bytes(), &statusBody))
	require.True(t, statusBody.Enabled)
	require.Equal(t, 8, statusBody.RecoveryCodesRemaining)

	// Sign-in now asks for the authenticator instead of an emailed code.
	challenge = startProviderLogin(t, env, email)
	require.Equal(t, "totp", challenge.Method)
	require.Empty(t, challenge.DevCode)

	code, err = auth.TOTPCode(setupBody.Secret, time.Now())
	require.NoError(t, err)
	token = sessionToken(t, verifyLogin(t, env, challenge.ChallengeID, code))

	// One recovery code signs in once and is then spent.
	challenge = startProviderLogin(t, env, email)
	token = sessionToken(t, verifyLogin(t, env, challenge.ChallengeID, enabled.RecoveryCodes[0]))

	status = do(t, env.router, http.MethodGet, "/api/v1/auth/2fa", token, "", nil)
	require.NoError(t, json.Unmarshal(status.Body.Bytes(), &statusBody))
	require.Equal(t, 7, statusBody.RecoveryCodesRemaining)

	challenge = startProviderLogin(t, env, email)
	reused := verifyLogin(t, env, challenge.ChallengeID, enabled.RecoveryCodes[0])
	require.Equal(t, http.StatusUnauthorized, reused.Code, reused.Body.String())

	// Turning TOTP off returns the account to emailed codes.
	disable := do(t, env.router, http.MethodPost, "/api/v1/auth/2fa/disable", token, "", map[string]any{
		"password": "supersecret123",
	})
	require.Equal(t, http.StatusOK, disable.Code, disable.Body.String())

	challenge = startProviderLogin(t, env, email)
	require.Equal(t, "email", challenge.Method)
	require.NotEmpty(t, challenge.DevCode)
}

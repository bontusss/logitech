package turnstile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestVerifier(t *testing.T, body string, status int) *Verifier {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		require.Equal(t, "secret", r.Form.Get("secret"))
		require.Equal(t, "token-123", r.Form.Get("response"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	verifier := New("secret", []string{"app.example"})
	verifier.endpoint = server.URL
	verifier.client = server.Client()
	return verifier
}

func TestVerifyAcceptableToken(t *testing.T) {
	verifier := newTestVerifier(t, `{"success":true,"hostname":"app.example","action":"login"}`, http.StatusOK)
	require.NoError(t, verifier.Verify(context.Background(), "token-123", "203.0.113.7", ActionLogin))
}

func TestVerifyRejectsWrongActionOrHostname(t *testing.T) {
	verifier := newTestVerifier(t, `{"success":true,"hostname":"app.example","action":"signup"}`, http.StatusOK)
	err := verifier.Verify(context.Background(), "token-123", "", ActionLogin)
	require.ErrorIs(t, err, ErrRejected)

	verifier = newTestVerifier(t, `{"success":true,"hostname":"attacker.example","action":"login"}`, http.StatusOK)
	err = verifier.Verify(context.Background(), "token-123", "", ActionLogin)
	require.ErrorIs(t, err, ErrRejected)
}

func TestVerifyRejectsFailedChallenge(t *testing.T) {
	verifier := newTestVerifier(t, `{"success":false,"error-codes":["invalid-input-response"]}`, http.StatusOK)
	err := verifier.Verify(context.Background(), "token-123", "", ActionLogin)
	require.ErrorIs(t, err, ErrRejected)
}

func TestVerifyHandlesUpstreamFailure(t *testing.T) {
	verifier := newTestVerifier(t, `unavailable`, http.StatusInternalServerError)
	err := verifier.Verify(context.Background(), "token-123", "", ActionLogin)
	require.ErrorIs(t, err, ErrUnavailable)
}

func TestVerifyRequiresTokenAndHostname(t *testing.T) {
	verifier := New("secret", []string{"app.example"})
	require.ErrorIs(t, verifier.Verify(context.Background(), "", "", ActionLogin), ErrTokenMissing)

	verifier = New("secret", nil)
	require.ErrorIs(t, verifier.Verify(context.Background(), "token", "", ActionLogin), ErrMisconfigured)
}

func TestDisabledVerifierAllowsRequests(t *testing.T) {
	verifier := New("", nil)
	require.False(t, verifier.Enabled())
	require.NoError(t, verifier.Verify(context.Background(), "", "", ActionLogin))
}

func TestHostnameAllowlistSupportsWildcards(t *testing.T) {
	verifier := New("secret", []string{"app.example", "*.bol.example"})
	require.True(t, verifier.hostnameAllowed("app.example"))
	require.True(t, verifier.hostnameAllowed("acme.bol.example"))
	require.False(t, verifier.hostnameAllowed("bol.example.evil.com"))
	require.False(t, verifier.hostnameAllowed("other.example"))
}

func TestNormalizeHostname(t *testing.T) {
	require.Equal(t, "app.example", normalizeHostname(" HTTPS://App.Example:443 "))
	require.Equal(t, "app.example", normalizeHostname("app.example."))
	require.Empty(t, normalizeHostname(""))
}

package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/turnstile"
)

func newTurnstileTestAPI(secret string) *API {
	return &API{
		log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		turnstile: turnstile.New(secret, []string{"app.example"}),
	}
}

func TestRequireHumanRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)

	require.False(t, newTurnstileTestAPI("secret").requireHuman(c, turnstile.ActionLogin))
	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestRequireHumanAllowsWhenTurnstileDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)

	require.True(t, newTurnstileTestAPI("").requireHuman(c, turnstile.ActionLogin))
}

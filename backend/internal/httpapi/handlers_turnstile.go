package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/turnstile"
)

// authTurnstileAction reports whether the action is one of the auth pages that
// the admin Turnstile switch controls.
func authTurnstileAction(action string) bool {
	switch action {
	case turnstile.ActionLogin, turnstile.ActionRegisterCustomer,
		turnstile.ActionRegisterCompany, turnstile.ActionForgotPassword:
		return true
	default:
		return false
	}
}

// authTurnstileEnabled reads the admin switch for Turnstile on auth pages.
// It defaults to true when the settings row is missing or cannot be read.
func (a *API) authTurnstileEnabled(ctx context.Context) bool {
	if a.svc == nil || a.svc.DB == nil {
		return true
	}
	var enabled bool
	err := a.svc.DB.QueryRow(ctx, `SELECT turnstile_enabled FROM platform_settings WHERE id = true`).Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return true
	}
	if err != nil {
		a.log.Warn("could not read turnstile setting, keeping verification on", "error", err)
		return true
	}
	return enabled
}

// requireHuman validates the Turnstile token sent in X-Turnstile-Token before
// the existing handler runs. When TURNSTILE_SECRET is unset it is a no-op, so
// local development and tests work without keys. The admin dashboard can also
// turn Turnstile off on auth pages with the platform setting turnstile_enabled.
func (a *API) requireHuman(c *gin.Context, action string) bool {
	if authTurnstileAction(action) && !a.authTurnstileEnabled(c.Request.Context()) {
		return true
	}
	token := strings.TrimSpace(c.GetHeader("X-Turnstile-Token"))
	if err := a.turnstile.Verify(c.Request.Context(), token, c.ClientIP(), action); err != nil {
		a.log.Warn("turnstile verification failed",
			"action", action, "ip", c.ClientIP(), "error", err)
		fail(c, http.StatusForbidden, "verification_failed", "Please complete the verification and try again.")
		return false
	}
	return true
}

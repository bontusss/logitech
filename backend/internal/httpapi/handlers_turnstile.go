package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// requireHuman validates the Turnstile token sent in X-Turnstile-Token before
// the existing handler runs. When TURNSTILE_SECRET is unset it is a no-op, so
// local development and tests work without keys.
func (a *API) requireHuman(c *gin.Context, action string) bool {
	token := strings.TrimSpace(c.GetHeader("X-Turnstile-Token"))
	if err := a.turnstile.Verify(c.Request.Context(), token, c.ClientIP(), action); err != nil {
		a.log.Warn("turnstile verification failed",
			"action", action, "ip", c.ClientIP(), "error", err)
		fail(c, http.StatusForbidden, "verification_failed", "Please complete the verification and try again.")
		return false
	}
	return true
}

package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *API) twoFactorStatus(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	enabled, pending, dismissed, recoveryCodes, err := a.svc.TwoFactorStatus(c.Request.Context(), user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"enabled":                  enabled,
		"pending":                  pending,
		"prompt_dismissed":         dismissed,
		"recovery_codes_remaining": recoveryCodes,
	})
}

func (a *API) setupTwoFactor(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	secret, otpauthURL, err := a.svc.StartTOTPSetup(c.Request.Context(), user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"secret": secret, "otpauth_url": otpauthURL})
}

func (a *API) enableTwoFactor(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		Code string `json:"code" binding:"required,len=6,numeric"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter the six-digit code from your authenticator app.")
		return
	}
	codes, err := a.svc.EnableTOTP(c.Request.Context(), user.ID, req.Code)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":        "Two-factor authentication enabled.",
		"recovery_codes": codes,
	})
}

func (a *API) regenerateRecoveryCodes(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter your password to create new recovery codes.")
		return
	}
	codes, err := a.svc.RegenerateRecoveryCodes(c.Request.Context(), user.ID, req.Password)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recovery_codes": codes})
}

func (a *API) disableTwoFactor(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Enter your password to turn off two-factor authentication.")
		return
	}
	if err := a.svc.DisableTOTP(c.Request.Context(), user.ID, req.Password); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Two-factor authentication disabled."})
}

func (a *API) dismissTwoFactorPrompt(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	if err := a.svc.DismissTwoFactorPrompt(c.Request.Context(), user.ID); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

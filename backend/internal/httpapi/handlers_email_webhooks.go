package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type plunkEmailEvent struct {
	EmailID         string  `json:"emailId"`
	SentAt          *string `json:"sentAt"`
	DeliveredAt     *string `json:"deliveredAt"`
	BouncedAt       *string `json:"bouncedAt"`
	BounceType      string  `json:"bounceType"`
	BounceSubType   *string `json:"bounceSubType"`
	DiagnosticCode  *string `json:"diagnosticCode"`
	TransientBounce bool    `json:"transientBounce"`
	ComplainedAt    *string `json:"complainedAt"`
}

// plunkWebhook receives Plunk workflow webhooks and keeps email_jobs status in
// sync. The default Plunk payload nests the event fields under "event"; a
// custom body may send emailId at the top level.
func (a *API) plunkWebhook(c *gin.Context) {
	if secret := strings.TrimSpace(a.cfg.PlunkWebhookSecret); secret != "" {
		expected := []byte("Bearer " + secret)
		actual := []byte(c.GetHeader("Authorization"))
		if subtle.ConstantTimeCompare(expected, actual) != 1 {
			fail(c, http.StatusUnauthorized, "invalid_webhook_signature", "This webhook signature is invalid.")
			return
		}
	}

	var payload struct {
		EmailID string          `json:"emailId"`
		Event   plunkEmailEvent `json:"event"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Check the webhook payload.")
		return
	}

	emailID := strings.TrimSpace(payload.Event.EmailID)
	if emailID == "" {
		emailID = strings.TrimSpace(payload.EmailID)
	}
	if emailID == "" {
		c.JSON(http.StatusOK, gin.H{"received": true})
		return
	}

	ctx := c.Request.Context()
	event := payload.Event
	switch {
	case event.ComplainedAt != nil:
		a.updateEmailStatus(ctx, emailID, "failed", "marked as spam by the recipient")
	case event.BounceType != "" || event.BouncedAt != nil:
		if event.TransientBounce || strings.EqualFold(event.BounceType, "Transient") {
			a.log.Warn("transient email bounce", "provider_message_id", emailID, "subtype", stringValue(event.BounceSubType))
			c.JSON(http.StatusOK, gin.H{"received": true})
			return
		}
		detail := "permanent bounce"
		if event.BounceType != "" {
			detail = "permanent bounce (" + event.BounceType + ")"
		}
		if code := stringValue(event.DiagnosticCode); code != "" {
			detail += ": " + code
		}
		a.updateEmailStatus(ctx, emailID, "failed", detail)
	case event.DeliveredAt != nil:
		a.updateEmailStatus(ctx, emailID, "delivered", "")
	case event.SentAt != nil:
		a.updateEmailStatus(ctx, emailID, "sent", "")
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

func (a *API) updateEmailStatus(ctx context.Context, providerID, status, detail string) {
	var err error
	switch status {
	case "delivered":
		_, err = a.svc.DB.Exec(ctx, `
			UPDATE email_jobs
			SET status = 'delivered', delivered_at = COALESCE(delivered_at, now()),
			    last_error = NULL, updated_at = now()
			WHERE provider_message_id = $1 AND status IN ('sent', 'delivered')`, providerID)
	case "sent":
		_, err = a.svc.DB.Exec(ctx, `
			UPDATE email_jobs
			SET status = 'sent', sent_at = COALESCE(sent_at, now()), updated_at = now()
			WHERE provider_message_id = $1 AND status IN ('processing', 'sent')`, providerID)
	case "failed":
		_, err = a.svc.DB.Exec(ctx, `
			UPDATE email_jobs
			SET status = 'failed', last_error = left($2, 1000), updated_at = now()
			WHERE provider_message_id = $1 AND status <> 'failed'`, providerID, detail)
	}
	if err != nil {
		a.log.Error("could not apply email webhook status",
			"provider_message_id", providerID, "status", status, "error", err)
		return
	}
	a.log.Info("email webhook applied", "provider_message_id", providerID, "status", status)
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

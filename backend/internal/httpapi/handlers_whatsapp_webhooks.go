package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"hash"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bol-platform/backend/internal/whatsapp"
)

// verifyMetaWhatsAppWebhook answers Meta's GET subscription handshake.
func (a *API) verifyMetaWhatsAppWebhook(c *gin.Context) {
	token := strings.TrimSpace(a.cfg.WhatsAppMetaVerifyToken)
	if token == "" {
		fail(c, http.StatusServiceUnavailable, "whatsapp_webhook_unconfigured",
			"Set WHATSAPP_META_VERIFY_TOKEN to enable the Meta WhatsApp webhook.")
		return
	}
	if subtle.ConstantTimeCompare([]byte(c.Query("hub.verify_token")), []byte(token)) != 1 {
		fail(c, http.StatusForbidden, "invalid_webhook_token", "The webhook verification token is invalid.")
		return
	}
	c.String(http.StatusOK, c.Query("hub.challenge"))
}

// metaWhatsAppWebhook applies Cloud API delivery statuses to stored messages.
// Signatures are verified with WHATSAPP_META_APP_SECRET when it is set.
func (a *API) metaWhatsAppWebhook(c *gin.Context) {
	raw, err := c.GetRawData()
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Check the webhook payload.")
		return
	}
	if secret := strings.TrimSpace(a.cfg.WhatsAppMetaAppSecret); secret != "" {
		expected := "sha256=" + hmacHex(sha256.New, secret, raw)
		actual := strings.TrimSpace(c.GetHeader("X-Hub-Signature-256"))
		if subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) != 1 {
			fail(c, http.StatusUnauthorized, "invalid_webhook_signature", "This webhook signature is invalid.")
			return
		}
	}

	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Statuses []metaWebhookStatus `json:"statuses"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Check the webhook payload.")
		return
	}

	ctx := c.Request.Context()
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			for _, event := range change.Value.Statuses {
				messageID := strings.TrimSpace(event.ID)
				if messageID == "" {
					continue
				}
				status, ok := whatsapp.MetaDeliveryStatus(event.Status)
				if !ok {
					a.log.Debug("ignoring unhandled Meta WhatsApp status",
						"message_id", messageID, "status", event.Status)
					continue
				}
				at := time.Now()
				if event.Timestamp > 0 {
					at = time.Unix(event.Timestamp, 0)
				}
				a.svc.ApplyWhatsAppDeliveryStatus(ctx, whatsapp.ProviderMeta, messageID, status, metaErrorDetail(event.Errors), at)
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

// wahaWhatsAppWebhook applies WAHA message.ack events to stored messages.
// Requests are authenticated with WHATSAPP_WAHA_WEBHOOK_SECRET, either as the
// HMAC-SHA512 signature WAHA sends in X-Webhook-Hmac or as a shared secret in
// X-Webhook-Secret.
func (a *API) wahaWhatsAppWebhook(c *gin.Context) {
	raw, err := c.GetRawData()
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Check the webhook payload.")
		return
	}
	if secret := strings.TrimSpace(a.cfg.WhatsAppWAHAWebhookSecret); secret != "" {
		expectedHMAC := hmacHex(sha512.New, secret, raw)
		providedHMAC := strings.TrimSpace(c.GetHeader("X-Webhook-Hmac"))
		providedSecret := strings.TrimSpace(c.GetHeader("X-Webhook-Secret"))
		if subtle.ConstantTimeCompare([]byte(expectedHMAC), []byte(providedHMAC)) != 1 &&
			subtle.ConstantTimeCompare([]byte(secret), []byte(providedSecret)) != 1 {
			fail(c, http.StatusUnauthorized, "invalid_webhook_signature", "This webhook signature is invalid.")
			return
		}
	}

	var payload struct {
		Event   string `json:"event"`
		Session string `json:"session"`
		Payload struct {
			ID      string `json:"id"`
			Ack     int    `json:"ack"`
			AckName string `json:"ackName"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		fail(c, http.StatusBadRequest, "invalid_webhook", "Check the webhook payload.")
		return
	}

	messageID := strings.TrimSpace(payload.Payload.ID)
	if payload.Event != "message.ack" && payload.Event != "message.ack.group" {
		c.JSON(http.StatusOK, gin.H{"received": true})
		return
	}
	if messageID == "" {
		c.JSON(http.StatusOK, gin.H{"received": true})
		return
	}
	status, ok := whatsapp.WAHADeliveryStatus(payload.Payload.AckName, payload.Payload.Ack)
	if !ok {
		a.log.Debug("ignoring unhandled WAHA ack",
			"message_id", messageID, "ack", payload.Payload.Ack, "ack_name", payload.Payload.AckName)
		c.JSON(http.StatusOK, gin.H{"received": true})
		return
	}

	detail := ""
	if status == whatsapp.StatusFailed {
		detail = "waha reported a delivery error"
	}
	a.svc.ApplyWhatsAppDeliveryStatus(c.Request.Context(), whatsapp.ProviderWAHA, messageID, status, detail, time.Now())
	c.JSON(http.StatusOK, gin.H{"received": true})
}

// metaWebhookStatus is one entry from a Cloud API status webhook.
type metaWebhookStatus struct {
	ID        string            `json:"id"`
	Status    string            `json:"status"`
	Timestamp int64             `json:"timestamp"`
	Errors    []metaStatusError `json:"errors"`
}

type metaStatusError struct {
	Code    int    `json:"code"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Data    struct {
		Details string `json:"details"`
	} `json:"error_data"`
}

func metaErrorDetail(errors []metaStatusError) string {
	if len(errors) == 0 {
		return ""
	}
	parts := make([]string, 0, len(errors))
	for _, item := range errors {
		text := item.Message
		if text == "" {
			text = item.Title
		}
		if item.Data.Details != "" {
			text += ": " + item.Data.Details
		}
		if text == "" {
			continue
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "; ")
}

func hmacHex(newHash func() hash.Hash, secret string, body []byte) string {
	mac := hmac.New(newHash, []byte(secret))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/config"
	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/whatsapp"
)

type recordingNotifier struct {
	applied []string
}

func (n *recordingNotifier) SendVerificationCode(context.Context, string, string) error {
	return nil
}

func (n *recordingNotifier) SendBookingConfirmation(context.Context, string, whatsapp.BookingConfirmation) error {
	return nil
}

func (n *recordingNotifier) SendDeliveryStatus(context.Context, string, whatsapp.DeliveryUpdate) error {
	return nil
}

func (n *recordingNotifier) ApplyDeliveryStatus(_ context.Context, provider, messageID, status, _ string, _ time.Time) error {
	n.applied = append(n.applied, provider+"|"+messageID+"|"+status)
	return nil
}

func newWhatsAppWebhookAPI(cfg *config.Config, notifier whatsapp.Notifier) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := &API{
		cfg: cfg,
		svc: &service.Service{Log: log, WhatsApp: notifier},
		log: log,
	}
	engine := gin.New()
	engine.GET("/webhooks/whatsapp/meta", api.verifyMetaWhatsAppWebhook)
	engine.POST("/webhooks/whatsapp/meta", api.metaWhatsAppWebhook)
	engine.POST("/webhooks/whatsapp/waha", api.wahaWhatsAppWebhook)
	return engine
}

func TestVerifyMetaWhatsAppWebhookEchoesChallenge(t *testing.T) {
	engine := newWhatsAppWebhookAPI(&config.Config{WhatsAppMetaVerifyToken: "verify-token"}, &recordingNotifier{})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/webhooks/whatsapp/meta?hub.mode=subscribe&hub.verify_token=verify-token&hub.challenge=42", nil)
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "42", rec.Body.String())

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet,
		"/webhooks/whatsapp/meta?hub.verify_token=wrong&hub.challenge=42", nil)
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestMetaWhatsAppWebhookAppliesDeliveryStatuses(t *testing.T) {
	notifier := &recordingNotifier{}
	engine := newWhatsAppWebhookAPI(&config.Config{WhatsAppMetaAppSecret: "app-secret"}, notifier)

	body := `{"entry":[{"changes":[{"value":{"statuses":[
		{"id":"wamid.1","status":"delivered","timestamp":1713801234},
		{"id":"wamid.2","status":"failed","timestamp":1713801235,"errors":[{"code":131047,"title":"Re-engagement","error_data":{"details":"24h window closed"}}]}
	]}}]}]}`
	mac := hmacHex(sha256.New, "app-secret", []byte(body))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp/meta", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", "sha256="+mac)
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, []string{"meta|wamid.1|delivered", "meta|wamid.2|failed"}, notifier.applied)
}

func TestMetaWhatsAppWebhookRejectsInvalidSignature(t *testing.T) {
	notifier := &recordingNotifier{}
	engine := newWhatsAppWebhookAPI(&config.Config{WhatsAppMetaAppSecret: "app-secret"}, notifier)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp/meta", strings.NewReader(`{"entry":[]}`))
	req.Header.Set("X-Hub-Signature-256", "sha256=deadbeef")
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Empty(t, notifier.applied)
}

func TestWAHAWhatsAppWebhookAppliesAck(t *testing.T) {
	notifier := &recordingNotifier{}
	engine := newWhatsAppWebhookAPI(&config.Config{WhatsAppWAHAWebhookSecret: "waha-secret"}, notifier)

	body := `{"event":"message.ack","session":"bol","payload":{"id":"true_2348012345678@c.us_ABC","ack":3,"ackName":"READ"}}`
	signature := hmacHex(sha512.New, "waha-secret", []byte(body))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp/waha", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Hmac", signature)
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, []string{"waha|true_2348012345678@c.us_ABC|read"}, notifier.applied)
}

func TestWAHAWhatsAppWebhookIgnoresOtherEvents(t *testing.T) {
	notifier := &recordingNotifier{}
	engine := newWhatsAppWebhookAPI(&config.Config{}, notifier)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp/waha",
		strings.NewReader(`{"event":"message","payload":{"id":"x"}}`))
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Empty(t, notifier.applied)
}

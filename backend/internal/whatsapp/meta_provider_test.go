package whatsapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMetaProviderSendsConfiguredTemplate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v23.0/123456/messages", r.URL.Path)
		require.Equal(t, "Bearer access-token", r.Header.Get("Authorization"))

		var payload struct {
			To       string `json:"to"`
			Template struct {
				Name     string `json:"name"`
				Language struct {
					Code string `json:"code"`
				} `json:"language"`
				Components []struct {
					Parameters []struct {
						Text string `json:"text"`
					} `json:"parameters"`
				} `json:"components"`
			} `json:"template"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Equal(t, "2348012345678", payload.To)
		require.Equal(t, "bol_delivery_update", payload.Template.Name)
		require.Equal(t, "en_US", payload.Template.Language.Code)
		require.Equal(t, []string{"Ada", "Your package is in transit", "BOL Express", "BOL-123", "-"},
			parameterTexts(payload.Template.Components[0].Parameters))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.ABC"}]}`))
	}))
	defer server.Close()

	provider := NewMetaProvider(&MetaClient{
		AccessToken:   "access-token",
		PhoneNumberID: "123456",
		APIVersion:    "v23.0",
		GraphAPIURL:   server.URL,
		Client:        server.Client(),
	}, NewTemplates(TemplateConfig{
		VerificationName:     "bol_phone_verification",
		VerificationLanguage: "en_US",
		DeliveryName:         "bol_delivery_update",
	}))

	receipt, err := provider.Send(context.Background(), Message{
		To:       "+2348012345678",
		Template: TemplateDeliveryStatus,
		Values: map[string]string{
			ValueFirstName:    "Ada",
			ValueStatusLabel:  "Your package is in transit",
			ValueProvider:     "BOL Express",
			ValueTrackingCode: "BOL-123",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "wamid.ABC", receipt.MessageID)
	require.Equal(t, StatusSent, receipt.Status)
}

func TestMetaProviderSkipsTemplatesWithoutAName(t *testing.T) {
	provider := NewMetaProvider(&MetaClient{AccessToken: "token", PhoneNumberID: "1"}, NewTemplates(TemplateConfig{}))
	_, err := provider.Send(context.Background(), Message{
		To:       "+2348012345678",
		Template: TemplateBookingConfirmation,
		Values:   map[string]string{ValueFirstName: "Ada"},
	})
	require.ErrorIs(t, err, ErrTemplateNotConfigured)
	require.False(t, retryable(err))
}

func parameterTexts(params []struct {
	Text string `json:"text"`
}) []string {
	out := make([]string, 0, len(params))
	for _, param := range params {
		out = append(out, param.Text)
	}
	return out
}

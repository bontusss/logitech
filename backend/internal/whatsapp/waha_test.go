package whatsapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWAHAProviderSendsTextToItsOwnSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/sendText", r.URL.Path)
		require.Equal(t, "waha-key", r.Header.Get("X-Api-Key"))

		var payload struct {
			Session string `json:"session"`
			ChatID  string `json:"chatId"`
			Text    string `json:"text"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Equal(t, "bol-waha", payload.Session)
		require.Equal(t, "2348012345678@c.us", payload.ChatID)
		require.Contains(t, payload.Text, "BOL verification code: 123456")

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":{"_serialized":"true_2348012345678@c.us_ABC","id":"ABC","fromMe":true}}`))
	}))
	defer server.Close()

	provider := &WAHAProvider{
		BaseURL:   server.URL,
		APIKey:    "waha-key",
		Session:   "bol-waha",
		Templates: NewTemplates(TemplateConfig{}),
		Client:    server.Client(),
	}
	receipt, err := provider.Send(context.Background(), Message{
		To:       "+2348012345678",
		Template: TemplatePhoneVerification,
		Values:   map[string]string{ValueCode: "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, ProviderWAHA, receipt.Provider)
	require.Equal(t, "true_2348012345678@c.us_ABC", receipt.MessageID)
	require.Equal(t, "+2348012345678", receipt.To)
}

func TestWAHAProviderReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"session is not working"}`, http.StatusBadRequest)
	}))
	defer server.Close()

	provider := &WAHAProvider{
		BaseURL:   server.URL,
		Templates: NewTemplates(TemplateConfig{}),
		Client:    server.Client(),
	}
	_, err := provider.Send(context.Background(), Message{
		To:       "+2348012345678",
		Template: TemplatePhoneVerification,
		Values:   map[string]string{ValueCode: "123456"},
	})
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusBadRequest, apiErr.Status)
	require.False(t, retryable(err))
}

func TestWAHAMessageIDAcceptsBareString(t *testing.T) {
	require.Equal(t, "abc", wahaMessageID([]byte(`{"id":"abc"}`)))
	require.Equal(t, "", wahaMessageID([]byte(`{}`)))
}

func TestWARecipientChatID(t *testing.T) {
	require.Equal(t, "2348012345678@c.us", WAHAchatID("+2348012345678"))
	require.Equal(t, "2348012345678@c.us", WAHAchatID("2348012345678"))
}

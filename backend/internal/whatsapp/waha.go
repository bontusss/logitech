package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// WAHAProvider sends plain-text messages through a self-hosted WAHA instance.
// WAHA has no template catalogue, so the same Template values are rendered to
// text here.
type WAHAProvider struct {
	// BaseURL is the WAHA origin, e.g. http://localhost:3000. The /api/sendText
	// endpoint is appended to it.
	BaseURL   string
	APIKey    string
	Session   string
	Templates *Templates
	Client    *http.Client
}

func (p *WAHAProvider) Name() string { return ProviderWAHA }

func (p *WAHAProvider) Send(ctx context.Context, message Message) (Receipt, error) {
	if strings.TrimSpace(p.BaseURL) == "" {
		return Receipt{}, ErrNotConfigured
	}
	recipient, err := NormalizeRecipient(message.To)
	if err != nil {
		return Receipt{}, err
	}
	text, err := p.Templates.Text(message.Template, message.Values)
	if err != nil {
		return Receipt{}, err
	}

	session := strings.TrimSpace(p.Session)
	if session == "" {
		session = "default"
	}
	payload := struct {
		Session string `json:"session"`
		ChatID  string `json:"chatId"`
		Text    string `json:"text"`
	}{
		Session: session,
		ChatID:  WAHAchatID(recipient),
		Text:    text,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Receipt{}, fmt.Errorf("waha: encode message: %w", err)
	}

	url := strings.TrimRight(p.BaseURL, "/") + "/api/sendText"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encoded))
	if err != nil {
		return Receipt{}, fmt.Errorf("waha: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if key := strings.TrimSpace(p.APIKey); key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Receipt{}, fmt.Errorf("waha: send message: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return Receipt{}, &APIError{Provider: "waha", Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}

	return Receipt{
		Provider:  p.Name(),
		MessageID: wahaMessageID(raw),
		To:        recipient,
		Template:  message.Template,
		Status:    StatusSent,
		SentAt:    time.Now(),
	}, nil
}

// WAHAchatID converts an E.164 number into WAHA's chat id.
func WAHAchatID(phone string) string {
	return strings.TrimPrefix(strings.TrimSpace(phone), "+") + "@c.us"
}

// wahaMessageID extracts the message id from a WAHA response. Engines return
// either a bare string or an object, and webhooks echo the serialised form, so
// prefer that when it is present.
func wahaMessageID(raw []byte) string {
	var decoded struct {
		ID json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil || len(decoded.ID) == 0 {
		return ""
	}
	var id string
	if err := json.Unmarshal(decoded.ID, &id); err == nil {
		return id
	}
	var object struct {
		Serialized string `json:"_serialized"`
		ID         string `json:"id"`
	}
	if err := json.Unmarshal(decoded.ID, &object); err != nil {
		return ""
	}
	if object.Serialized != "" {
		return object.Serialized
	}
	return object.ID
}

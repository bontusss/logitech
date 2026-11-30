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

// MetaClient talks to the WhatsApp Cloud API. It is the same integration BOL
// already ships; SendVerificationCode keeps its original behaviour while
// SendTemplate adds the generic path the MetaProvider uses.
type MetaClient struct {
	AccessToken   string
	PhoneNumberID string
	APIVersion    string
	Template      string
	Language      string
	GraphAPIURL   string
	Client        *http.Client
}

type metaTemplateParameter struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type metaTemplateComponent struct {
	Type       string                  `json:"type"`
	Parameters []metaTemplateParameter `json:"parameters"`
}

type metaMessagePayload struct {
	MessagingProduct string `json:"messaging_product"`
	RecipientType    string `json:"recipient_type"`
	To               string `json:"to"`
	Type             string `json:"type"`
	Template         struct {
		Name     string `json:"name"`
		Language struct {
			Code string `json:"code"`
		} `json:"language"`
		Components []metaTemplateComponent `json:"components"`
	} `json:"template"`
}

func (m *MetaClient) SendVerificationCode(ctx context.Context, phone, code string) error {
	_, err := m.SendTemplate(ctx, phone, m.Template, m.Language, []string{code})
	return err
}

// SendTemplate sends an approved Cloud API template and returns the message id
// that Meta reports in delivery-status webhooks.
func (m *MetaClient) SendTemplate(ctx context.Context, phone, templateName, language string, params []string) (string, error) {
	if m.AccessToken == "" || m.PhoneNumberID == "" {
		return "", ErrNotConfigured
	}
	if strings.TrimSpace(templateName) == "" {
		return "", ErrTemplateNotConfigured
	}

	payload := metaMessagePayload{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               strings.TrimPrefix(strings.TrimSpace(phone), "+"),
		Type:             "template",
	}
	payload.Template.Name = templateName
	payload.Template.Language.Code = language
	parameters := make([]metaTemplateParameter, 0, len(params))
	for _, param := range params {
		parameters = append(parameters, metaTemplateParameter{Type: "text", Text: param})
	}
	payload.Template.Components = []metaTemplateComponent{{Type: "body", Parameters: parameters}}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("whatsapp: encode message: %w", err)
	}
	version := strings.Trim(m.APIVersion, "/")
	if version == "" {
		version = "v23.0"
	}
	baseURL := strings.TrimRight(m.GraphAPIURL, "/")
	if baseURL == "" {
		baseURL = "https://graph.facebook.com"
	}
	url := fmt.Sprintf("%s/%s/%s/messages", baseURL, version, m.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("whatsapp: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	client := m.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("whatsapp: send message: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", &APIError{Provider: "meta", Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}

	var decoded struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil || len(decoded.Messages) == 0 {
		return "", nil
	}
	return decoded.Messages[0].ID, nil
}

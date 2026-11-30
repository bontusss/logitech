package whatsapp

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Provider keys accepted by WHATSAPP_PROVIDER.
const (
	ProviderMeta = "meta"
	ProviderWAHA = "waha"
)

// MetaOptions holds the Cloud API configuration.
type MetaOptions struct {
	AccessToken   string
	PhoneNumberID string
	APIVersion    string
}

// WAHAOptions holds the WAHA configuration. WAHA must be signed in to its own
// WhatsApp number; never reuse the Cloud API number here.
type WAHAOptions struct {
	BaseURL string
	APIKey  string
	Session string
}

// Options selects and configures the active provider.
type Options struct {
	Provider       string
	Meta           MetaOptions
	WAHA           WAHAOptions
	Templates      TemplateConfig
	RetryLimit     int
	RetryBaseDelay time.Duration
}

// New builds the sender for the configured provider. It returns
// ErrNotConfigured (wrapped) when the selected provider lacks credentials, so
// the caller can start the API without WhatsApp and log a clear warning.
func New(opts Options, store StatusStore, log *slog.Logger) (*Sender, error) {
	provider := strings.ToLower(strings.TrimSpace(opts.Provider))
	if provider == "" {
		provider = ProviderMeta
	}
	templates := NewTemplates(opts.Templates)

	var active Provider
	switch provider {
	case ProviderMeta:
		if strings.TrimSpace(opts.Meta.AccessToken) == "" || strings.TrimSpace(opts.Meta.PhoneNumberID) == "" {
			return nil, fmt.Errorf("%w: set WHATSAPP_ACCESS_TOKEN and WHATSAPP_PHONE_NUMBER_ID for the meta provider", ErrNotConfigured)
		}
		active = NewMetaProvider(&MetaClient{
			AccessToken:   strings.TrimSpace(opts.Meta.AccessToken),
			PhoneNumberID: strings.TrimSpace(opts.Meta.PhoneNumberID),
			APIVersion:    strings.TrimSpace(opts.Meta.APIVersion),
			Client:        &http.Client{Timeout: 10 * time.Second},
		}, templates)
	case ProviderWAHA:
		if strings.TrimSpace(opts.WAHA.BaseURL) == "" {
			return nil, fmt.Errorf("%w: set WHATSAPP_WAHA_BASE_URL for the waha provider", ErrNotConfigured)
		}
		active = &WAHAProvider{
			BaseURL:   strings.TrimSpace(opts.WAHA.BaseURL),
			APIKey:    strings.TrimSpace(opts.WAHA.APIKey),
			Session:   strings.TrimSpace(opts.WAHA.Session),
			Templates: templates,
			Client:    &http.Client{Timeout: 30 * time.Second},
		}
	default:
		return nil, fmt.Errorf("whatsapp: unknown provider %q (use %q or %q)", provider, ProviderMeta, ProviderWAHA)
	}

	return NewSender(SenderOptions{
		Provider:       active,
		Store:          store,
		Logger:         log,
		RetryLimit:     opts.RetryLimit,
		RetryBaseDelay: opts.RetryBaseDelay,
	}), nil
}

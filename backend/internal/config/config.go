package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the runtime configuration for the API. Values come from the
// environment; cmd/server loads backend/.env in local development.
type Config struct {
	Env                             string
	Port                            string
	AppURL                          string
	DatabaseURL                     string
	RedisURL                        string
	JWTSecret                       string
	AccessTTL                       time.Duration
	RefreshTTL                      time.Duration
	CORSOrigins                     []string
	CookieSecure                    bool
	ExposeDevKeys                   bool
	APIPublicURL                    string
	AppDomain                       string
	MapProvider                     string
	GeoapifyAPIKey                  string
	GeoapifyBaseURL                 string
	GeoapifyMapAPIKey               string
	GeoapifyMapStyle                string
	GeoapifyDailyCreditCap          int
	GeoapifyRPS                     int
	GoogleProviderEnabled           bool
	GoogleMapsServerKey             string
	GooglePlacesBaseURL             string
	GoogleDailyRequestCap           int
	MarketplaceAddressInputDisabled bool
	AddressSearchProvider           string
	AddressSearchTokenSecret        string
	AddressSearchSessionTTL         time.Duration
	SuperAdminEmail                 string
	SuperAdminPassword              string
	PlunkSecretKey                  string
	PlunkFromEmail                  string
	PlunkWelcomeFromEmail           string
	PlunkSupportFromEmail           string
	PlunkWebhookSecret              string
	EmailRetryLimit                 int
	EmailFailureAlertThreshold      int
	// WhatsApp notifications. Provider selects meta or waha; the remaining
	// fields are provider-specific and read from the environment.
	WhatsAppProvider          string
	WhatsAppRetryLimit        int
	WhatsAppRetryBaseDelay    time.Duration
	WhatsAppBookingTemplate   string
	WhatsAppDeliveryTemplate  string
	WhatsAppAccessToken       string
	WhatsAppPhoneNumberID     string
	WhatsAppGraphAPIVersion   string
	WhatsAppOTPTemplate       string
	WhatsAppTemplateLanguage  string
	WhatsAppMetaAppSecret     string
	WhatsAppMetaVerifyToken   string
	WhatsAppWAHABaseURL       string
	WhatsAppWAHAAPIKey        string
	WhatsAppWAHASession       string
	WhatsAppWAHAWebhookSecret string
	GoogleClientID            string
	GoogleClientSecret        string
	GoogleRedirectURI         string
	TurnstileSecret           string
	TurnstileHostnames        []string
	VAPIDPublicKey            string
	VAPIDPrivateKey           string
	VAPIDSubject              string

	// Cloudflare R2 object storage (S3-compatible). Uploads stay disabled
	// until every credential is present.
	R2AccountID       string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Bucket          string
	R2Endpoint        string
	R2PublicBaseURL   string
	R2PresignTTL      time.Duration

	// Booking lifecycle and Paystack payments. Missing Paystack credentials
	// disable checkout and payouts without stopping the API.
	PaystackSecretKey     string
	PaystackBaseURL       string
	PaystackWebhookSecret string
	PaystackCallbackURL   string
	PlatformCommissionBPS int
	ProviderResponseTTL   time.Duration
	QuoteAcceptanceTTL    time.Duration
	PaymentTTL            time.Duration
	DeliveryCodeTTL       time.Duration
	DeliveryCodeAttempts  int
	BusinessTimezone      string
	PayoutRunTime         string
	PayoutsEnabled        bool
}

// PaystackConfigured reports whether checkout and transfer calls can be made.
func (c *Config) PaystackConfigured() bool {
	return c != nil && c.PaystackSecretKey != ""
}

// PaystackWebhookKey returns the key Paystack signs webhook payloads with.
// Paystack signs with the project secret key unless an override is set.
func (c *Config) PaystackWebhookKey() string {
	if c == nil {
		return ""
	}
	if c.PaystackWebhookSecret != "" {
		return c.PaystackWebhookSecret
	}
	return c.PaystackSecretKey
}

// R2Configured reports whether object storage has complete credentials.
func (c *Config) R2Configured() bool {
	return c != nil && c.R2AccountID != "" && c.R2AccessKeyID != "" &&
		c.R2SecretAccessKey != "" && c.R2Bucket != ""
}

const devJWTSecret = "dev-only-jwt-secret-change-before-production"

func Load() (*Config, error) {
	env := getenv("APP_ENV", "development")

	cfg := &Config{
		Env:                             env,
		Port:                            getenv("PORT", "8080"),
		AppURL:                          getenv("APP_URL", "http://localhost:3000"),
		DatabaseURL:                     getenv("DATABASE_URL", "postgres://app:app@localhost:5432/appdb?sslmode=disable"),
		RedisURL:                        getenv("REDIS_URL", "redis://localhost:6380/0"),
		JWTSecret:                       os.Getenv("JWT_SECRET"),
		AccessTTL:                       durationEnv("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTTL:                      durationEnv("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		APIPublicURL:                    getenv("API_PUBLIC_URL", "http://localhost:8080"),
		R2AccountID:                     strings.TrimSpace(os.Getenv("R2_ACCOUNT_ID")),
		R2AccessKeyID:                   strings.TrimSpace(os.Getenv("R2_ACCESS_KEY_ID")),
		R2SecretAccessKey:               strings.TrimSpace(os.Getenv("R2_SECRET_ACCESS_KEY")),
		R2Bucket:                        strings.TrimSpace(os.Getenv("R2_BUCKET")),
		R2Endpoint:                      strings.TrimRight(strings.TrimSpace(os.Getenv("R2_ENDPOINT")), "/"),
		R2PublicBaseURL:                 strings.TrimRight(strings.TrimSpace(os.Getenv("R2_PUBLIC_BASE_URL")), "/"),
		R2PresignTTL:                    durationEnv("R2_PRESIGN_TTL", 15*time.Minute),
		AppDomain:                       getenv("APP_DOMAIN", "localhost"),
		MapProvider:                     getenv("MAP_PROVIDER", "geoapify"),
		GeoapifyAPIKey:                  strings.TrimSpace(os.Getenv("GEOAPIFY_API_KEY")),
		GeoapifyBaseURL:                 strings.TrimSpace(os.Getenv("GEOAPIFY_BASE_URL")),
		GeoapifyMapAPIKey:               strings.TrimSpace(os.Getenv("GEOAPIFY_MAP_API_KEY")),
		GeoapifyMapStyle:                getenv("GEOAPIFY_MAP_STYLE", "osm-bright"),
		GeoapifyDailyCreditCap:          intEnv("GEOAPIFY_DAILY_CREDIT_CAP", 2400, 1000000),
		GeoapifyRPS:                     intEnv("GEOAPIFY_RPS", 5, 100),
		GoogleProviderEnabled:           boolEnv("GOOGLE_PROVIDER_ENABLED", false),
		GoogleMapsServerKey:             strings.TrimSpace(os.Getenv("GOOGLE_MAPS_SERVER_KEY")),
		GooglePlacesBaseURL:             strings.TrimSpace(os.Getenv("GOOGLE_PLACES_BASE_URL")),
		GoogleDailyRequestCap:           intEnv("GOOGLE_DAILY_REQUEST_CAP", 0, 1000000),
		MarketplaceAddressInputDisabled: boolEnv("MARKETPLACE_ADDRESS_INPUT_DISABLED", false),
		AddressSearchProvider:           strings.ToLower(getenv("ADDRESS_SEARCH_PROVIDER", "geoapify")),
		AddressSearchTokenSecret:        strings.TrimSpace(os.Getenv("ADDRESS_SEARCH_TOKEN_SECRET")),
		AddressSearchSessionTTL:         durationEnv("ADDRESS_SEARCH_SESSION_TTL", 30*time.Minute),
		SuperAdminEmail:                 os.Getenv("SUPER_ADMIN_EMAIL"),
		SuperAdminPassword:              os.Getenv("SUPER_ADMIN_PASSWORD"),
		PlunkSecretKey:                  os.Getenv("PLUNK_SECRET_KEY"),
		PlunkFromEmail:                  os.Getenv("PLUNK_FROM_EMAIL"),
		PlunkWelcomeFromEmail:           getenv("PLUNK_WELCOME_FROM_EMAIL", "nnana@bolapp.ng"),
		PlunkSupportFromEmail:           getenv("PLUNK_SUPPORT_FROM_EMAIL", "support@bolapp.ng"),
		PlunkWebhookSecret:              strings.TrimSpace(os.Getenv("PLUNK_WEBHOOK_SECRET")),
		EmailRetryLimit:                 intEnv("EMAIL_RETRY_LIMIT", 5, 20),
		EmailFailureAlertThreshold:      intEnv("EMAIL_FAILURE_ALERT_THRESHOLD", 5, 100000),
		WhatsAppProvider:                strings.ToLower(getenv("WHATSAPP_PROVIDER", "meta")),
		WhatsAppRetryLimit:              intEnv("WHATSAPP_RETRY_LIMIT", 2, 10),
		WhatsAppRetryBaseDelay:          durationEnv("WHATSAPP_RETRY_BASE_DELAY", time.Second),
		WhatsAppBookingTemplate:         strings.TrimSpace(os.Getenv("WHATSAPP_TEMPLATE_BOOKING")),
		WhatsAppDeliveryTemplate:        strings.TrimSpace(os.Getenv("WHATSAPP_TEMPLATE_DELIVERY")),
		WhatsAppAccessToken:             strings.TrimSpace(os.Getenv("WHATSAPP_ACCESS_TOKEN")),
		WhatsAppPhoneNumberID:           strings.TrimSpace(os.Getenv("WHATSAPP_PHONE_NUMBER_ID")),
		WhatsAppGraphAPIVersion:         getenv("WHATSAPP_GRAPH_API_VERSION", "v23.0"),
		WhatsAppOTPTemplate:             getenv("WHATSAPP_OTP_TEMPLATE", "bol_phone_verification"),
		WhatsAppTemplateLanguage:        getenv("WHATSAPP_TEMPLATE_LANGUAGE", "en_US"),
		WhatsAppMetaAppSecret:           strings.TrimSpace(os.Getenv("WHATSAPP_META_APP_SECRET")),
		WhatsAppMetaVerifyToken:         strings.TrimSpace(os.Getenv("WHATSAPP_META_VERIFY_TOKEN")),
		WhatsAppWAHABaseURL:             strings.TrimRight(strings.TrimSpace(os.Getenv("WHATSAPP_WAHA_BASE_URL")), "/"),
		WhatsAppWAHAAPIKey:              strings.TrimSpace(os.Getenv("WHATSAPP_WAHA_API_KEY")),
		WhatsAppWAHASession:             getenv("WHATSAPP_WAHA_SESSION", "default"),
		WhatsAppWAHAWebhookSecret:       strings.TrimSpace(os.Getenv("WHATSAPP_WAHA_WEBHOOK_SECRET")),
		GoogleClientID:                  strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GoogleClientSecret:              strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		GoogleRedirectURI:               strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URI")),
		TurnstileSecret:                 strings.TrimSpace(os.Getenv("TURNSTILE_SECRET")),
		TurnstileHostnames:              splitAndTrim(os.Getenv("TURNSTILE_HOSTNAMES")),
		VAPIDPublicKey:                  strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY")),
		VAPIDPrivateKey:                 strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY")),
		VAPIDSubject:                    getenv("VAPID_SUBJECT", "mailto:support@bolapp.ng"),
		PaystackSecretKey:               strings.TrimSpace(os.Getenv("PAYSTACK_SECRET_KEY")),
		PaystackBaseURL:                 strings.TrimRight(getenv("PAYSTACK_BASE_URL", "https://api.paystack.co"), "/"),
		PaystackWebhookSecret:           strings.TrimSpace(os.Getenv("PAYSTACK_WEBHOOK_SECRET")),
		PaystackCallbackURL:             strings.TrimSpace(os.Getenv("PAYSTACK_CALLBACK_URL")),
		PlatformCommissionBPS:           intEnv("PLATFORM_COMMISSION_BPS", 0, 10000),
		ProviderResponseTTL:             durationEnv("BOOKING_PROVIDER_RESPONSE_TIMEOUT", 15*time.Minute),
		QuoteAcceptanceTTL:              durationEnv("BOOKING_QUOTE_ACCEPTANCE_TIMEOUT", 24*time.Hour),
		PaymentTTL:                      durationEnv("BOOKING_PAYMENT_TIMEOUT", 24*time.Hour),
		DeliveryCodeTTL:                 durationEnv("DELIVERY_CODE_TTL", 7*24*time.Hour),
		DeliveryCodeAttempts:            intEnv("DELIVERY_CODE_MAX_ATTEMPTS", 5, 20),
		BusinessTimezone:                getenv("BUSINESS_TIMEZONE", "Africa/Lagos"),
		PayoutRunTime:                   getenv("PAYOUT_RUN_TIME", "18:00"),
		PayoutsEnabled:                  boolEnv("PAYOUTS_ENABLED", false),
	}

	// Fall back to APP_URL's host and the tenant domain so enabling Turnstile
	// needs one secret and still checks the request hostname against the
	// deployment. Local hostnames are only added outside production.
	if len(cfg.TurnstileHostnames) == 0 {
		addHostname := func(host string) {
			host = strings.TrimSpace(host)
			if host == "" {
				return
			}
			for _, existing := range cfg.TurnstileHostnames {
				if strings.EqualFold(existing, host) {
					return
				}
			}
			cfg.TurnstileHostnames = append(cfg.TurnstileHostnames, host)
		}
		isLocal := func(host string) bool {
			host = strings.ToLower(host)
			return host == "localhost" || host == "127.0.0.1" || host == "::1"
		}
		if parsed, err := url.Parse(cfg.AppURL); err == nil && parsed.Hostname() != "" {
			host := parsed.Hostname()
			if env != "production" || !isLocal(host) {
				addHostname(host)
			}
		}
		if cfg.AppDomain != "" && cfg.AppDomain != "localhost" {
			addHostname(cfg.AppDomain)
			addHostname("*." + cfg.AppDomain)
		}
	}

	if cfg.GoogleRedirectURI == "" {
		cfg.GoogleRedirectURI = strings.TrimRight(cfg.APIPublicURL, "/") + "/api/v1/auth/google/callback"
	}

	if cfg.JWTSecret == "" {
		if env == "production" {
			return nil, fmt.Errorf("JWT_SECRET is required in production")
		}
		cfg.JWTSecret = devJWTSecret
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if cfg.AddressSearchTokenSecret == "" {
		cfg.AddressSearchTokenSecret = cfg.JWTSecret
	}
	if len(cfg.AddressSearchTokenSecret) < 32 {
		return nil, fmt.Errorf("ADDRESS_SEARCH_TOKEN_SECRET must be at least 32 characters")
	}
	if cfg.AddressSearchProvider != "geoapify" && cfg.AddressSearchProvider != "google" {
		return nil, fmt.Errorf("ADDRESS_SEARCH_PROVIDER must be geoapify or google")
	}
	if cfg.AddressSearchProvider == "google" && !cfg.GoogleProviderEnabled {
		return nil, fmt.Errorf("ADDRESS_SEARCH_PROVIDER=google requires GOOGLE_PROVIDER_ENABLED=true")
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if env == "production" && cfg.PlunkSecretKey == "" {
		return nil, fmt.Errorf("PLUNK_SECRET_KEY is required in production")
	}
	if env == "production" && cfg.PlunkFromEmail == "" {
		return nil, fmt.Errorf("PLUNK_FROM_EMAIL is required in production")
	}
	if (cfg.PlunkSecretKey == "") != (cfg.PlunkFromEmail == "") {
		return nil, fmt.Errorf("PLUNK_SECRET_KEY and PLUNK_FROM_EMAIL must be configured together")
	}
	switch cfg.WhatsAppProvider {
	case "meta", "waha":
	default:
		return nil, fmt.Errorf("WHATSAPP_PROVIDER must be %q or %q", "meta", "waha")
	}

	origins := []string{cfg.AppURL, "http://localhost:3000", "http://127.0.0.1:3000"}
	if raw := os.Getenv("CORS_ORIGINS"); raw != "" {
		origins = splitAndTrim(raw)
	}
	cfg.CORSOrigins = origins

	secure, _ := strconv.ParseBool(getenv("COOKIE_SECURE", "false"))
	cfg.CookieSecure = secure || env == "production"
	// Verification and reset tokens are returned only outside production so
	// the flow can be exercised before a mail provider is connected.
	cfg.ExposeDevKeys = env != "production"

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func intEnv(key string, fallback, max int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 || value > max {
		return fallback
	}
	return value
}

func boolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func splitAndTrim(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

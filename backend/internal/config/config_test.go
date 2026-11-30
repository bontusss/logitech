package config

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWhatsAppProviderSelection(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", strings.Repeat("x", 40))
	t.Setenv("DATABASE_URL", "postgres://example")

	t.Setenv("WHATSAPP_PROVIDER", "twilio")
	_, err := Load()
	require.ErrorContains(t, err, "WHATSAPP_PROVIDER")

	t.Setenv("WHATSAPP_PROVIDER", "waha")
	t.Setenv("WHATSAPP_WAHA_BASE_URL", "http://waha:3000/")
	t.Setenv("WHATSAPP_RETRY_LIMIT", "4")
	t.Setenv("WHATSAPP_RETRY_BASE_DELAY", "2s")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "waha", cfg.WhatsAppProvider)
	require.Equal(t, "http://waha:3000", cfg.WhatsAppWAHABaseURL)
	require.Equal(t, 4, cfg.WhatsAppRetryLimit)
	require.Equal(t, 2*time.Second, cfg.WhatsAppRetryBaseDelay)
	require.Equal(t, "default", cfg.WhatsAppWAHASession)

	t.Setenv("WHATSAPP_PROVIDER", "")
	cfg, err = Load()
	require.NoError(t, err)
	require.Equal(t, "meta", cfg.WhatsAppProvider)
}

func TestProductionRequiresPlunkCredentials(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", strings.Repeat("x", 40))
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("PLUNK_SECRET_KEY", "")
	t.Setenv("PLUNK_FROM_EMAIL", "")
	t.Setenv("GEOAPIFY_API_KEY", "test-geoapify-key")
	t.Setenv("GEOAPIFY_MAP_STYLE", "osm-bright")

	_, err := Load()
	require.ErrorContains(t, err, "PLUNK_SECRET_KEY")

	t.Setenv("PLUNK_SECRET_KEY", "sk_test")
	_, err = Load()
	require.ErrorContains(t, err, "PLUNK_FROM_EMAIL")

	t.Setenv("PLUNK_FROM_EMAIL", "hello@example.com")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "sk_test", cfg.PlunkSecretKey)
	require.Equal(t, "hello@example.com", cfg.PlunkFromEmail)
	require.Equal(t, "geoapify", cfg.MapProvider)
	require.Equal(t, "test-geoapify-key", cfg.GeoapifyAPIKey)
	require.Equal(t, "osm-bright", cfg.GeoapifyMapStyle)
}

package whatsapp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTemplatesMapValuesToMetaParametersInOrder(t *testing.T) {
	templates := NewTemplates(TemplateConfig{DeliveryName: "bol_delivery_update"})
	def, err := templates.Resolve(TemplateDeliveryStatus)
	require.NoError(t, err)
	require.Equal(t, "bol_delivery_update", def.MetaName)
	require.Equal(t, []string{ValueFirstName, ValueStatusLabel, ValueProvider, ValueTrackingCode, ValueTrackingURL}, def.Params)

	params := templates.Params(def, map[string]string{
		ValueFirstName:    "Ada",
		ValueStatusLabel:  "Your package is in transit",
		ValueProvider:     "BOL Express",
		ValueTrackingCode: "BOL-123",
	})
	require.Equal(t, []string{"Ada", "Your package is in transit", "BOL Express", "BOL-123", "-"}, params)
}

func TestTemplatesRenderProviderIndependentText(t *testing.T) {
	templates := NewTemplates(TemplateConfig{})
	text, err := templates.Text(TemplateDeliveryStatus, map[string]string{
		ValueFirstName:    "Ada",
		ValueProvider:     "BOL Express",
		ValueTrackingCode: "BOL-123",
		ValueTrackingURL:  "https://basedonlogistics.com/track/BOL-123",
		ValueStatusLabel:  "Your package was delivered",
		ValueStatusBody:   "Your delivery has been completed.",
	})
	require.NoError(t, err)
	require.Contains(t, text, "Hi Ada,")
	require.Contains(t, text, "Your package was delivered")
	require.Contains(t, text, "Track this delivery: https://basedonlogistics.com/track/BOL-123")
}

func TestTemplatesRenderVerificationCode(t *testing.T) {
	templates := NewTemplates(TemplateConfig{VerificationName: "bol_phone_verification"})
	text, err := templates.Text(TemplatePhoneVerification, map[string]string{ValueCode: "123456"})
	require.NoError(t, err)
	require.Contains(t, text, "123456")
}

func TestUnknownTemplateKeyIsRejected(t *testing.T) {
	templates := NewTemplates(TemplateConfig{})
	_, err := templates.Resolve("unknown")
	require.Error(t, err)
}

package whatsapp

import (
	"fmt"
	"strings"
)

// Value keys shared by every template. Meta receives them in the order declared
// by Template.Params; WAHA renders them into text.
const (
	ValueFirstName    = "first_name"
	ValueProvider     = "provider"
	ValueTrackingCode = "tracking_code"
	ValueTrackingURL  = "tracking_url"
	ValuePickup       = "pickup"
	ValueDropoff      = "dropoff"
	ValueAmount       = "amount"
	ValueStatusLabel  = "status_label"
	ValueStatusBody   = "status_body"
	ValueCode         = "code"
)

// Template describes one message in both provider dialects.
type Template struct {
	Key      TemplateKey
	MetaName string
	Language string
	// Params is the ordered body-parameter list of the approved Meta template.
	Params []string
	// Render builds the plain-text body used by WAHA and in logs.
	Render func(values map[string]string) string
}

// TemplateConfig holds the provider-specific names. Meta needs an approved
// template name per message; an empty name disables that message for Meta
// while WAHA keeps working because it sends plain text.
type TemplateConfig struct {
	VerificationName     string
	VerificationLanguage string
	BookingName          string
	DeliveryName         string
}

// Templates resolves template keys to their definition.
type Templates struct {
	defs map[TemplateKey]Template
}

func NewTemplates(cfg TemplateConfig) *Templates {
	language := strings.TrimSpace(cfg.VerificationLanguage)
	if language == "" {
		language = "en_US"
	}
	defs := map[TemplateKey]Template{
		TemplatePhoneVerification: {
			Key:      TemplatePhoneVerification,
			MetaName: strings.TrimSpace(cfg.VerificationName),
			Language: language,
			Params:   []string{ValueCode},
			Render:   renderVerification,
		},
		TemplateBookingConfirmation: {
			Key:      TemplateBookingConfirmation,
			MetaName: strings.TrimSpace(cfg.BookingName),
			Language: language,
			Params: []string{
				ValueFirstName, ValueProvider, ValueTrackingCode, ValueTrackingURL,
			},
			Render: renderBookingConfirmation,
		},
		TemplateDeliveryStatus: {
			Key:      TemplateDeliveryStatus,
			MetaName: strings.TrimSpace(cfg.DeliveryName),
			Language: language,
			Params: []string{
				ValueFirstName, ValueStatusLabel, ValueProvider, ValueTrackingCode, ValueTrackingURL,
			},
			Render: renderDeliveryStatus,
		},
	}
	return &Templates{defs: defs}
}

// Resolve returns the definition for a template key.
func (t *Templates) Resolve(key TemplateKey) (Template, error) {
	if t == nil {
		return Template{}, fmt.Errorf("%w: %s", ErrTemplateNotConfigured, key)
	}
	def, ok := t.defs[key]
	if !ok {
		return Template{}, fmt.Errorf("whatsapp: unknown template %q", key)
	}
	return def, nil
}

// Params returns the ordered Meta body parameters for a set of values. Empty
// values become "-" because Meta rejects blank template parameters.
func (t *Templates) Params(def Template, values map[string]string) []string {
	params := make([]string, 0, len(def.Params))
	for _, key := range def.Params {
		value := strings.TrimSpace(values[key])
		if value == "" {
			value = "-"
		}
		params = append(params, value)
	}
	return params
}

// Text renders the plain-text body for a message.
func (t *Templates) Text(key TemplateKey, values map[string]string) (string, error) {
	def, err := t.Resolve(key)
	if err != nil {
		return "", err
	}
	if def.Render == nil {
		return "", fmt.Errorf("whatsapp: template %q has no text renderer", key)
	}
	return strings.TrimSpace(def.Render(values)), nil
}

func renderVerification(values map[string]string) string {
	code := strings.TrimSpace(values[ValueCode])
	return "BOL verification code: " + code + "\n\n" +
		"This code expires in 10 minutes. If you did not request it, ignore this message."
}

func renderBookingConfirmation(values map[string]string) string {
	lines := []string{greeting(values)}
	lines = append(lines, "", fmt.Sprintf(
		"Your booking request has been sent to %s. They will review it and confirm shortly.",
		valueOr(values, ValueProvider, "the provider")))
	if code := strings.TrimSpace(values[ValueTrackingCode]); code != "" {
		lines = append(lines, "", "Tracking code: "+code)
	}
	if amount := strings.TrimSpace(values[ValueAmount]); amount != "" {
		lines = append(lines, "Delivery price: "+amount)
	}
	if pickup := strings.TrimSpace(values[ValuePickup]); pickup != "" {
		lines = append(lines, "Pickup: "+pickup)
	}
	if dropoff := strings.TrimSpace(values[ValueDropoff]); dropoff != "" {
		lines = append(lines, "Drop-off: "+dropoff)
	}
	if url := strings.TrimSpace(values[ValueTrackingURL]); url != "" {
		lines = append(lines, "", "Track your delivery: "+url)
	}
	return strings.Join(lines, "\n")
}

func renderDeliveryStatus(values map[string]string) string {
	label := valueOr(values, ValueStatusLabel, "Your delivery was updated")
	body := strings.TrimSpace(values[ValueStatusBody])

	lines := []string{greeting(values), "", label}
	if body != "" {
		lines = append(lines, body)
	}
	reference := "Delivery with " + valueOr(values, ValueProvider, "your provider")
	if code := strings.TrimSpace(values[ValueTrackingCode]); code != "" {
		reference += " · " + code
	}
	lines = append(lines, "", reference)
	if url := strings.TrimSpace(values[ValueTrackingURL]); url != "" {
		lines = append(lines, "Track this delivery: "+url)
	}
	return strings.Join(lines, "\n")
}

func greeting(values map[string]string) string {
	if name := firstName(values[ValueFirstName]); name != "" {
		return "Hi " + name + ","
	}
	return "Hi,"
}

func valueOr(values map[string]string, key, fallback string) string {
	if value := strings.TrimSpace(values[key]); value != "" {
		return value
	}
	return fallback
}

// DeliveryStatusCopy returns the headline and supporting sentence for a
// delivery status, mirroring the transactional email copy.
func DeliveryStatusCopy(status string) (string, string) {
	switch status {
	case "assigned":
		return "A driver is assigned", "Your provider has assigned a driver to this delivery. Pickup is the next step."
	case "picked_up":
		return "Your package was picked up", "The driver has collected your package and it is on its way."
	case "in_transit":
		return "Your package is in transit", "Your package is moving. Use the tracking link for the latest progress."
	case "out_for_delivery":
		return "Out for delivery", "The rider is on the way. Have your delivery code ready."
	case "accepted", "awaiting_payment":
		return "Payment is due", "Your provider accepted the booking. Pay the final price to confirm it."
	case "revised_price":
		return "A revised price was proposed", "Review the new price and accept or reject it before it expires."
	case "revised_accepted":
		return "Revised price accepted", "Payment is now due for your booking."
	case "payment_confirmed":
		return "Payment confirmed", "Your booking is confirmed. Keep your delivery code safe."
	case "payment_failed":
		return "Payment failed", "No money was taken. You can try paying again."
	case "expired":
		return "Booking expired", "The booking window closed before it was completed."
	case "refunded":
		return "Refund issued", "Your payment was refunded to the original payment method."
	case "delivery_failed":
		return "Delivery attempt failed", "The provider could not complete this delivery."
	case "returned":
		return "Package returned", "The package is being returned to the sender."
	case "handed_to_partner":
		return "Handed to a partner carrier", "Your package is now with a partner carrier. Use the tracking link for the latest progress."
	case "arrived_destination":
		return "Arrived in the destination city", "Your package reached the destination city and is moving to the last step."
	case "ready_for_collection":
		return "Ready for collection", "Your package is ready. Collect it at the pickup point with your collection code."
	case "delivered":
		return "Your package was delivered", "Your delivery has been completed. We would love to hear how it went."
	case "cancelled":
		return "Your delivery was cancelled", "This delivery has been cancelled. Contact the provider if you need to rebook."
	default:
		return "Your delivery was updated", "Track the latest progress using the tracking link."
	}
}

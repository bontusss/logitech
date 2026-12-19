// Package whatsapp sends BOL's outbound WhatsApp messages through a swappable
// provider. Application code depends on Notifier only; the provider (Meta
// WhatsApp Cloud API or WAHA) is chosen at startup from WHATSAPP_PROVIDER.
package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// TemplateKey identifies one of BOL's outbound messages. It is provider
// independent: the Meta provider maps it to an approved template name, while
// the WAHA provider renders the same values into plain text.
type TemplateKey string

const (
	TemplatePhoneVerification   TemplateKey = "phone_verification"
	TemplateBookingConfirmation TemplateKey = "booking_confirmation"
	TemplateDeliveryStatus      TemplateKey = "delivery_status"
)

var (
	ErrNotConfigured         = errors.New("whatsapp: provider is not configured")
	ErrTemplateNotConfigured = errors.New("whatsapp: template is not configured for this provider")
	ErrInvalidRecipient      = errors.New("whatsapp: recipient must be an international E.164 phone number")
)

// Message is a provider-independent outbound message.
type Message struct {
	// To is the recipient in E.164 format, e.g. +2348012345678.
	To       string
	Template TemplateKey
	Values   map[string]string
}

// Receipt is the provider's acknowledgement of a send. MessageID is the id the
// provider returns and later echoes in delivery-status webhooks.
type Receipt struct {
	Provider  string
	MessageID string
	To        string
	Template  TemplateKey
	Status    string
	SentAt    time.Time
}

// Provider is the boundary every WhatsApp backend implements.
type Provider interface {
	// Name returns the provider key used in configuration and stored receipts.
	Name() string
	// Send delivers one templated message.
	Send(ctx context.Context, message Message) (Receipt, error)
}

// Notifier is the surface the rest of the application uses. Verification,
// booking confirmations and delivery updates all go through it, so no caller
// knows which provider is active.
type Notifier interface {
	SendVerificationCode(ctx context.Context, phone, code string) error
	SendBookingConfirmation(ctx context.Context, phone string, message BookingConfirmation) error
	SendDeliveryStatus(ctx context.Context, phone string, message DeliveryUpdate) error
	ApplyDeliveryStatus(ctx context.Context, provider, messageID, status, detail string, at time.Time) error
}

// BookingConfirmation carries the values for a booking confirmation message.
type BookingConfirmation struct {
	FullName       string
	ProviderName   string
	TrackingCode   string
	TrackingURL    string
	PickupAddress  string
	DropoffAddress string
	Amount         string
}

// DeliveryUpdate carries the values for a delivery status message.
type DeliveryUpdate struct {
	FullName       string
	ProviderName   string
	TrackingCode   string
	TrackingURL    string
	Status         string
	PickupAddress  string
	DropoffAddress string
	Note           string
}

// APIError is a non-2xx response from a provider API.
type APIError struct {
	Provider string
	Status   int
	Body     string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: unexpected status %d: %s", e.Provider, e.Status, e.Body)
}

// retryable reports whether another attempt could succeed. Configuration and
// recipient problems are permanent; rate limits, server errors and transport
// failures are worth retrying.
func retryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrTemplateNotConfigured) || errors.Is(err, ErrInvalidRecipient) ||
		errors.Is(err, ErrNotConfigured) {
		return false
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Status == http.StatusTooManyRequests || apiErr.Status >= http.StatusInternalServerError
	}
	return true
}

// NormalizeRecipient trims formatting characters and validates the E.164 shape
// providers expect. The normalised value keeps the leading "+"; providers strip
// it when they build their own recipient identifier.
func NormalizeRecipient(phone string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(phone))
	if cleaned == "" {
		return "", ErrInvalidRecipient
	}
	if !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + strings.TrimPrefix(cleaned, "00")
	}
	digits := strings.TrimPrefix(cleaned, "+")
	if digits == "" || digits[0] == '0' {
		return "", ErrInvalidRecipient
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return "", ErrInvalidRecipient
		}
	}
	if len(digits) < 8 || len(digits) > 15 {
		return "", ErrInvalidRecipient
	}
	return "+" + digits, nil
}

func firstName(fullName string) string {
	fields := strings.Fields(fullName)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

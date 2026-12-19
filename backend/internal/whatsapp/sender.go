package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// SenderOptions configures the provider-independent sender.
type SenderOptions struct {
	Provider Provider
	Store    StatusStore
	Logger   *slog.Logger
	// RetryLimit is the number of extra attempts after the first failure.
	RetryLimit int
	// RetryBaseDelay is doubled after each failed attempt.
	RetryBaseDelay time.Duration
}

// Sender implements Notifier for whichever Provider is configured. It owns
// validation, retries, logging and delivery-status recording so providers stay
// small and idiomatic.
type Sender struct {
	provider       Provider
	store          StatusStore
	log            *slog.Logger
	retryLimit     int
	retryBaseDelay time.Duration
}

func NewSender(opts SenderOptions) *Sender {
	if opts.Provider == nil {
		return nil
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	retryLimit := opts.RetryLimit
	if retryLimit < 0 {
		retryLimit = 0
	}
	baseDelay := opts.RetryBaseDelay
	if baseDelay <= 0 {
		baseDelay = time.Second
	}
	return &Sender{
		provider:       opts.Provider,
		store:          opts.Store,
		log:            logger,
		retryLimit:     retryLimit,
		retryBaseDelay: baseDelay,
	}
}

// ProviderName reports the active provider for logs and diagnostics.
func (s *Sender) ProviderName() string {
	if s == nil || s.provider == nil {
		return ""
	}
	return s.provider.Name()
}

func (s *Sender) SendVerificationCode(ctx context.Context, phone, code string) error {
	return s.send(ctx, Message{
		To:       phone,
		Template: TemplatePhoneVerification,
		Values:   map[string]string{ValueCode: code},
	})
}

func (s *Sender) SendBookingConfirmation(ctx context.Context, phone string, message BookingConfirmation) error {
	return s.send(ctx, Message{
		To:       phone,
		Template: TemplateBookingConfirmation,
		Values: map[string]string{
			ValueFirstName:    message.FullName,
			ValueProvider:     message.ProviderName,
			ValueTrackingCode: message.TrackingCode,
			ValueTrackingURL:  message.TrackingURL,
			ValuePickup:       message.PickupAddress,
			ValueDropoff:      message.DropoffAddress,
			ValueAmount:       message.Amount,
		},
	})
}

func (s *Sender) SendDeliveryStatus(ctx context.Context, phone string, message DeliveryUpdate) error {
	label, body := DeliveryStatusCopy(message.Status)
	if strings.TrimSpace(message.Note) != "" {
		body = body + " " + strings.TrimSpace(message.Note)
	}
	return s.send(ctx, Message{
		To:       phone,
		Template: TemplateDeliveryStatus,
		Values: map[string]string{
			ValueFirstName:    message.FullName,
			ValueProvider:     message.ProviderName,
			ValueTrackingCode: message.TrackingCode,
			ValueTrackingURL:  message.TrackingURL,
			ValueStatusLabel:  label,
			ValueStatusBody:   body,
		},
	})
}

// ApplyDeliveryStatus updates the stored state of a message from a provider
// webhook. It is a no-op when status persistence is disabled.
func (s *Sender) ApplyDeliveryStatus(ctx context.Context, provider, messageID, status, detail string, at time.Time) error {
	if s == nil || messageID == "" {
		return nil
	}
	if s.store == nil {
		s.log.Info("whatsapp delivery status",
			"provider", provider, "message_id", messageID, "status", status)
		return nil
	}
	if err := s.store.Apply(ctx, provider, messageID, status, detail, at); err != nil {
		return fmt.Errorf("whatsapp: store delivery status: %w", err)
	}
	s.log.Info("whatsapp delivery status applied",
		"provider", provider, "message_id", messageID, "status", status)
	return nil
}

// send delivers one message with bounded exponential-backoff retries.
func (s *Sender) send(ctx context.Context, message Message) error {
	if s == nil || s.provider == nil {
		return ErrNotConfigured
	}
	recipient, err := NormalizeRecipient(message.To)
	if err != nil {
		return err
	}
	message.To = recipient

	attempts := s.retryLimit + 1
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		receipt, sendErr := s.provider.Send(ctx, message)
		if sendErr == nil {
			s.record(ctx, receipt)
			s.log.Info("whatsapp message sent",
				"provider", s.provider.Name(),
				"template", message.Template,
				"recipient", recipient,
				"message_id", receipt.MessageID)
			return nil
		}
		lastErr = sendErr

		if !retryable(sendErr) || attempt == attempts {
			break
		}
		delay := s.backoff(attempt)
		s.log.Warn("whatsapp send failed; retrying",
			"provider", s.provider.Name(),
			"template", message.Template,
			"recipient", recipient,
			"attempt", attempt,
			"attempts", attempts,
			"retry_in", delay,
			"error", sendErr)
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	s.log.Error("whatsapp send failed",
		"provider", s.provider.Name(),
		"template", message.Template,
		"recipient", recipient,
		"attempts", attempts,
		"error", lastErr)
	return fmt.Errorf("whatsapp: send %s to %s: %w", message.Template, recipient, lastErr)
}

func (s *Sender) record(ctx context.Context, receipt Receipt) {
	if s.store == nil || receipt.MessageID == "" {
		return
	}
	if err := s.store.Record(ctx, receipt); err != nil {
		s.log.Warn("could not record the WhatsApp message",
			"provider", receipt.Provider,
			"template", receipt.Template,
			"message_id", receipt.MessageID,
			"error", err)
	}
}

func (s *Sender) backoff(attempt int) time.Duration {
	delay := s.retryBaseDelay
	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay > 30*time.Second {
			return 30 * time.Second
		}
	}
	return delay
}

var _ Notifier = (*Sender)(nil)

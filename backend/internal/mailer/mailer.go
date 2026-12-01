package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ErrDuplicateSend means Plunk already accepted this exact message under the
// supplied Idempotency-Key. Retries treat it as success.
var ErrDuplicateSend = errors.New("plunk: duplicate send")

// Outbound is a rendered message that can be queued durably before delivery.
type Outbound struct {
	Kind      string
	To        string
	Subject   string
	Body      string
	FromName  string
	FromEmail string
	ReplyTo   string
}

// Outbox persists rendered messages for an independent delivery worker.
type Outbox interface {
	Enqueue(ctx context.Context, message Outbound) error
}

// DeliveryAlert summarises a spike in failed transactional emails.
type DeliveryAlert struct {
	Failures  int
	Threshold int
	Pending   int
	Window    string
}

// Mailer is the outbound email boundary. Auth and one-off operational messages
// are sent directly; welcome and provider-onboarding sequences are started as
// Plunk workflow events so delivery timing is handled by Plunk.
type Mailer interface {
	SendVerification(ctx context.Context, to, token string) error
	SendPasswordReset(ctx context.Context, to, token string) error
	SendInvitation(ctx context.Context, to, companyName, token string) error
	SendProviderApproved(ctx context.Context, to, fullName, companyName string) error
	SendProviderSuspended(ctx context.Context, to, fullName, companyName string) error
	SendProviderReactivated(ctx context.Context, to, fullName, companyName string) error
	SendDriverWelcome(ctx context.Context, to, fullName, companyName, portalURL string) error
	SendBookingConfirmation(ctx context.Context, to string, email BookingEmail) error
	SendBookingRequestAlert(ctx context.Context, to string, email BookingRequestEmail) error
	SendDeliveryUpdate(ctx context.Context, to string, email DeliveryEmail) error
	SendReviewRequest(ctx context.Context, to string, email ReviewEmail) error
	SendDeliveryAlert(ctx context.Context, to, fullName string, alert DeliveryAlert) error
	SendSubscriptionConfirmed(ctx context.Context, to, fullName, plan, amount, currency, nextBilling string) error
	SendPaymentFailed(ctx context.Context, to, fullName, plan, amount, currency, retryURL string) error
	SendRenewalReminder(ctx context.Context, to, fullName, plan, amount, currency, renewalDate string) error
	SendSubscriptionEnded(ctx context.Context, to, fullName, plan string) error
	StartWelcomeSequence(ctx context.Context, to, fullName, companyName string, provider bool) error
	StartProviderOnboarding(ctx context.Context, to, fullName, companyName string) error
	CompleteProviderOnboarding(ctx context.Context, to string) error
}

// LogMailer writes what would have been sent. It is used in development when
// Plunk is not configured.
type LogMailer struct {
	Logger *slog.Logger
	AppURL string
}

func (m *LogMailer) SendVerification(_ context.Context, to, token string) error {
	m.Logger.Info("email verification requested",
		"to", to,
		"link", fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(m.AppURL, "/"), token),
	)
	return nil
}

func (m *LogMailer) SendPasswordReset(_ context.Context, to, token string) error {
	m.Logger.Info("password reset requested",
		"to", to,
		"link", fmt.Sprintf("%s/forgot-password?token=%s", strings.TrimRight(m.AppURL, "/"), token),
	)
	return nil
}

func (m *LogMailer) SendInvitation(_ context.Context, to, companyName, token string) error {
	m.Logger.Info("company invitation created", "to", to, "company", companyName, "token", token)
	return nil
}

func (m *LogMailer) SendProviderApproved(_ context.Context, to, fullName, companyName string) error {
	m.Logger.Info("provider approval email", "to", to, "name", fullName, "company", companyName)
	return nil
}

func (m *LogMailer) SendProviderSuspended(_ context.Context, to, fullName, companyName string) error {
	m.Logger.Warn("provider suspension email", "to", to, "name", fullName, "company", companyName)
	return nil
}

func (m *LogMailer) SendProviderReactivated(_ context.Context, to, fullName, companyName string) error {
	m.Logger.Info("provider reactivation email", "to", to, "name", fullName, "company", companyName)
	return nil
}

func (m *LogMailer) SendDriverWelcome(_ context.Context, to, fullName, companyName, _ string) error {
	m.Logger.Info("driver welcome email requested", "to", to, "name", fullName, "company", companyName)
	return nil
}

func (m *LogMailer) SendBookingConfirmation(_ context.Context, to string, email BookingEmail) error {
	m.Logger.Info("booking confirmation email requested",
		"to", to, "tracking_code", email.TrackingCode, "provider", email.ProviderName,
		"price_minor", email.PriceMinor, "currency", email.Currency)
	return nil
}

func (m *LogMailer) SendBookingRequestAlert(_ context.Context, to string, email BookingRequestEmail) error {
	m.Logger.Info("provider booking request alert requested",
		"to", to, "tracking_code", email.TrackingCode, "customer", email.CustomerName)
	return nil
}

func (m *LogMailer) SendDeliveryUpdate(_ context.Context, to string, email DeliveryEmail) error {
	m.Logger.Info("delivery update email requested",
		"to", to, "tracking_code", email.TrackingCode, "status", email.Status)
	return nil
}

func (m *LogMailer) SendReviewRequest(_ context.Context, to string, email ReviewEmail) error {
	m.Logger.Info("review request email requested",
		"to", to, "tracking_code", email.TrackingCode, "provider", email.ProviderName)
	return nil
}

func (m *LogMailer) SendDeliveryAlert(_ context.Context, to, fullName string, alert DeliveryAlert) error {
	m.Logger.Warn("email delivery failure alert requested",
		"to", to, "name", fullName, "failures", alert.Failures,
		"threshold", alert.Threshold, "pending", alert.Pending)
	return nil
}

func (m *LogMailer) SendSubscriptionConfirmed(_ context.Context, to, fullName, plan, amount, currency, nextBilling string) error {
	m.Logger.Info("subscription confirmation email requested",
		"to", to, "name", fullName, "plan", plan, "amount", amount, "currency", currency, "next_billing", nextBilling)
	return nil
}

func (m *LogMailer) SendPaymentFailed(_ context.Context, to, fullName, plan, amount, currency, retryURL string) error {
	m.Logger.Warn("payment failure email requested",
		"to", to, "name", fullName, "plan", plan, "amount", amount, "currency", currency, "retry_url", retryURL)
	return nil
}

func (m *LogMailer) SendRenewalReminder(_ context.Context, to, fullName, plan, amount, currency, renewalDate string) error {
	m.Logger.Info("renewal reminder email requested",
		"to", to, "name", fullName, "plan", plan, "amount", amount, "currency", currency, "renewal_date", renewalDate)
	return nil
}

func (m *LogMailer) SendSubscriptionEnded(_ context.Context, to, fullName, plan string) error {
	m.Logger.Info("subscription ended email requested", "to", to, "name", fullName, "plan", plan)
	return nil
}

func (m *LogMailer) StartWelcomeSequence(_ context.Context, to, fullName, companyName string, provider bool) error {
	m.Logger.Info("welcome workflow event tracked",
		"to", to, "name", fullName, "company", companyName, "provider", provider,
		"event", welcomeEvent(provider), "scheduled", "30 minutes")
	return nil
}

func (m *LogMailer) StartProviderOnboarding(_ context.Context, to, fullName, companyName string) error {
	m.Logger.Info("provider onboarding workflow event tracked",
		"to", to, "name", fullName, "company", companyName,
		"event", EventProviderOnboardingStarted, "reminders", "24h, 72h")
	return nil
}

func (m *LogMailer) CompleteProviderOnboarding(_ context.Context, to string) error {
	m.Logger.Info("provider onboarding completion tracked", "to", to, "event", EventProviderOnboardingComplete)
	return nil
}

// PlunkOptions configures the Plunk transactional mailer.
type PlunkOptions struct {
	SecretKey        string
	AppURL           string
	AuthFromEmail    string
	SupportFromEmail string
	WelcomeFromEmail string
}

type PlunkMailer struct {
	SecretKey        string
	AuthFromEmail    string
	SupportFromEmail string
	WelcomeFromEmail string
	AppURL           string
	APIURL           string
	TrackURL         string
	Client           *http.Client
	// Queue, when set, makes every direct send durable: the message is stored
	// in the email outbox and delivered by the background worker.
	Queue Outbox
}

func NewPlunk(opts PlunkOptions) *PlunkMailer {
	return &PlunkMailer{
		SecretKey:        opts.SecretKey,
		AuthFromEmail:    defaultString(opts.AuthFromEmail, AuthEmail),
		SupportFromEmail: defaultString(opts.SupportFromEmail, SupportEmail),
		WelcomeFromEmail: defaultString(opts.WelcomeFromEmail, WelcomeEmail),
		AppURL:           strings.TrimRight(opts.AppURL, "/"),
		APIURL:           "https://next-api.useplunk.com/v1/send",
		TrackURL:         "https://next-api.useplunk.com/v1/track",
		Client:           &http.Client{Timeout: 10 * time.Second},
	}
}

type outboundSender struct {
	Name    string
	Email   string
	ReplyTo string
}

func (m *PlunkMailer) SendVerification(ctx context.Context, to, token string) error {
	return m.send(ctx, to, EmailData{
		Link: m.AppURL + "/verify-email?token=" + token,
	}, "verify_email")
}

func (m *PlunkMailer) SendPasswordReset(ctx context.Context, to, token string) error {
	return m.send(ctx, to, EmailData{
		Link: m.AppURL + "/forgot-password?token=" + token,
	}, "password_reset")
}

func (m *PlunkMailer) SendInvitation(ctx context.Context, to, companyName, token string) error {
	return m.send(ctx, to, EmailData{
		CompanyName: companyName,
		Link:        m.AppURL + "/invitations/" + token,
	}, "invitation")
}

func (m *PlunkMailer) SendProviderApproved(ctx context.Context, to, fullName, companyName string) error {
	return m.send(ctx, to, EmailData{
		FullName:    fullName,
		FirstName:   FirstName(fullName),
		CompanyName: companyName,
		Link:        m.AppURL + "/dashboard/company",
	}, "provider_approved")
}

func (m *PlunkMailer) SendProviderSuspended(ctx context.Context, to, fullName, companyName string) error {
	return m.send(ctx, to, EmailData{
		FullName:    fullName,
		FirstName:   FirstName(fullName),
		CompanyName: companyName,
		Link:        m.AppURL + "/dashboard/company",
	}, "provider_suspended")
}

func (m *PlunkMailer) SendProviderReactivated(ctx context.Context, to, fullName, companyName string) error {
	return m.send(ctx, to, EmailData{
		FullName:    fullName,
		FirstName:   FirstName(fullName),
		CompanyName: companyName,
		Link:        m.AppURL + "/dashboard/company",
	}, "provider_reactivated")
}

func (m *PlunkMailer) SendDriverWelcome(ctx context.Context, to, fullName, companyName, portalURL string) error {
	return m.send(ctx, to, EmailData{
		FullName:    fullName,
		FirstName:   FirstName(fullName),
		CompanyName: companyName,
		Link:        portalURL,
	}, "driver_welcome")
}

func (m *PlunkMailer) SendBookingConfirmation(ctx context.Context, to string, email BookingEmail) error {
	amount := ""
	if email.PriceMinor > 0 {
		amount = FormatAmount(email.PriceMinor, email.Currency)
	}
	return m.send(ctx, to, EmailData{
		FullName:       email.FullName,
		FirstName:      FirstName(email.FullName),
		ProviderName:   email.ProviderName,
		TrackingCode:   email.TrackingCode,
		TrackingURL:    email.TrackingURL,
		PickupAddress:  email.PickupAddress,
		DropoffAddress: email.DropoffAddress,
		Amount:         amount,
	}, "booking_confirmation")
}

func (m *PlunkMailer) SendBookingRequestAlert(ctx context.Context, to string, email BookingRequestEmail) error {
	amount := ""
	if email.PriceMinor > 0 {
		amount = FormatAmount(email.PriceMinor, email.Currency)
	}
	return m.send(ctx, to, EmailData{
		CompanyName:    email.CompanyName,
		CustomerName:   email.CustomerName,
		CustomerPhone:  email.CustomerPhone,
		PickupAddress:  email.PickupAddress,
		DropoffAddress: email.DropoffAddress,
		PackageLabel:   packageLabel(email.PackageCategory),
		Weight:         formatWeight(email.WeightKg),
		Amount:         amount,
		TrackingCode:   email.TrackingCode,
		RequestsURL:    email.RequestsURL,
	}, "booking_request_received")
}

func (m *PlunkMailer) SendDeliveryUpdate(ctx context.Context, to string, email DeliveryEmail) error {
	label, body := deliveryStatusCopy(email.Status)
	return m.send(ctx, to, EmailData{
		FullName:       email.FullName,
		FirstName:      FirstName(email.FullName),
		ProviderName:   email.ProviderName,
		TrackingCode:   email.TrackingCode,
		TrackingURL:    email.TrackingURL,
		PickupAddress:  email.PickupAddress,
		DropoffAddress: email.DropoffAddress,
		StatusLabel:    label,
		StatusBody:     body,
	}, "delivery_update")
}

func (m *PlunkMailer) SendReviewRequest(ctx context.Context, to string, email ReviewEmail) error {
	return m.send(ctx, to, EmailData{
		FullName:     email.FullName,
		FirstName:    FirstName(email.FullName),
		ProviderName: email.ProviderName,
		TrackingCode: email.TrackingCode,
		ReviewURL:    email.ReviewURL,
	}, "review_request")
}

// StartWelcomeSequence tracks the account registration event in Plunk. The
// matching Plunk workflow waits 30 minutes and then sends the welcome template,
// so notification timing is owned by Plunk rather than the API.
func (m *PlunkMailer) SendSubscriptionConfirmed(ctx context.Context, to, fullName, plan, amount, currency, nextBilling string) error {
	return m.send(ctx, to, EmailData{
		FullName: fullName, FirstName: FirstName(fullName), PlanName: plan,
		Amount: FormatBillingAmount(amount, currency), BillingDate: nextBilling,
		Link: strings.TrimRight(m.AppURL, "/") + "/dashboard/billing",
	}, "subscription_confirmed")
}

func (m *PlunkMailer) SendPaymentFailed(ctx context.Context, to, fullName, plan, amount, currency, retryURL string) error {
	return m.send(ctx, to, EmailData{
		FullName: fullName, FirstName: FirstName(fullName), PlanName: plan,
		Amount: FormatBillingAmount(amount, currency), Link: retryURL,
	}, "payment_failed")
}

func (m *PlunkMailer) SendRenewalReminder(ctx context.Context, to, fullName, plan, amount, currency, renewalDate string) error {
	return m.send(ctx, to, EmailData{
		FullName: fullName, FirstName: FirstName(fullName), PlanName: plan,
		Amount: FormatBillingAmount(amount, currency), BillingDate: renewalDate,
		Link: strings.TrimRight(m.AppURL, "/") + "/dashboard/billing",
	}, "renewal_reminder")
}

func (m *PlunkMailer) SendSubscriptionEnded(ctx context.Context, to, fullName, plan string) error {
	return m.send(ctx, to, EmailData{
		FullName: fullName, FirstName: FirstName(fullName), PlanName: plan,
		Link: strings.TrimRight(m.AppURL, "/") + "/dashboard/billing",
	}, "subscription_ended")
}

// SendDeliveryAlert notifies a platform admin that failed sends crossed the
// alert threshold.
func (m *PlunkMailer) SendDeliveryAlert(ctx context.Context, to, fullName string, alert DeliveryAlert) error {
	window := alert.Window
	if window == "" {
		window = "hour"
	}
	return m.send(ctx, to, EmailData{
		FullName:       fullName,
		FirstName:      FirstName(fullName),
		Link:           strings.TrimRight(m.AppURL, "/") + "/admin/emails",
		FailureCount:   alert.Failures,
		AlertThreshold: alert.Threshold,
		QueueDepth:     alert.Pending,
		AlertWindow:    window,
	}, "delivery_alert")
}

func (m *PlunkMailer) StartWelcomeSequence(ctx context.Context, to, fullName, companyName string, provider bool) error {
	data := map[string]string{
		"fullName":    strings.TrimSpace(fullName),
		"firstName":   FirstName(fullName),
		"companyName": strings.TrimSpace(companyName),
	}
	return m.track(ctx, welcomeEvent(provider), to, data)
}

// StartProviderOnboarding starts the Plunk reminder workflow. The contact is
// tagged incomplete so the workflow can exit before the first reminder when the
// provider finishes onboarding early.
func (m *PlunkMailer) StartProviderOnboarding(ctx context.Context, to, fullName, companyName string) error {
	return m.track(ctx, EventProviderOnboardingStarted, to, map[string]string{
		"fullName":         strings.TrimSpace(fullName),
		"firstName":        FirstName(fullName),
		"companyName":      strings.TrimSpace(companyName),
		"onboardingStatus": "incomplete",
	})
}

// CompleteProviderOnboarding marks the contact complete and signals the
// workflow's wait step, which ends the reminder sequence.
func (m *PlunkMailer) CompleteProviderOnboarding(ctx context.Context, to string) error {
	return m.track(ctx, EventProviderOnboardingComplete, to, map[string]string{
		"onboardingStatus": "complete",
	})
}

func (m *PlunkMailer) send(ctx context.Context, to string, data EmailData, key string) error {
	message, err := m.Prepare(to, data, key)
	if err != nil {
		return err
	}
	if m.Queue != nil {
		return m.Queue.Enqueue(ctx, message)
	}
	_, err = m.Deliver(ctx, message, "")
	return err
}

// Prepare renders a template into a queueable message.
func (m *PlunkMailer) Prepare(to string, data EmailData, key string) (Outbound, error) {
	data.AppURL = m.AppURL
	data.LogoURL = m.AppURL + "/brand/logo-white.png"
	subject, body, err := RenderEmail(key, data)
	if err != nil {
		return Outbound{}, err
	}

	def, ok := emailDefinitions[key]
	if !ok {
		return Outbound{}, fmt.Errorf("unknown email template %q", key)
	}
	sender := m.senderFor(def.sender)
	return Outbound{
		Kind:      key,
		To:        to,
		Subject:   subject,
		Body:      body,
		FromName:  sender.Name,
		FromEmail: sender.Email,
		ReplyTo:   sender.ReplyTo,
	}, nil
}

// Deliver sends a rendered message to Plunk and returns the Plunk email record
// id used to correlate webhook events. A reused Idempotency-Key is reported as
// ErrDuplicateSend so the caller can mark the job as sent without resending.
func (m *PlunkMailer) Deliver(ctx context.Context, message Outbound, idempotencyKey string) (string, error) {
	payload := struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		Body    string `json:"body"`
		From    struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"from"`
		ReplyTo string `json:"replyTo,omitempty"`
	}{
		To:      message.To,
		Subject: message.Subject,
		Body:    message.Body,
		ReplyTo: message.ReplyTo,
	}
	payload.From.Name = message.FromName
	payload.From.Email = message.FromEmail

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.apiURL(), bytes.NewReader(encoded))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+m.SecretKey)
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := m.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("plunk send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusConflict {
		return "", ErrDuplicateSend
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("plunk send: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var decoded struct {
		Data struct {
			Emails []struct {
				ID    string `json:"id"`
				Email string `json:"email"`
			} `json:"emails"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return "", nil
	}
	if len(decoded.Data.Emails) == 0 {
		return "", nil
	}
	if decoded.Data.Emails[0].Email != "" {
		return decoded.Data.Emails[0].Email, nil
	}
	return decoded.Data.Emails[0].ID, nil
}

func (m *PlunkMailer) track(ctx context.Context, event, email string, data map[string]string) error {
	payload := struct {
		Email string            `json:"email"`
		Event string            `json:"event"`
		Data  map[string]string `json:"data"`
	}{
		Email: email,
		Event: event,
		Data:  data,
	}
	return m.post(ctx, m.trackURL(), payload)
}

func (m *PlunkMailer) post(ctx context.Context, url string, payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.SecretKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.client().Do(req)
	if err != nil {
		return fmt.Errorf("plunk request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("plunk request: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

func (m *PlunkMailer) senderFor(kind senderKind) outboundSender {
	switch kind {
	case senderWelcome:
		email := defaultString(m.WelcomeFromEmail, WelcomeEmail)
		return outboundSender{Name: WelcomeSenderName, Email: email, ReplyTo: email}
	case senderSupport:
		email := defaultString(m.SupportFromEmail, SupportEmail)
		return outboundSender{Name: SupportSenderName, Email: email, ReplyTo: email}
	default:
		return outboundSender{
			Name:    AuthSenderName,
			Email:   defaultString(m.AuthFromEmail, AuthEmail),
			ReplyTo: defaultString(m.SupportFromEmail, SupportEmail),
		}
	}
}

func (m *PlunkMailer) apiURL() string {
	if m.APIURL != "" {
		return m.APIURL
	}
	return "https://next-api.useplunk.com/v1/send"
}

func (m *PlunkMailer) trackURL() string {
	if m.TrackURL != "" {
		return m.TrackURL
	}
	return "https://next-api.useplunk.com/v1/track"
}

func (m *PlunkMailer) client() *http.Client {
	if m.Client != nil {
		return m.Client
	}
	return http.DefaultClient
}

func welcomeEvent(provider bool) string {
	if provider {
		return EventProviderRegistered
	}
	return EventCustomerRegistered
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

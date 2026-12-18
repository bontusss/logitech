package mailer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type sentMessage struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	From    struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"from"`
	ReplyTo string `json:"replyTo"`
}

func TestPlunkMailerUsesBrandedTemplatesAndCategorySenders(t *testing.T) {
	var sent []sentMessage
	var tracked []struct {
		Email string            `json:"email"`
		Event string            `json:"event"`
		Data  map[string]string `json:"data"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/v1/send":
			var message sentMessage
			require.NoError(t, json.NewDecoder(r.Body).Decode(&message))
			sent = append(sent, message)
		case "/v1/track":
			var event struct {
				Email string            `json:"email"`
				Event string            `json:"event"`
				Data  map[string]string `json:"data"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&event))
			tracked = append(tracked, event)
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.APIURL = server.URL + "/v1/send"
	plunk.TrackURL = server.URL + "/v1/track"
	plunk.Client = server.Client()
	ctx := context.Background()

	require.NoError(t, plunk.SendVerification(ctx, "person@example.com", "verify-token"))
	require.NoError(t, plunk.SendPasswordReset(ctx, "person@example.com", "reset-token"))
	require.NoError(t, plunk.SendInvitation(ctx, "person@example.com", "Aba Freight", "invite-token"))
	require.NoError(t, plunk.SendProviderApproved(ctx, "person@example.com", "Ada Obi", "Aba Freight"))
	require.NoError(t, plunk.SendFoundingPartnerApproved(ctx, "person@example.com", "Ada Obi", "Aba Freight", "2.5%", "12 months, from 1 January 2026 to 1 January 2027"))
	require.NoError(t, plunk.SendProviderSuspended(ctx, "person@example.com", "Ada Obi", "Aba Freight"))
	require.NoError(t, plunk.SendProviderReactivated(ctx, "person@example.com", "Ada Obi", "Aba Freight"))
	require.NoError(t, plunk.SendDriverWelcome(ctx, "driver@example.com", "David Driver", "Aba Freight", "https://bol.example/rider/private-token"))
	require.NoError(t, plunk.SendBookingConfirmation(ctx, "customer@example.com", BookingEmail{
		FullName: "Ada Obi", ProviderName: "Aba Freight",
		TrackingCode: "TRK-ABC123", TrackingURL: "https://bol.example/track/TRK-ABC123",
		PickupAddress: "Lagos", DropoffAddress: "Abuja", PriceMinor: 1500000, Currency: "NGN",
	}))
	require.NoError(t, plunk.SendDeliveryUpdate(ctx, "customer@example.com", DeliveryEmail{
		FullName: "Ada Obi", ProviderName: "Aba Freight",
		TrackingCode: "TRK-ABC123", TrackingURL: "https://bol.example/track/TRK-ABC123",
		Status: "in_transit", PickupAddress: "Lagos", DropoffAddress: "Abuja",
	}))
	require.NoError(t, plunk.SendReviewRequest(ctx, "customer@example.com", ReviewEmail{
		FullName: "Ada Obi", ProviderName: "Aba Freight",
		TrackingCode: "TRK-ABC123", ReviewURL: "https://bol.example/book/aba-freight",
	}))
	require.NoError(t, plunk.SendBookingRequestAlert(ctx, "provider@example.com", BookingRequestEmail{
		CompanyName: "Aba Freight", CustomerName: "Ada Obi", CustomerPhone: "+2348000000000",
		PickupAddress: "Lagos", DropoffAddress: "Abuja", PackageCategory: "electronics",
		WeightKg: 2.5, PriceMinor: 1500000, Currency: "NGN",
		TrackingCode: "TRK-ABC123", RequestsURL: "https://bol.example/dashboard/requests",
	}))
	require.NoError(t, plunk.StartWelcomeSequence(ctx, "person@example.com", "Ada Obi", "Aba Freight", false))
	require.NoError(t, plunk.StartWelcomeSequence(ctx, "person@example.com", "Ada Obi", "Aba Freight", true))
	require.NoError(t, plunk.StartProviderOnboarding(ctx, "person@example.com", "Ada Obi", "Aba Freight"))
	require.NoError(t, plunk.CompleteProviderOnboarding(ctx, "person@example.com"))

	require.Len(t, sent, 12)
	for _, message := range sent {
		require.Contains(t, message.Body, BrandNavy)
		require.Contains(t, message.Body, BrandOrange)
		require.Contains(t, message.Body, "https://bol.example/brand/logo-white.png")
		require.NotEmpty(t, message.ReplyTo)
	}

	bySubject := map[string]sentMessage{}
	for _, message := range sent {
		bySubject[message.Subject] = message
	}

	verify := bySubject["Confirm your BOL email address"]
	require.Equal(t, AuthEmail, verify.From.Email)
	require.Equal(t, AuthSenderName, verify.From.Name)
	require.Contains(t, verify.Body, "https://bol.example/verify-email?token=verify-token")

	reset := bySubject["Reset your BOL password"]
	require.Equal(t, AuthEmail, reset.From.Email)

	invite := bySubject["You are invited to join Aba Freight on BOL"]
	require.Equal(t, SupportEmail, invite.From.Email)
	require.Equal(t, SupportSenderName, invite.From.Name)
	require.Equal(t, SupportEmail, invite.ReplyTo)

	approved := bySubject["Aba Freight is approved on BOL"]
	require.Equal(t, SupportEmail, approved.From.Email)

	founding := bySubject["Welcome to the BOL founding partners, Aba Freight"]
	require.Equal(t, SupportEmail, founding.From.Email)
	require.Contains(t, founding.Body, "Thank you for trusting us")
	require.Contains(t, founding.Body, "2.5%")
	require.Contains(t, founding.Body, "12 months, from 1 January 2026 to 1 January 2027")
	require.Contains(t, founding.Body, "standard platform commission")

	suspended := bySubject["Aba Freight has been suspended on BOL"]
	require.Equal(t, SupportEmail, suspended.From.Email)
	require.Contains(t, suspended.Body, "Marketplace operations are paused")
	require.Contains(t, suspended.Body, "https://bol.example/dashboard/company")
	require.Contains(t, suspended.Body, SupportEmail)

	reactivated := bySubject["Aba Freight is active on BOL again"]
	require.Equal(t, SupportEmail, reactivated.From.Email)
	require.Contains(t, reactivated.Body, "has been reactivated on BOL")
	require.Contains(t, reactivated.Body, "https://bol.example/dashboard/company")

	driver := bySubject["Welcome to Aba Freight — your driver portal is ready"]
	require.Equal(t, SupportEmail, driver.From.Email)
	require.Contains(t, driver.Body, "https://bol.example/rider/private-token")
	require.Contains(t, driver.Body, "only requested while you have an active assignment")

	confirmation := bySubject["Booking received — TRK-ABC123"]
	require.Equal(t, SupportEmail, confirmation.From.Email)
	require.Contains(t, confirmation.Body, "Aba Freight")
	require.Contains(t, confirmation.Body, "₦15,000.00")
	require.Contains(t, confirmation.Body, "https://bol.example/track/TRK-ABC123")
	require.Contains(t, confirmation.Body, "TRK-ABC123")

	update := bySubject["Your package is in transit — TRK-ABC123"]
	require.Equal(t, SupportEmail, update.From.Email)
	require.Contains(t, update.Body, "Your package is moving")
	require.Contains(t, update.Body, "Lagos")
	require.Contains(t, update.Body, "https://bol.example/track/TRK-ABC123")

	review := bySubject["How was your delivery with Aba Freight?"]
	require.Equal(t, SupportEmail, review.From.Email)
	require.Contains(t, review.Body, "has been delivered")
	require.Contains(t, review.Body, "https://bol.example/book/aba-freight")
	require.Contains(t, review.Body, "Leave a review")

	alert := bySubject["New booking request — TRK-ABC123"]
	require.Equal(t, SupportEmail, alert.From.Email)
	require.Contains(t, alert.Body, "Hi Aba Freight team,")
	require.Contains(t, alert.Body, "Ada Obi")
	require.Contains(t, alert.Body, "Electronics · 2.5 kg")
	require.Contains(t, alert.Body, "₦15,000.00")
	require.Contains(t, alert.Body, "https://bol.example/dashboard/requests")

	require.Len(t, tracked, 4)
	require.Equal(t, EventCustomerRegistered, tracked[0].Event)
	require.Equal(t, EventProviderRegistered, tracked[1].Event)
	require.Equal(t, "Ada", tracked[0].Data["firstName"])
	require.Equal(t, "Aba Freight", tracked[1].Data["companyName"])

	require.Equal(t, EventProviderOnboardingStarted, tracked[2].Event)
	require.Equal(t, "incomplete", tracked[2].Data["onboardingStatus"])
	require.Equal(t, "Aba Freight", tracked[2].Data["companyName"])
	require.Equal(t, "Ada", tracked[2].Data["firstName"])

	require.Equal(t, EventProviderOnboardingComplete, tracked[3].Event)
	require.Equal(t, "complete", tracked[3].Data["onboardingStatus"])
}

func TestWelcomeTemplateUsesPlunkPlaceholders(t *testing.T) {
	subject, body, err := RenderEmail("welcome_provider", WorkflowEmailData("https://bolapp.ng/", WelcomeEmailLink("https://bolapp.ng/", true)))
	require.NoError(t, err)
	require.Equal(t, "Welcome to BOL — grow your logistics business", subject)
	require.Contains(t, body, "Hi {{firstName}},")
	require.Contains(t, body, "{{companyName}}")
	require.Contains(t, body, "https://bolapp.ng/onboarding")
	require.Contains(t, body, "https://bolapp.ng/brand/logo-white.png")
	require.Contains(t, body, BrandNavy)
	require.Contains(t, body, BrandOrange)
	require.False(t, strings.Contains(body, "{{.FullName}}"))
}

func TestOnboardingReminderTemplatesUsePlunkPlaceholders(t *testing.T) {
	for _, key := range []string{"provider_onboarding_1", "provider_onboarding_2"} {
		_, body, err := RenderEmail(key, WorkflowEmailData("https://bolapp.ng", "https://bolapp.ng/onboarding"))
		require.NoError(t, err)
		require.Contains(t, body, "Hi {{firstName}},")
		require.Contains(t, body, "{{companyName}}")
		require.Contains(t, body, "https://bolapp.ng/onboarding")
		require.Contains(t, body, BrandOrange)
	}
}

type capturingOutbox struct {
	messages []Outbound
}

func (c *capturingOutbox) Enqueue(_ context.Context, message Outbound) error {
	c.messages = append(c.messages, message)
	return nil
}

func TestPlunkMailerQueuesRenderedMessages(t *testing.T) {
	outbox := &capturingOutbox{}
	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.Queue = outbox
	// Any HTTP attempt would fail: queueing must not call Plunk.
	plunk.APIURL = "http://127.0.0.1:1/v1/send"

	require.NoError(t, plunk.SendVerification(context.Background(), "person@example.com", "verify-token"))
	require.Len(t, outbox.messages, 1)
	message := outbox.messages[0]
	require.Equal(t, "verify_email", message.Kind)
	require.Equal(t, "person@example.com", message.To)
	require.Equal(t, AuthEmail, message.FromEmail)
	require.Contains(t, message.Body, "https://bol.example/verify-email?token=verify-token")
	require.Contains(t, message.Body, BrandNavy)
}

func TestPlunkMailerQueuesDeliveryAlert(t *testing.T) {
	outbox := &capturingOutbox{}
	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.Queue = outbox

	require.NoError(t, plunk.SendDeliveryAlert(context.Background(), "admin@example.com", "Ada Admin", DeliveryAlert{
		Failures: 7, Threshold: 5, Pending: 3, Window: "hour",
	}))
	require.Len(t, outbox.messages, 1)
	message := outbox.messages[0]
	require.Equal(t, "delivery_alert", message.Kind)
	require.Equal(t, "admin@example.com", message.To)
	require.Contains(t, message.Subject, "Email delivery failures")
	require.Contains(t, message.Body, "7 transactional emails failed")
	require.Contains(t, message.Body, "https://bol.example/admin/emails")
}

func TestPlunkMailerQueuesCompanyReviewRequest(t *testing.T) {
	outbox := &capturingOutbox{}
	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.Queue = outbox

	require.NoError(t, plunk.SendCompanyReviewRequest(context.Background(), CompanyReviewEmail{
		CompanyName: "Aba Freight", OwnerName: "Ada Obi", OwnerEmail: "ada@example.com",
		BusinessEmail: "hello@abafreight.example", Phone: "+2348000000000",
		City: "Aba", State: "Abia", Address: "12 Market Road", CacBusinessName: "Aba Freight Ltd",
		ReviewURL: "https://bol.example/admin/businesses",
	}))
	require.Len(t, outbox.messages, 1)
	message := outbox.messages[0]
	require.Equal(t, "company_review_requested", message.Kind)
	require.Equal(t, AdminReviewEmail, message.To)
	require.Contains(t, message.Subject, "Aba Freight")
	require.Contains(t, message.Body, "ada@example.com")
	require.Contains(t, message.Body, "Aba Freight Ltd")
	require.Contains(t, message.Body, "https://bol.example/admin/businesses")
}

func TestPlunkMailerDeliverSendsIdempotencyKey(t *testing.T) {
	var gotKey string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"emails":[{"id":"internal","email":"plunk-email-id","status":"queued"}]}}`))
	}))
	defer server.Close()

	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.APIURL = server.URL + "/v1/send"
	plunk.Client = server.Client()

	id, err := plunk.Deliver(context.Background(), Outbound{
		Kind:      "verify_email",
		To:        "person@example.com",
		Subject:   "Confirm your BOL email address",
		Body:      "<p>Hello</p>",
		FromName:  AuthSenderName,
		FromEmail: AuthEmail,
	}, "job-key-123")
	require.NoError(t, err)
	require.Equal(t, "job-key-123", gotKey)
	require.Equal(t, "plunk-email-id", id)
}

func TestPlunkMailerDeliverTreatsDuplicateAsAccepted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	defer server.Close()

	plunk := NewPlunk(PlunkOptions{SecretKey: "secret", AppURL: "https://bol.example"})
	plunk.APIURL = server.URL + "/v1/send"
	plunk.Client = server.Client()

	_, err := plunk.Deliver(context.Background(), Outbound{To: "person@example.com"}, "job-key-123")
	require.ErrorIs(t, err, ErrDuplicateSend)
}

func TestFormatAmount(t *testing.T) {
	require.Equal(t, "₦15,000.00", FormatAmount(1500000, "NGN"))
	require.Equal(t, "₦950.50", FormatAmount(95050, "NGN"))
	require.Equal(t, "$1,234.00", FormatAmount(123400, "usd"))
	require.Equal(t, "XAF 1,000.00", FormatAmount(100000, "XAF"))
}

func TestFirstName(t *testing.T) {
	require.Equal(t, "Ada", FirstName("  Ada Obi "))
	require.Equal(t, "", FirstName("  "))
}

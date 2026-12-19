package mailer

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"strconv"
	"strings"
	texttemplate "text/template"
	"time"
)

// Brand palette, mirrored from frontend/app/assets/css/main.css so every
// transactional email matches the product.
const (
	BrandNavy    = "#0b1f44"
	BrandOrange  = "#ff7a00"
	BrandCanvas  = "#f5f7fa"
	SupportEmail = "support@bolapp.ng"
	AuthEmail    = "noreply@bolapp.ng"
	WelcomeEmail = "nnana@bolapp.ng"
	// AdminReviewEmail receives new-provider review requests.
	AdminReviewEmail = "bolapp.admin@gmail.com"

	AuthSenderName    = "BOL"
	SupportSenderName = "BOL Support"
	WelcomeSenderName = "Nnana from BOL"

	// EventCustomerRegistered and EventProviderRegistered are tracked in Plunk
	// and start the welcome workflows (delay 30 minutes, then send).
	EventCustomerRegistered = "bol_customer_registered"
	EventProviderRegistered = "bol_provider_registered"

	// EventProviderOnboardingStarted starts the reminder workflow; completing
	// onboarding tracks EventProviderOnboardingComplete, which ends its wait.
	EventProviderOnboardingStarted  = "bol_provider_onboarding_started"
	EventProviderOnboardingComplete = "bol_provider_onboarding_complete"
)

//go:embed templates/*.html
var templateFiles embed.FS

var emailTemplates = htmltemplate.Must(htmltemplate.New("bol-email").ParseFS(templateFiles, "templates/*.html"))

type senderKind int

const (
	senderAuth senderKind = iota
	senderSupport
	senderWelcome
)

type emailDefinition struct {
	subject   string
	preheader string
	body      string
	sender    senderKind
}

var emailDefinitions = map[string]emailDefinition{
	"verify_email": {
		subject:   "Confirm your BOL email address",
		preheader: "One click to activate your BOL account.",
		body:      "verify_email",
		sender:    senderAuth,
	},
	"login_code": {
		subject:   "{{.Code}} is your BOL sign-in code",
		preheader: "Use this code to finish signing in. It expires shortly.",
		body:      "login_code",
		sender:    senderAuth,
	},
	"password_reset": {
		subject:   "Reset your BOL password",
		preheader: "Choose a new password for your BOL account.",
		body:      "password_reset",
		sender:    senderAuth,
	},
	"invitation": {
		subject:   "You are invited to join {{.CompanyName}} on BOL",
		preheader: "Your team is waiting for you on BOL.",
		body:      "invitation",
		sender:    senderSupport,
	},
	"admin_invitation": {
		subject:   "You are invited to the BOL admin dashboard",
		preheader: "Set your password and sign in to platform administration.",
		body:      "admin_invitation",
		sender:    senderSupport,
	},
	"welcome_customer": {
		subject:   "Welcome to BOL — shipping made simpler",
		preheader: "A quick hello from Nnana, and a few ways to get started.",
		body:      "welcome_customer",
		sender:    senderWelcome,
	},
	"welcome_provider": {
		subject:   "Welcome to BOL — grow your logistics business",
		preheader: "Your provider account is ready. Here is what to do next.",
		body:      "welcome_provider",
		sender:    senderWelcome,
	},
	"provider_onboarding_1": {
		subject:   "Your BOL provider profile is waiting",
		preheader: "Finish onboarding so shippers can find your services.",
		body:      "provider_onboarding_1",
		sender:    senderSupport,
	},
	"provider_onboarding_2": {
		subject:   "Need a hand finishing your BOL provider profile?",
		preheader: "Pick up where you left off whenever you are ready.",
		body:      "provider_onboarding_2",
		sender:    senderSupport,
	},
	"provider_approved": {
		subject:   "{{.CompanyName}} is approved on BOL",
		preheader: "Your company is live on the BOL marketplace.",
		body:      "provider_approved",
		sender:    senderSupport,
	},
	"founding_partner_approved": {
		subject:   "Welcome to the BOL founding partners, {{.CompanyName}}",
		preheader: "Thank you for trusting us and building with us. Here are your founding partner terms.",
		body:      "founding_partner_approved",
		sender:    senderSupport,
	},
	"provider_suspended": {
		subject:   "{{.CompanyName}} has been suspended on BOL",
		preheader: "Marketplace operations are paused while the suspension is in place.",
		body:      "provider_suspended",
		sender:    senderSupport,
	},
	"provider_reactivated": {
		subject:   "{{.CompanyName}} is active on BOL again",
		preheader: "Your team can use the marketplace again.",
		body:      "provider_reactivated",
		sender:    senderSupport,
	},
	"driver_welcome": {
		subject:   "Welcome to {{.CompanyName}} — your driver portal is ready",
		preheader: "Your delivery assignments live in one private portal.",
		body:      "driver_welcome",
		sender:    senderSupport,
	},
	"booking_confirmation": {
		subject:   "Booking received — {{.TrackingCode}}",
		preheader: "{{.ProviderName}} has your booking request.",
		body:      "booking_confirmation",
		sender:    senderSupport,
	},
	"delivery_update": {
		subject:   "{{.StatusLabel}} — {{.TrackingCode}}",
		preheader: "{{.StatusLabel}} for your delivery with {{.ProviderName}}.",
		body:      "delivery_update",
		sender:    senderSupport,
	},
	"review_request": {
		subject:   "How was your delivery with {{.ProviderName}}?",
		preheader: "Your package was delivered. Tell us how it went.",
		body:      "review_request",
		sender:    senderSupport,
	},
	"booking_request_received": {
		subject:   "New booking request — {{.TrackingCode}}",
		preheader: "{{.CustomerName}} is waiting for your response.",
		body:      "booking_request_received",
		sender:    senderSupport,
	},
	"company_review_requested": {
		subject:   "Provider ready for review — {{.CompanyName}}",
		preheader: "{{.CompanyName}} completed onboarding and is waiting for verification.",
		body:      "company_review_requested",
		sender:    senderSupport,
	},
	"delivery_alert": {
		subject:   "Email delivery failures need attention",
		preheader: "{{.FailureCount}} emails failed in the last {{.AlertWindow}}.",
		body:      "delivery_alert",
		sender:    senderSupport,
	},
}

// EmailData is the rendering context for a template. Empty optional values are
// filled in by RenderEmail.
type EmailData struct {
	FirstName       string
	FullName        string
	CompanyName     string
	Link            string
	AppURL          string
	LogoURL         string
	SupportEmail    string
	Year            int
	Subject         string
	Preheader       string
	Content         htmltemplate.HTML
	ProviderName    string
	TrackingCode    string
	TrackingURL     string
	ReviewURL       string
	PickupAddress   string
	DropoffAddress  string
	Amount          string
	StatusLabel     string
	StatusBody      string
	OwnerName       string
	OwnerEmail      string
	BusinessEmail   string
	Phone           string
	City            string
	State           string
	Address         string
	CacBusinessName string
	CustomerName    string
	CustomerPhone   string
	PackageLabel    string
	Weight          string
	RequestsURL     string
	Code            string
	Expires         string
	FailureCount    int
	Role            string
	CommissionRate  string
	FoundingPeriod  string
	AlertThreshold  int
	QueueDepth      int
	AlertWindow     string
}

// BookingEmail describes a confirmation sent when a customer booking is
// received or linked to an account.
type BookingEmail struct {
	FullName       string
	ProviderName   string
	TrackingCode   string
	TrackingURL    string
	PickupAddress  string
	DropoffAddress string
	PriceMinor     int64
	Currency       string
}

// DeliveryEmail describes a delivery status notification.
type DeliveryEmail struct {
	FullName       string
	ProviderName   string
	TrackingCode   string
	TrackingURL    string
	Status         string
	PickupAddress  string
	DropoffAddress string
	Note           string
}

// ReviewEmail describes the review request sent after a delivery completes.
type ReviewEmail struct {
	FullName     string
	ProviderName string
	TrackingCode string
	ReviewURL    string
}

// CompanyReviewEmail describes the alert sent to the platform team when a
// provider completes onboarding and is ready for review.
type CompanyReviewEmail struct {
	CompanyName     string
	OwnerName       string
	OwnerEmail      string
	BusinessEmail   string
	Phone           string
	City            string
	State           string
	Address         string
	CacBusinessName string
	ReviewURL       string
}

// BookingRequestEmail describes the alert sent to a provider when a new booking
// request arrives.
type BookingRequestEmail struct {
	CompanyName     string
	CustomerName    string
	CustomerPhone   string
	PickupAddress   string
	DropoffAddress  string
	PackageCategory string
	WeightKg        float64
	PriceMinor      int64
	Currency        string
	TrackingCode    string
	RequestsURL     string
}

// NewEmailData returns the shared brand context for a template.
func NewEmailData(appURL string) EmailData {
	appURL = strings.TrimRight(strings.TrimSpace(appURL), "/")
	return EmailData{
		AppURL:       appURL,
		LogoURL:      appURL + "/brand/logo-white.png",
		SupportEmail: SupportEmail,
		Year:         time.Now().Year(),
	}
}

// WorkflowEmailData renders a template with Plunk placeholders for fields that
// are filled from contact data at send time. Used when provisioning Plunk
// templates for workflows.
func WorkflowEmailData(appURL, link string) EmailData {
	data := NewEmailData(appURL)
	data.FirstName = "{{firstName}}"
	data.FullName = "{{fullName}}"
	data.CompanyName = "{{companyName}}"
	data.Link = link
	return data
}

// RenderEmail renders a template by key and returns the subject and full HTML
// body.
func RenderEmail(key string, data EmailData) (string, string, error) {
	def, ok := emailDefinitions[key]
	if !ok {
		return "", "", fmt.Errorf("unknown email template %q", key)
	}
	if data.LogoURL == "" {
		data.LogoURL = strings.TrimRight(data.AppURL, "/") + "/brand/logo-white.png"
	}
	if data.SupportEmail == "" {
		data.SupportEmail = SupportEmail
	}
	if data.Year == 0 {
		data.Year = time.Now().Year()
	}
	if data.FirstName == "" && data.FullName != "" {
		data.FirstName = FirstName(data.FullName)
	}

	subject, err := renderText(def.subject, data)
	if err != nil {
		return "", "", fmt.Errorf("render %s subject: %w", key, err)
	}
	preheader, err := renderText(def.preheader, data)
	if err != nil {
		return "", "", fmt.Errorf("render %s preheader: %w", key, err)
	}
	data.Subject = subject
	data.Preheader = preheader

	var content bytes.Buffer
	if err := emailTemplates.ExecuteTemplate(&content, def.body, data); err != nil {
		return "", "", fmt.Errorf("render %s body: %w", key, err)
	}
	data.Content = htmltemplate.HTML(content.String())

	var out bytes.Buffer
	if err := emailTemplates.ExecuteTemplate(&out, "layout", data); err != nil {
		return "", "", fmt.Errorf("render %s layout: %w", key, err)
	}
	return subject, out.String(), nil
}

// WelcomeEmailKey returns the template key for a new account.
func WelcomeEmailKey(provider bool) string {
	if provider {
		return "welcome_provider"
	}
	return "welcome_customer"
}

// WelcomeEmailLink returns the call-to-action target used in the welcome email.
func WelcomeEmailLink(appURL string, provider bool) string {
	appURL = strings.TrimRight(strings.TrimSpace(appURL), "/")
	if provider {
		return appURL + "/onboarding"
	}
	return appURL + "/dashboard"
}

// FormatAmount renders minor currency units for display, for example
// 1500000 NGN becomes ₦15,000.00.
func FormatAmount(minor int64, currency string) string {
	symbol, ok := map[string]string{
		"NGN": "₦",
		"USD": "$",
		"GBP": "£",
		"EUR": "€",
	}[strings.ToUpper(strings.TrimSpace(currency))]
	if !ok {
		symbol = strings.ToUpper(strings.TrimSpace(currency))
		if symbol != "" {
			symbol += " "
		}
	}

	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	units := strconv.FormatInt(minor/100, 10)
	grouped := units
	if len(units) > 3 {
		var b strings.Builder
		lead := len(units) % 3
		if lead > 0 {
			b.WriteString(units[:lead])
		}
		for i := lead; i < len(units); i += 3 {
			if b.Len() > 0 {
				b.WriteString(",")
			}
			b.WriteString(units[i : i+3])
		}
		grouped = b.String()
	}
	return fmt.Sprintf("%s%s%s.%02d", sign, symbol, grouped, minor%100)
}

// packageLabel renders an item category for email copy.
func packageLabel(category string) string {
	switch category {
	case "cloth":
		return "Clothing"
	case "electronics":
		return "Electronics"
	case "document":
		return "Document"
	case "food":
		return "Food"
	case "jewelry":
		return "Jewelry"
	default:
		return "Other"
	}
}

func formatWeight(kg float64) string {
	if kg <= 0 {
		return ""
	}
	return strconv.FormatFloat(kg, 'f', -1, 64) + " kg"
}

// deliveryStatusCopy returns the headline and supporting sentence for a
// delivery status.
func deliveryStatusCopy(status string) (string, string) {
	switch status {
	case "assigned":
		return "A driver is assigned", "Your provider has assigned a driver to this delivery. Pickup is the next step."
	case "picked_up":
		return "Your package was picked up", "The driver has collected your package and it is on its way."
	case "in_transit":
		return "Your package is in transit", "Your package is moving. Use the tracking link for the latest progress."
	case "out_for_delivery":
		return "Out for delivery", "The rider is on the way with your package. Have your delivery code ready."
	case "accepted", "awaiting_payment":
		return "Payment is due", "Your provider accepted the booking. Pay the final price to confirm it."
	case "revised_price":
		return "A revised price was proposed", "Review the new price and accept or reject it before it expires."
	case "revised_accepted":
		return "Revised price accepted", "Payment is now due for your booking."
	case "payment_confirmed":
		return "Payment confirmed", "Your booking is confirmed. Keep your delivery code safe for handover."
	case "payment_failed":
		return "Payment failed", "No money was taken. You can try paying again from your shipment."
	case "expired":
		return "Booking expired", "The booking window closed before it was completed."
	case "refunded":
		return "Refund issued", "Your payment was refunded to the original payment method."
	case "delivery_failed":
		return "Delivery attempt failed", "The provider could not complete this delivery. They may try again or contact you."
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
		return "Your delivery was updated", "Track the latest progress using the tracking link below."
	}
}

// FirstName returns the first word of a full name, or an empty string.
func FirstName(fullName string) string {
	fields := strings.Fields(fullName)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func renderText(source string, data EmailData) (string, error) {
	tmpl, err := texttemplate.New("text").Parse(source)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Package turnstile verifies Cloudflare Turnstile tokens server-side. It is the
// only place that talks to Siteverify; browsers never do.
package turnstile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// Action constants must match the data-action used by the widget.
	ActionLogin              = "login"
	ActionRegisterCustomer   = "register_customer"
	ActionRegisterCompany    = "register_company"
	ActionForgotPassword     = "forgot_password"
	ActionPublicBooking      = "public_booking"
	ActionPublicReview       = "public_review"
	ActionPartnershipEnquiry = "partnership_enquiry"

	siteverifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	maxTokenBytes = 2048
)

var (
	ErrTokenMissing  = errors.New("turnstile: token missing")
	ErrRejected      = errors.New("turnstile: verification rejected")
	ErrUnavailable   = errors.New("turnstile: verification unavailable")
	ErrMisconfigured = errors.New("turnstile: no allowed hostnames configured")
)

// Verifier validates tokens with Cloudflare. A zero Secret disables checking,
// which is how local development and tests run without Turnstile keys.
type Verifier struct {
	secret    string
	hostnames map[string]struct{}
	client    *http.Client
	endpoint  string
}

func New(secret string, hostnames []string) *Verifier {
	allowed := make(map[string]struct{}, len(hostnames))
	for _, hostname := range hostnames {
		normalized := normalizeHostname(hostname)
		if normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}
	return &Verifier{
		secret:    strings.TrimSpace(secret),
		hostnames: allowed,
		client:    &http.Client{Timeout: 10 * time.Second},
		endpoint:  siteverifyURL,
	}
}

func (v *Verifier) Enabled() bool {
	return v != nil && v.secret != ""
}

type siteverifyResponse struct {
	Success    bool     `json:"success"`
	Hostname   string   `json:"hostname"`
	Action     string   `json:"action"`
	ErrorCodes []string `json:"error-codes"`
}

// Verify redeems a token exactly once. It returns nil when Turnstile is not
// configured, so callers can gate unconditionally.
func (v *Verifier) Verify(ctx context.Context, token, remoteIP, action string) error {
	if !v.Enabled() {
		return nil
	}
	if len(v.hostnames) == 0 {
		return ErrMisconfigured
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrTokenMissing
	}
	if len(token) > maxTokenBytes {
		return fmt.Errorf("%w: token too long", ErrRejected)
	}

	form := url.Values{
		"secret":   {v.secret},
		"response": {token},
	}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: siteverify status %d", ErrUnavailable, resp.StatusCode)
	}

	var result siteverifyResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("%w: invalid siteverify response", ErrUnavailable)
	}
	if !result.Success {
		return fmt.Errorf("%w: %s", ErrRejected, strings.Join(result.ErrorCodes, ","))
	}
	if result.Action != action {
		return fmt.Errorf("%w: action %q", ErrRejected, result.Action)
	}
	if !v.hostnameAllowed(result.Hostname) {
		return fmt.Errorf("%w: hostname %q", ErrRejected, result.Hostname)
	}
	return nil
}

func (v *Verifier) hostnameAllowed(hostname string) bool {
	normalized := normalizeHostname(hostname)
	if _, ok := v.hostnames[normalized]; ok {
		return true
	}
	for allowed := range v.hostnames {
		if suffix, ok := strings.CutPrefix(allowed, "*."); ok {
			if normalized == suffix || strings.HasSuffix(normalized, "."+suffix) {
				return true
			}
		}
	}
	return false
}

func normalizeHostname(hostname string) string {
	raw := strings.TrimSpace(strings.ToLower(hostname))
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		if parsed, err := url.Parse(raw); err == nil && parsed.Hostname() != "" {
			return strings.TrimSuffix(parsed.Hostname(), ".")
		}
	}
	raw = strings.TrimSuffix(raw, ".")
	if host, _, err := net.SplitHostPort(raw); err == nil {
		return host
	}
	return raw
}

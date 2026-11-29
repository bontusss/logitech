package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a minimal Bachs.io API client for products, checkout sessions,
// subscription changes and customer portal sessions. Secrets stay server-side.
type Client struct {
	secret   string
	baseURL  string
	endpoint string
	http     *http.Client
}

func NewClient(secret, baseURL string) *Client {
	return &Client{
		secret:  strings.TrimSpace(secret),
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.secret != ""
}

type bachsError struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
	Error     struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) do(ctx context.Context, method, path string, payload any, idempotencyKey string, out any) error {
	if !c.Enabled() {
		return ErrProviderDisabled
	}
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.secret)
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("bachs %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var apiErr bachsError
		_ = json.Unmarshal(raw, &apiErr)
		code := apiErr.ErrorCode
		message := apiErr.Message
		if code == "" {
			code = apiErr.Error.Code
		}
		if message == "" {
			message = apiErr.Error.Message
		}
		if message == "" {
			message = strings.TrimSpace(string(raw))
		}
		return fmt.Errorf("bachs %s %s: status %d %s: %s", method, path, resp.StatusCode, code, message)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("bachs %s %s: decode response: %w", method, path, err)
	}
	return nil
}

type productRequest struct {
	Name         string          `json:"name"`
	Price        productPrice    `json:"price"`
	BillingCycle *billingCycleIn `json:"billing_cycle,omitempty"`
	TrialPeriod  *billingCycleIn `json:"trial_period,omitempty"`
}

type productPrice struct {
	PriceType string `json:"price_type"`
	Amount    string `json:"amount"`
	Currency  string `json:"currency"`
}

type billingCycleIn struct {
	Interval  string `json:"interval"`
	Frequency int    `json:"frequency"`
}

type productResponse struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
}

func (c *Client) CreateProduct(ctx context.Context, name, amount, currency, interval string, frequency, trialDays int, idempotencyKey string) (string, error) {
	request := productRequest{
		Name:         name,
		Price:        productPrice{PriceType: "fixed", Amount: amount, Currency: currency},
		BillingCycle: &billingCycleIn{Interval: interval, Frequency: frequency},
	}
	if trialDays > 0 {
		request.TrialPeriod = &billingCycleIn{Interval: "day", Frequency: trialDays}
	}
	var response productResponse
	if err := c.do(ctx, http.MethodPost, "/v1/products", request, idempotencyKey, &response); err != nil {
		return "", err
	}
	if response.ID != "" {
		return response.ID, nil
	}
	return response.ProductID, nil
}

type checkoutRequest struct {
	ProductCart      []checkoutItem    `json:"product_cart"`
	Customer         checkoutCustomer  `json:"customer"`
	SuccessURL       string            `json:"success_url"`
	CancelURL        string            `json:"cancel_url"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Reference        string            `json:"reference,omitempty"`
	CustomerCreation string            `json:"customer_creation,omitempty"`
}

type checkoutItem struct {
	ProductID string         `json:"product_id"`
	Quantity  int            `json:"quantity"`
	Pricing   *checkoutPrice `json:"pricing,omitempty"`
}

type checkoutPrice struct {
	PriceType string `json:"price_type"`
	Amount    string `json:"amount"`
}

type checkoutCustomer struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type checkoutResponse struct {
	CheckoutID  string `json:"checkout_id"`
	CheckoutURL string `json:"checkout_url"`
	Status      string `json:"status"`
}

func (c *Client) CreateCheckout(ctx context.Context, productID, email, name, successURL, cancelURL, reference string, metadata map[string]string, amountOverride, idempotencyKey string) (checkoutResponse, error) {
	item := checkoutItem{ProductID: productID, Quantity: 1}
	if amountOverride != "" {
		item.Pricing = &checkoutPrice{PriceType: "fixed", Amount: amountOverride}
	}
	request := checkoutRequest{
		ProductCart: []checkoutItem{item},
		Customer:    checkoutCustomer{Email: email, Name: name},
		SuccessURL:  successURL,
		CancelURL:   cancelURL,
		Metadata:    metadata,
		Reference:   reference,
	}
	var response checkoutResponse
	err := c.do(ctx, http.MethodPost, "/v1/checkout-sessions", request, idempotencyKey, &response)
	return response, err
}

func (c *Client) UpdateSubscriptionPlan(ctx context.Context, subscriptionID, productID, proration string) error {
	if proration == "" {
		proration = "invoice_now"
	}
	payload := map[string]string{
		"product_id":         productID,
		"proration_behavior": proration,
	}
	return c.do(ctx, http.MethodPatch, "/v1/subscriptions/"+subscriptionID, payload, "", nil)
}

func (c *Client) CancelSubscription(ctx context.Context, subscriptionID string, atPeriodEnd bool, reason string) error {
	payload := map[string]any{
		"cancel_at_period_end": atPeriodEnd,
		"reason":               reason,
	}
	return c.do(ctx, http.MethodDelete, "/v1/subscriptions/"+subscriptionID, payload, "", nil)
}

func (c *Client) ResumeSubscription(ctx context.Context, subscriptionID string) error {
	payload := map[string]any{"cancel_at_period_end": false}
	return c.do(ctx, http.MethodPatch, "/v1/subscriptions/"+subscriptionID, payload, "", nil)
}

func (c *Client) CreatePortalSession(ctx context.Context, customerID string) (string, error) {
	var response struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	path := "/v1/customers/" + customerID + "/portal-sessions"
	if err := c.do(ctx, http.MethodPost, path, nil, "", &response); err != nil {
		return "", err
	}
	return response.URL, nil
}

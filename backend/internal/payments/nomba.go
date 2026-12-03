// Package payments wraps the Nomba API used for checkout collection, bank
// account verification and provider payouts. It deliberately exposes a small
// surface so booking and payout code never depends on Nomba response quirks.
package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bol-platform/backend/internal/config"
)

var (
	ErrNotConfigured = errors.New("payments: Nomba is not configured")
	ErrAPI           = errors.New("payments: Nomba request failed")
	ErrRejected      = errors.New("payments: Nomba rejected the request")
)

// Client is safe for concurrent use. Access tokens are cached until shortly
// before their expiry.
type Client struct {
	cfg  *config.Config
	http *http.Client

	mu          sync.Mutex
	accessToken string
	tokenExpiry time.Time
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 25 * time.Second},
	}
}

func (c *Client) Configured() bool {
	return c != nil && c.cfg != nil && c.cfg.NombaConfigured()
}

type apiEnvelope struct {
	Code        string          `json:"code"`
	Description string          `json:"description"`
	Message     string          `json:"message"`
	Status      bool            `json:"status"`
	Data        json.RawMessage `json:"data"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   string `json:"expiresAt"`
}

func (c *Client) token(ctx context.Context) (string, error) {
	if !c.Configured() {
		return "", ErrNotConfigured
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry.Add(-time.Minute)) {
		return c.accessToken, nil
	}

	body, _ := json.Marshal(map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     c.cfg.NombaClientID,
		"client_secret": c.cfg.NombaClientSecret,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.NombaBaseURL+"/v1/auth/token/issue", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("accountId", c.cfg.NombaAccountID)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: token request: %v", ErrAPI, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%w: token status %d: %s", ErrAPI, resp.StatusCode, string(raw))
	}
	var envelope apiEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", fmt.Errorf("%w: token decode: %v", ErrAPI, err)
	}
	var token tokenResponse
	if err := json.Unmarshal(envelope.Data, &token); err != nil || token.AccessToken == "" {
		return "", fmt.Errorf("%w: token missing in response", ErrAPI)
	}
	expiry := time.Now().Add(20 * time.Minute)
	if token.ExpiresAt != "" {
		if parsed, err := time.Parse(time.RFC3339, token.ExpiresAt); err == nil {
			expiry = parsed
		} else if parsed, err := time.Parse("2006-01-02T15:04:05.000Z", token.ExpiresAt); err == nil {
			expiry = parsed
		}
	}
	c.accessToken = token.AccessToken
	c.tokenExpiry = expiry
	return c.accessToken, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, query url.Values, out any) error {
	token, err := c.token(ctx)
	if err != nil {
		return err
	}
	target := c.cfg.NombaBaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("accountId", c.cfg.NombaAccountID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s %s: %v", ErrAPI, method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: %s %s status %d: %s", ErrAPI, method, path, resp.StatusCode, string(raw))
	}
	var envelope apiEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("%w: decode %s: %v", ErrAPI, path, err)
	}
	if envelope.Code != "" && envelope.Code != "00" && envelope.Code != "200" && envelope.Code != "201" {
		return fmt.Errorf("%w: %s: %s", ErrRejected, path, envelope.Description)
	}
	if out != nil && len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("%w: decode data %s: %v", ErrAPI, path, err)
		}
	}
	return nil
}

// CheckoutOrder is the result of creating a Nomba checkout order.
type CheckoutOrder struct {
	CheckoutLink    string
	ProviderOrderID string
}

type createCheckoutRequest struct {
	Order struct {
		OrderReference string `json:"orderReference"`
		Amount         string `json:"amount"`
		Currency       string `json:"currency"`
		CustomerEmail  string `json:"customerEmail"`
		CallbackURL    string `json:"callbackUrl"`
		AccountID      string `json:"accountId,omitempty"`
	} `json:"order"`
	Meta map[string]string `json:"meta,omitempty"`
}

func (c *Client) CreateCheckout(ctx context.Context, reference string, amountMinor int64, currency, email, callbackURL string) (CheckoutOrder, error) {
	if !c.Configured() {
		return CheckoutOrder{}, ErrNotConfigured
	}
	if currency == "" {
		currency = "NGN"
	}
	var payload createCheckoutRequest
	payload.Order.OrderReference = reference
	payload.Order.Amount = formatAmount(amountMinor)
	payload.Order.Currency = currency
	payload.Order.CustomerEmail = email
	payload.Order.CallbackURL = callbackURL
	payload.Order.AccountID = c.cfg.NombaAccountID
	payload.Meta = map[string]string{"source": "bol_booking"}

	var result struct {
		CheckoutLink   string `json:"checkoutLink"`
		OrderReference string `json:"orderReference"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/checkout/order", payload, nil, &result); err != nil {
		return CheckoutOrder{}, err
	}
	if result.CheckoutLink == "" {
		return CheckoutOrder{}, fmt.Errorf("%w: checkout link missing", ErrAPI)
	}
	return CheckoutOrder{CheckoutLink: result.CheckoutLink, ProviderOrderID: result.OrderReference}, nil
}

// Transaction is a normalized Nomba transaction used for checkout payments and
// transfer requeries.
type Transaction struct {
	ID                           string
	Status                       string
	AmountMinor                  int64
	Currency                     string
	Type                         string
	MerchantTxRef                string
	OnlineCheckoutOrderReference string
	OnlineCheckoutOrderID        string
	TimeCreated                  time.Time
}

func flexibleAmount(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var number float64
	if err := json.Unmarshal(raw, &number); err == nil {
		return int64(number*100 + 0.5)
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		value, _ := strconv.ParseFloat(strings.TrimSpace(text), 64)
		return int64(value*100 + 0.5)
	}
	return 0
}

func (c *Client) transactionFromRaw(raw json.RawMessage) (Transaction, error) {
	var data struct {
		ID                           string          `json:"id"`
		Status                       string          `json:"status"`
		Amount                       json.RawMessage `json:"amount"`
		Currency                     string          `json:"currency"`
		Type                         string          `json:"type"`
		MerchantTxRef                string          `json:"merchantTxRef"`
		OnlineCheckoutOrderReference string          `json:"onlineCheckoutOrderReference"`
		OnlineCheckoutOrderID        string          `json:"onlineCheckoutOrderId"`
		WalletCurrency               string          `json:"walletCurrency"`
		TimeCreated                  string          `json:"timeCreated"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return Transaction{}, err
	}
	created, _ := time.Parse(time.RFC3339Nano, data.TimeCreated)
	currency := data.Currency
	if currency == "" {
		currency = data.WalletCurrency
	}
	return Transaction{
		ID: data.ID, Status: strings.ToUpper(data.Status), AmountMinor: flexibleAmount(data.Amount),
		Currency: currency, Type: data.Type, MerchantTxRef: data.MerchantTxRef,
		OnlineCheckoutOrderReference: data.OnlineCheckoutOrderReference,
		OnlineCheckoutOrderID:        data.OnlineCheckoutOrderID, TimeCreated: created,
	}, nil
}

func (c *Client) VerifyCheckout(ctx context.Context, orderReference string) (Transaction, error) {
	if !c.Configured() {
		return Transaction{}, ErrNotConfigured
	}
	query := url.Values{"orderReference": []string{orderReference}}
	var raw json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/v1/transactions/accounts/single", nil, query, &raw); err != nil {
		return Transaction{}, err
	}
	return c.transactionFromRaw(raw)
}

func (c *Client) RequeryTransfer(ctx context.Context, merchantTxRef string) (Transaction, error) {
	if !c.Configured() {
		return Transaction{}, ErrNotConfigured
	}
	query := url.Values{"merchantTxRef": []string{merchantTxRef}}
	var raw json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/v1/transactions/accounts/single", nil, query, &raw); err != nil {
		return Transaction{}, err
	}
	return c.transactionFromRaw(raw)
}

// Bank is one supported Nigerian bank.
type Bank struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (c *Client) ListBanks(ctx context.Context) ([]Bank, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	var banks []Bank
	if err := c.do(ctx, http.MethodGet, "/v1/transfers/banks", nil, nil, &banks); err != nil {
		return nil, err
	}
	return banks, nil
}

type AccountLookup struct {
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
}

func (c *Client) LookupAccount(ctx context.Context, bankCode, accountNumber string) (AccountLookup, error) {
	if !c.Configured() {
		return AccountLookup{}, ErrNotConfigured
	}
	var result AccountLookup
	body := map[string]string{"bankCode": bankCode, "accountNumber": accountNumber}
	if err := c.do(ctx, http.MethodPost, "/v1/transfers/bank/lookup", body, nil, &result); err != nil {
		return AccountLookup{}, err
	}
	if result.AccountName == "" {
		return AccountLookup{}, fmt.Errorf("%w: account name missing", ErrAPI)
	}
	return result, nil
}

type TransferRequest struct {
	AmountMinor   int64
	AccountNumber string
	AccountName   string
	BankCode      string
	Reference     string
	SenderName    string
	Narration     string
}

type TransferResult struct {
	ID          string
	Status      string
	AmountMinor int64
}

func (c *Client) Transfer(ctx context.Context, input TransferRequest) (TransferResult, error) {
	if !c.Configured() {
		return TransferResult{}, ErrNotConfigured
	}
	body := map[string]any{
		"amount":        float64(input.AmountMinor) / 100,
		"accountNumber": input.AccountNumber,
		"accountName":   input.AccountName,
		"bankCode":      input.BankCode,
		"merchantTxRef": input.Reference,
		"senderName":    input.SenderName,
		"narration":     input.Narration,
	}
	var result struct {
		ID     string          `json:"id"`
		Status string          `json:"status"`
		Amount json.RawMessage `json:"amount"`
	}
	if err := c.do(ctx, http.MethodPost, "/v2/transfers/bank", body, nil, &result); err != nil {
		return TransferResult{}, err
	}
	return TransferResult{ID: result.ID, Status: strings.ToUpper(result.Status), AmountMinor: flexibleAmount(result.Amount)}, nil
}

func (c *Client) Refund(ctx context.Context, transactionID string, amountMinor int64, reference string) error {
	if !c.Configured() {
		return ErrNotConfigured
	}
	body := map[string]any{
		"transactionId": transactionID,
		"amount":        float64(amountMinor) / 100,
		"merchantTxRef": reference,
	}
	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/checkout/refund", body, nil, &result); err != nil {
		return err
	}
	if !result.Success {
		return fmt.Errorf("%w: refund: %s", ErrRejected, result.Message)
	}
	return nil
}

// VerifyWebhookSignature checks the Nomba HMAC signature. Nomba signs a
// colon-separated string of stable event fields plus the timestamp header.
func VerifyWebhookSignature(raw []byte, secret string, headers http.Header) bool {
	if strings.TrimSpace(secret) == "" {
		return false
	}
	signature := strings.TrimSpace(headers.Get("nomba-signature"))
	timestamp := strings.TrimSpace(headers.Get("nomba-timestamp"))
	if signature == "" || timestamp == "" {
		return false
	}
	var payload struct {
		EventType string `json:"event_type"`
		RequestID string `json:"requestId"`
		Data      struct {
			Merchant struct {
				UserID   string `json:"userId"`
				WalletID string `json:"walletId"`
			} `json:"merchant"`
			Transaction struct {
				TransactionID string `json:"transactionId"`
				Type          string `json:"type"`
				Time          string `json:"time"`
				ResponseCode  string `json:"responseCode"`
			} `json:"transaction"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	responseCode := payload.Data.Transaction.ResponseCode
	if responseCode == "null" {
		responseCode = ""
	}
	hashing := strings.Join([]string{
		payload.EventType,
		payload.RequestID,
		payload.Data.Merchant.UserID,
		payload.Data.Merchant.WalletID,
		payload.Data.Transaction.TransactionID,
		payload.Data.Transaction.Type,
		payload.Data.Transaction.Time,
		responseCode,
		timestamp,
	}, ":")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(hashing))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// WebhookEvent is the subset of a Nomba webhook BOL acts on.
type WebhookEvent struct {
	EventType string `json:"event_type"`
	RequestID string `json:"requestId"`
	Data      struct {
		Transaction struct {
			TransactionID string          `json:"transactionId"`
			Type          string          `json:"type"`
			Status        string          `json:"status"`
			MerchantTxRef string          `json:"merchantTxRef"`
			Amount        json.RawMessage `json:"transactionAmount"`
			Time          string          `json:"time"`
		} `json:"transaction"`
		Order struct {
			OrderReference string          `json:"orderReference"`
			OrderID        string          `json:"orderId"`
			Amount         json.RawMessage `json:"amount"`
			Currency       string          `json:"currency"`
			PaymentMethod  string          `json:"paymentMethod"`
		} `json:"order"`
	} `json:"data"`
}

func ParseWebhook(raw []byte) (WebhookEvent, error) {
	var event WebhookEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		return WebhookEvent{}, err
	}
	return event, nil
}

func (e WebhookEvent) OrderReference() string {
	if e.Data.Order.OrderReference != "" {
		return e.Data.Order.OrderReference
	}
	return e.Data.Transaction.MerchantTxRef
}

func formatAmount(minor int64) string {
	return fmt.Sprintf("%d.%02d", minor/100, minor%100)
}

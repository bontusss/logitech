// Package payments wraps the Paystack API used for checkout collection, bank
// account verification and provider payouts. It deliberately exposes a small
// surface so booking and payout code never depends on Paystack response quirks.
package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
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
	ErrNotConfigured = errors.New("payments: Paystack is not configured")
	ErrAPI           = errors.New("payments: Paystack request failed")
	ErrRejected      = errors.New("payments: Paystack rejected the request")
)

// Client is safe for concurrent use. Transfer recipients are cached so a
// provider payout does not create a new recipient on every attempt.
type Client struct {
	cfg  *config.Config
	http *http.Client

	mu         sync.Mutex
	recipients map[string]string
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg:        cfg,
		http:       &http.Client{Timeout: 25 * time.Second},
		recipients: make(map[string]string),
	}
}

func (c *Client) Configured() bool {
	return c != nil && c.cfg != nil && c.cfg.PaystackConfigured()
}

type apiEnvelope struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *Client) do(ctx context.Context, method, path string, body any, query url.Values, out any) error {
	if !c.Configured() {
		return ErrNotConfigured
	}
	target := c.cfg.PaystackBaseURL + path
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
	req.Header.Set("Authorization", "Bearer "+c.cfg.PaystackSecretKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s %s: %v", ErrAPI, method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))

	var envelope apiEnvelope
	decoded := json.Unmarshal(raw, &envelope) == nil
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Only validation-style responses are Paystack rejections. Auth,
		// rate-limit and server errors stay retryable.
		switch resp.StatusCode {
		case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
			if decoded && envelope.Message != "" {
				return fmt.Errorf("%w: %s %s status %d: %s", ErrRejected, method, path, resp.StatusCode, envelope.Message)
			}
		}
		return fmt.Errorf("%w: %s %s status %d: %s", ErrAPI, method, path, resp.StatusCode, string(raw))
	}
	if !decoded {
		return fmt.Errorf("%w: decode %s", ErrAPI, path)
	}
	if !envelope.Status {
		return fmt.Errorf("%w: %s: %s", ErrRejected, path, envelope.Message)
	}
	if out != nil && len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("%w: decode data %s: %v", ErrAPI, path, err)
		}
	}
	return nil
}

// CheckoutOrder is the result of initializing a Paystack transaction.
type CheckoutOrder struct {
	CheckoutLink    string
	ProviderOrderID string
}

func (c *Client) CreateCheckout(ctx context.Context, reference string, amountMinor int64, currency, email, callbackURL string) (CheckoutOrder, error) {
	if !c.Configured() {
		return CheckoutOrder{}, ErrNotConfigured
	}
	if currency == "" {
		currency = "NGN"
	}
	body := map[string]any{
		"email":     email,
		"amount":    amountMinor,
		"currency":  currency,
		"reference": reference,
		"metadata":  map[string]string{"source": "bol_booking"},
	}
	if strings.TrimSpace(callbackURL) != "" {
		body["callback_url"] = callbackURL
	}
	var result struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
	}
	if err := c.do(ctx, http.MethodPost, "/transaction/initialize", body, nil, &result); err != nil {
		return CheckoutOrder{}, err
	}
	if result.AuthorizationURL == "" {
		return CheckoutOrder{}, fmt.Errorf("%w: authorization url missing", ErrAPI)
	}
	orderID := result.Reference
	if orderID == "" {
		orderID = result.AccessCode
	}
	return CheckoutOrder{CheckoutLink: result.AuthorizationURL, ProviderOrderID: orderID}, nil
}

// Transaction is a normalized Paystack transaction used for checkout payments
// and transfer requeries.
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

// Paystack statuses are normalized into the vocabulary the booking and payout
// handlers already understand.
func normalizeStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "successful", "completed", "paid", "processed":
		return "SUCCESS"
	case "failed", "failure":
		return "PAYMENT_FAILED"
	case "reversed":
		return "REVERSED_BY_VENDOR"
	case "cancelled", "canceled", "abandoned":
		return "CANCELLED"
	case "refund", "refunded":
		return "REFUND"
	default:
		return "PENDING"
	}
}

func parseTime(value *string) time.Time {
	if value == nil || strings.TrimSpace(*value) == "" {
		return time.Time{}
	}
	raw := strings.TrimSpace(*value)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.000Z"} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func (c *Client) VerifyCheckout(ctx context.Context, reference string) (Transaction, error) {
	if !c.Configured() {
		return Transaction{}, ErrNotConfigured
	}
	var data struct {
		ID        int64   `json:"id"`
		Status    string  `json:"status"`
		Amount    int64   `json:"amount"`
		Currency  string  `json:"currency"`
		Reference string  `json:"reference"`
		Channel   string  `json:"channel"`
		PaidAt    *string `json:"paid_at"`
		CreatedAt *string `json:"created_at"`
	}
	if err := c.do(ctx, http.MethodGet, "/transaction/verify/"+url.PathEscape(reference), nil, nil, &data); err != nil {
		return Transaction{}, err
	}
	created := parseTime(data.PaidAt)
	if created.IsZero() {
		created = parseTime(data.CreatedAt)
	}
	return Transaction{
		ID:                           strconv.FormatInt(data.ID, 10),
		Status:                       normalizeStatus(data.Status),
		AmountMinor:                  data.Amount,
		Currency:                     data.Currency,
		Type:                         "charge",
		MerchantTxRef:                data.Reference,
		OnlineCheckoutOrderReference: data.Reference,
		OnlineCheckoutOrderID:        strconv.FormatInt(data.ID, 10),
		TimeCreated:                  created,
	}, nil
}

func (c *Client) RequeryTransfer(ctx context.Context, reference string) (Transaction, error) {
	if !c.Configured() {
		return Transaction{}, ErrNotConfigured
	}
	var data struct {
		ID        int64   `json:"id"`
		Status    string  `json:"status"`
		Amount    int64   `json:"amount"`
		Currency  string  `json:"currency"`
		Reference string  `json:"reference"`
		Reason    string  `json:"reason"`
		CreatedAt *string `json:"created_at"`
	}
	if err := c.do(ctx, http.MethodGet, "/transfer/verify/"+url.PathEscape(reference), nil, nil, &data); err != nil {
		return Transaction{}, err
	}
	return Transaction{
		ID:                           strconv.FormatInt(data.ID, 10),
		Status:                       normalizeStatus(data.Status),
		AmountMinor:                  data.Amount,
		Currency:                     data.Currency,
		Type:                         "transfer",
		MerchantTxRef:                data.Reference,
		OnlineCheckoutOrderReference: data.Reference,
		TimeCreated:                  parseTime(data.CreatedAt),
	}, nil
}

// Bank is one supported bank.
type Bank struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (c *Client) ListBanks(ctx context.Context) ([]Bank, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	query := url.Values{"country": []string{"nigeria"}, "currency": []string{"NGN"}}
	var banks []Bank
	if err := c.do(ctx, http.MethodGet, "/bank", nil, query, &banks); err != nil {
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
	query := url.Values{"bank_code": []string{bankCode}, "account_number": []string{accountNumber}}
	var data struct {
		AccountNumber string `json:"account_number"`
		AccountName   string `json:"account_name"`
	}
	if err := c.do(ctx, http.MethodGet, "/bank/resolve", nil, query, &data); err != nil {
		return AccountLookup{}, err
	}
	if data.AccountName == "" {
		return AccountLookup{}, fmt.Errorf("%w: account name missing", ErrAPI)
	}
	return AccountLookup{AccountNumber: data.AccountNumber, AccountName: data.AccountName}, nil
}

func (c *Client) transferRecipient(ctx context.Context, input TransferRequest) (string, error) {
	key := input.BankCode + "|" + input.AccountNumber + "|" + input.AccountName
	c.mu.Lock()
	cached := c.recipients[key]
	c.mu.Unlock()
	if cached != "" {
		return cached, nil
	}
	body := map[string]string{
		"type":           "nuban",
		"name":           input.AccountName,
		"account_number": input.AccountNumber,
		"bank_code":      input.BankCode,
		"currency":       "NGN",
	}
	var data struct {
		RecipientCode string `json:"recipient_code"`
	}
	if err := c.do(ctx, http.MethodPost, "/transferrecipient", body, nil, &data); err != nil {
		return "", err
	}
	if data.RecipientCode == "" {
		return "", fmt.Errorf("%w: recipient code missing", ErrAPI)
	}
	c.mu.Lock()
	c.recipients[key] = data.RecipientCode
	c.mu.Unlock()
	return data.RecipientCode, nil
}

type TransferRequest struct {
	AmountMinor   int64
	AccountNumber string
	AccountName   string
	BankCode      string
	Reference     string
	SenderName    string
	Narration     string
	// RecipientCode is a previously stored Paystack recipient. When set it is
	// reused so payouts never recreate a recipient for the same bank account.
	RecipientCode string
}

type TransferResult struct {
	ID            string
	Status        string
	AmountMinor   int64
	RecipientCode string
}

func (c *Client) Transfer(ctx context.Context, input TransferRequest) (TransferResult, error) {
	if !c.Configured() {
		return TransferResult{}, ErrNotConfigured
	}
	recipient := strings.TrimSpace(input.RecipientCode)
	if recipient == "" {
		var err error
		recipient, err = c.transferRecipient(ctx, input)
		if err != nil {
			return TransferResult{}, err
		}
	}
	reason := strings.TrimSpace(input.Narration)
	if reason == "" {
		reason = "BOL provider earnings payout"
	}
	body := map[string]any{
		"source":    "balance",
		"amount":    input.AmountMinor,
		"recipient": recipient,
		"reason":    reason,
		"reference": input.Reference,
	}
	var data struct {
		ID           int64  `json:"id"`
		TransferCode string `json:"transfer_code"`
		Status       string `json:"status"`
		Amount       int64  `json:"amount"`
	}
	if err := c.do(ctx, http.MethodPost, "/transfer", body, nil, &data); err != nil {
		return TransferResult{}, err
	}
	id := data.TransferCode
	if id == "" {
		id = strconv.FormatInt(data.ID, 10)
	}
	return TransferResult{ID: id, Status: normalizeStatus(data.Status), AmountMinor: data.Amount, RecipientCode: recipient}, nil
}

func (c *Client) Refund(ctx context.Context, transactionID string, amountMinor int64, reference string) error {
	if !c.Configured() {
		return ErrNotConfigured
	}
	body := map[string]any{
		"transaction":   transactionID,
		"amount":        amountMinor,
		"merchant_note": reference,
	}
	if err := c.do(ctx, http.MethodPost, "/refund", body, nil, nil); err != nil {
		return err
	}
	return nil
}

// VerifyWebhookSignature checks the Paystack HMAC-SHA512 signature over the
// raw request body.
func VerifyWebhookSignature(raw []byte, secret string, headers http.Header) bool {
	if strings.TrimSpace(secret) == "" {
		return false
	}
	signature := strings.TrimSpace(headers.Get("x-paystack-signature"))
	if signature == "" {
		return false
	}
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(raw)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// WebhookEvent is the subset of a Paystack webhook BOL acts on.
type WebhookEvent struct {
	Event string `json:"event"`
	Data  struct {
		ID          int64  `json:"id"`
		Status      string `json:"status"`
		Reference   string `json:"reference"`
		Amount      int64  `json:"amount"`
		Currency    string `json:"currency"`
		Transaction struct {
			Reference string `json:"reference"`
		} `json:"transaction"`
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
	if e.Data.Reference != "" {
		return e.Data.Reference
	}
	return e.Data.Transaction.Reference
}

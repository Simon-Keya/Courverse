package certificates

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// PaystackClient creates and verifies hosted checkout transactions. Secret keys remain server-side.
var _ PaymentProvider = (*PaystackClient)(nil)

type PaystackClient struct {
	SecretKey, WebhookSecret, RedirectURL string
	HTTP                                  *http.Client
}

func NewPaystackClient(secret, webhook, callback string) *PaystackClient {
	return &PaystackClient{SecretKey: strings.TrimSpace(secret), WebhookSecret: strings.TrimSpace(webhook), RedirectURL: strings.TrimSpace(callback), HTTP: &http.Client{Timeout: 20 * time.Second}}
}
func (p *PaystackClient) Name() string  { return "paystack" }
func (p *PaystackClient) Enabled() bool { return p != nil && p.SecretKey != "" }
func (p *PaystackClient) CreateCheckout(ctx context.Context, in CheckoutRequest) (CheckoutSession, error) {
	if !p.Enabled() {
		return CheckoutSession{}, fmt.Errorf("Paystack is not configured")
	}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return CheckoutSession{}, fmt.Errorf("valid customer email is required")
	}
	if in.AmountMinor <= 0 || len(in.Currency) != 3 {
		return CheckoutSession{}, fmt.Errorf("invalid checkout amount or currency")
	}
	payload := map[string]any{"email": in.Email, "amount": strconv.FormatInt(in.AmountMinor, 10), "currency": strings.ToUpper(in.Currency), "reference": in.OrderReference, "callback_url": p.RedirectURL, "channels": in.Channels, "metadata": in.Metadata}
	body, err := json.Marshal(payload)
	if err != nil {
		return CheckoutSession{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.paystack.co/transaction/initialize", bytes.NewReader(body))
	if err != nil {
		return CheckoutSession{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.SecretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "courverse-certificate-"+in.OrderReference)
	res, err := p.HTTP.Do(req)
	if err != nil {
		return CheckoutSession{}, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return CheckoutSession{}, err
	}
	var out struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
		Data    struct {
			AuthorizationURL string `json:"authorization_url"`
			Reference        string `json:"reference"`
		} `json:"data"`
	}
	if err = json.Unmarshal(b, &out); err != nil {
		return CheckoutSession{}, err
	}
	if res.StatusCode/100 != 2 || !out.Status || out.Data.Reference == "" || out.Data.AuthorizationURL == "" {
		return CheckoutSession{}, fmt.Errorf("Paystack checkout initialization failed: %s", out.Message)
	}
	return CheckoutSession{ID: out.Data.Reference, URL: out.Data.AuthorizationURL}, nil
}

type PaystackTransaction struct {
	ID              int64  `json:"id"`
	Status          string `json:"status"`
	Reference       string `json:"reference"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	GatewayResponse string `json:"gateway_response"`
}

func (p *PaystackClient) VerifyTransaction(ctx context.Context, reference string) (PaystackTransaction, error) {
	var tx PaystackTransaction
	if !p.Enabled() {
		return tx, fmt.Errorf("Paystack is not configured")
	}
	if reference == "" || len(reference) > 128 {
		return tx, fmt.Errorf("invalid Paystack reference")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.paystack.co/transaction/verify/"+url.PathEscape(reference), nil)
	if err != nil {
		return tx, err
	}
	req.Header.Set("Authorization", "Bearer "+p.SecretKey)
	res, err := p.HTTP.Do(req)
	if err != nil {
		return tx, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return tx, err
	}
	var out struct {
		Status  bool                `json:"status"`
		Message string              `json:"message"`
		Data    PaystackTransaction `json:"data"`
	}
	if err = json.Unmarshal(b, &out); err != nil {
		return tx, err
	}
	if res.StatusCode/100 != 2 || !out.Status {
		return tx, fmt.Errorf("Paystack verification failed: %s", out.Message)
	}
	return out.Data, nil
}

// VerifyWebhookSignature supports Paystack's timestamped Paystack-Signature and legacy X-Paystack-Signature.
func (p *PaystackClient) VerifyWebhookSignature(payload []byte, timestamped, legacy string, now time.Time) bool {
	if p == nil {
		return false
	}
	if timestamped != "" && p.WebhookSecret != "" {
		var ts string
		var signatures []string
		for _, part := range strings.Split(timestamped, ",") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "t=") {
				ts = strings.TrimPrefix(part, "t=")
			}
			if strings.HasPrefix(part, "v1=") {
				signatures = append(signatures, strings.TrimPrefix(part, "v1="))
			}
		}
		unix, err := strconv.ParseInt(ts, 10, 64)
		if err == nil && len(signatures) > 0 {
			delta := now.Sub(time.Unix(unix, 0))
			if delta < 0 {
				delta = -delta
			}
			if delta <= 5*time.Minute {
				mac := hmac.New(sha512.New, []byte(p.WebhookSecret))
				_, _ = mac.Write([]byte(ts + "."))
				_, _ = mac.Write(payload)
				expected := hex.EncodeToString(mac.Sum(nil))
				for _, candidate := range signatures {
					if i := strings.IndexByte(candidate, ':'); i >= 0 {
						candidate = candidate[i+1:]
					}
					if hmac.Equal([]byte(expected), []byte(strings.ToLower(candidate))) {
						return true
					}
				}
			}
		}
	}
	if legacy != "" && p.SecretKey != "" {
		mac := hmac.New(sha512.New, []byte(p.SecretKey))
		_, _ = mac.Write(payload)
		expected := hex.EncodeToString(mac.Sum(nil))
		return hmac.Equal([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(legacy))))
	}
	return false
}

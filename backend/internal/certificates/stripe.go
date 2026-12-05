package certificates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var _ PaymentProvider = (*StripeClient)(nil)

type StripeClient struct {
	SecretKey     string
	WebhookSecret string
	SuccessURL    string
	CancelURL     string
	HTTP          *http.Client
}

func NewStripeClient(secret, webhook, success, cancel string) *StripeClient {
	return &StripeClient{
		SecretKey: secret, WebhookSecret: webhook,
		SuccessURL: success, CancelURL: cancel,
		HTTP: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *StripeClient) Enabled() bool {
	return s != nil && strings.TrimSpace(s.SecretKey) != ""
}

func (s *StripeClient) Name() string { return "stripe" }
func (s *StripeClient) CreateCheckout(ctx context.Context, in CheckoutRequest) (CheckoutSession, error) {
	id, checkoutURL, err := s.CreateCheckoutSession(ctx, in.OrderReference, in.Description, in.Currency, in.AmountMinor, in.Metadata)
	if err != nil {
		return CheckoutSession{}, err
	}
	return CheckoutSession{ID: id, URL: checkoutURL}, nil
}

// CreateCheckoutSession creates a Stripe Checkout Session for a certificate order.
// amountMinor is in the smallest currency unit (e.g. cents).
func (s *StripeClient) CreateCheckoutSession(ctx context.Context, orderRef, courseTitle, currency string, amountMinor int64, metadata map[string]string) (sessionID, checkoutURL string, err error) {
	if !s.Enabled() {
		return "", "", fmt.Errorf("stripe is not configured")
	}
	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("success_url", s.SuccessURL)
	form.Set("cancel_url", s.CancelURL)
	form.Set("client_reference_id", orderRef)
	form.Set("line_items[0][quantity]", "1")
	form.Set("line_items[0][price_data][currency]", strings.ToLower(currency))
	form.Set("line_items[0][price_data][unit_amount]", strconv.FormatInt(amountMinor, 10))
	form.Set("line_items[0][price_data][product_data][name]", "Course certificate: "+courseTitle)
	for k, v := range metadata {
		form.Set("metadata["+k+"]", v)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.SetBasicAuth(s.SecretKey, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", "courverse-certificate-"+orderRef)

	res, err := s.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return "", "", fmt.Errorf("stripe checkout session failed: %s", strings.TrimSpace(string(body)))
	}
	var parsed struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", "", err
	}
	if parsed.ID == "" || parsed.URL == "" {
		return "", "", fmt.Errorf("stripe returned incomplete session")
	}
	return parsed.ID, parsed.URL, nil
}

// VerifyWebhookSignature validates Stripe-Signature using the webhook secret.
// Implements the official scheme: t=...,v1=... HMAC-SHA256 of "t.body".
func VerifyWebhookSignature(payload []byte, header, secret string, tolerance time.Duration) error {
	if secret == "" {
		return fmt.Errorf("webhook secret not configured")
	}
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "t=") {
			timestamp = strings.TrimPrefix(part, "t=")
		}
		if strings.HasPrefix(part, "v1=") {
			signatures = append(signatures, strings.TrimPrefix(part, "v1="))
		}
	}
	if timestamp == "" || len(signatures) == 0 {
		return fmt.Errorf("invalid Stripe-Signature header")
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid webhook timestamp")
	}
	if tolerance > 0 {
		delta := time.Since(time.Unix(ts, 0))
		if delta < 0 {
			delta = -delta
		}
		if delta > tolerance {
			return fmt.Errorf("webhook timestamp outside tolerance")
		}
	}
	signed := timestamp + "." + string(payload)
	mac := hmacSHA256Hex(secret, signed)
	for _, sig := range signatures {
		if subtleConstantTimeCompare(mac, sig) {
			return nil
		}
	}
	return fmt.Errorf("webhook signature mismatch")
}

func hmacSHA256Hex(secret, msg string) string {
	// local import-free style via crypto packages at call site in handlers
	return computeHMAC(secret, msg)
}

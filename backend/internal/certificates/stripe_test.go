package certificates

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestVerifyWebhookSignature(t *testing.T) {
	payload := []byte(`{"id":"evt_test","type":"checkout.session.completed"}`)
	secret := "whsec_test_secret"
	timestamp := time.Now().Unix()
	signature := computeHMAC(secret, fmt.Sprintf("%d.%s", timestamp, payload))
	header := fmt.Sprintf("t=%d,v1=%s", timestamp, signature)

	if err := VerifyWebhookSignature(payload, header, secret, 5*time.Minute); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifyWebhookSignature([]byte(`{"tampered":true}`), header, secret, 5*time.Minute); err == nil {
		t.Fatal("tampered payload accepted")
	}
	if err := VerifyWebhookSignature(payload, header, secret, 0); err != nil {
		t.Fatalf("signature with disabled tolerance rejected: %v", err)
	}
}

func TestVerifyWebhookSignatureRejectsExpiredTimestamp(t *testing.T) {
	payload := []byte(`{"id":"evt_test"}`)
	secret := "whsec_test_secret"
	timestamp := time.Now().Add(-10 * time.Minute).Unix()
	signature := computeHMAC(secret, fmt.Sprintf("%d.%s", timestamp, payload))
	header := fmt.Sprintf("t=%d,v1=%s", timestamp, signature)
	if err := VerifyWebhookSignature(payload, header, secret, 5*time.Minute); err == nil {
		t.Fatal("expired webhook signature accepted")
	}
}

func TestStripeCreateCheckoutSessionSendsExpectedPaymentDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/checkout/sessions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		username, password, ok := r.BasicAuth()
		if !ok || username != "sk_test_example" || password != "" {
			t.Errorf("Stripe API key was not sent using expected basic auth")
		}
		if got := r.Header.Get("Idempotency-Key"); got != "courverse-certificate-order-123" {
			t.Errorf("unexpected idempotency key: %q", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		for key, want := range map[string]string{
			"mode":                                   "payment",
			"client_reference_id":                    "order-123",
			"line_items[0][quantity]":                "1",
			"line_items[0][price_data][currency]":    "kes",
			"line_items[0][price_data][unit_amount]": "150000",
			"success_url":                            "https://learn.example.test/certificate/success",
			"cancel_url":                             "https://learn.example.test/certificate/cancel",
			"metadata[course_id]":                    "course-1",
		} {
			if got := r.Form.Get(key); got != want {
				t.Errorf("form %s = %q, want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cs_test_123","url":"https://checkout.stripe.test/session"}`))
	}))
	defer server.Close()

	client := NewStripeClient("sk_test_example", "whsec_test", "https://learn.example.test/certificate/success", "https://learn.example.test/certificate/cancel")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		req.URL.Scheme = "http"
		req.URL.Host = strings.TrimPrefix(server.URL, "http://")
		return server.Client().Do(req)
	})}
	sessionID, checkoutURL, err := client.CreateCheckoutSession(context.Background(), "order-123", "Introduction to Go", "KES", 150000, map[string]string{"course_id": "course-1"})
	if err != nil {
		t.Fatal(err)
	}
	if sessionID != "cs_test_123" || checkoutURL != "https://checkout.stripe.test/session" {
		t.Fatalf("unexpected checkout response: id=%q url=%q", sessionID, checkoutURL)
	}
}

func TestStripeCreateCheckoutSessionRejectsDisabledAndInvalidResponses(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		client := NewStripeClient("", "", "", "")
		if _, _, err := client.CreateCheckoutSession(context.Background(), "order", "Course", "KES", 100, nil); err == nil {
			t.Fatal("expected unconfigured Stripe client to fail")
		}
	})

	for name, response := range map[string]string{
		"provider error":      `{"error":{"message":"declined"}}`,
		"incomplete response": `{"id":"cs_missing_url"}`,
		"malformed response":  `not-json`,
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if name == "provider error" {
					w.WriteHeader(http.StatusBadRequest)
				}
				_, _ = w.Write([]byte(response))
			}))
			defer server.Close()
			client := NewStripeClient("sk_test_example", "whsec_test", "https://learn.example.test/success", "https://learn.example.test/cancel")
			client.HTTP = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				req.URL.Scheme = "http"
				req.URL.Host = strings.TrimPrefix(server.URL, "http://")
				return server.Client().Do(req)
			})}
			if _, _, err := client.CreateCheckoutSession(context.Background(), "order", "Course", "KES", 100, nil); err == nil {
				t.Fatal("expected invalid provider response to fail closed")
			}
		})
	}
}

func TestVerifyWebhookSignatureRejectsMalformedAndMissingSignatures(t *testing.T) {
	payload := []byte(`{"id":"evt_test"}`)
	for _, header := range []string{"", "v1=deadbeef", "t=not-a-number,v1=deadbeef", "t=123"} {
		if err := VerifyWebhookSignature(payload, header, "whsec_test", 5*time.Minute); err == nil {
			t.Errorf("malformed signature header %q was accepted", header)
		}
	}
	if err := VerifyWebhookSignature(payload, "t=123,v1=deadbeef", "", 5*time.Minute); err == nil {
		t.Fatal("signature accepted without configured webhook secret")
	}
}

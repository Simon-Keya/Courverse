package certificates

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPaystackInitializeAndVerify(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk_test_example" {
			t.Errorf("missing bearer auth")
		}
		switch r.URL.Path {
		case "/transaction/initialize":
			if r.Method != http.MethodPost {
				t.Errorf("method=%s", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":true,"data":{"authorization_url":"https://checkout.paystack.test/abc","reference":"cv-order-123"}}`))
		case "/transaction/verify/cv-order-123":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":true,"data":{"id":1234,"status":"success","reference":"cv-order-123","amount":150000,"currency":"KES"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := NewPaystackClient("sk_test_example", "whsec_test", "https://courverse.test/certificates")
	client.HTTP = server.Client()
	// The API base is fixed in production; redirect through a test transport by replacing the request URL.
	client.HTTP = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		req.URL.Scheme = "http"
		req.URL.Host = strings.TrimPrefix(server.URL, "http://")
		return server.Client().Do(req)
	})}
	session, err := client.CreateCheckout(context.Background(), CheckoutRequest{OrderReference: "cv-order-123", Email: "learner@example.test", Description: "Certificate", Currency: "KES", AmountMinor: 150000, Channels: []string{"card", "mobile_money"}})
	if err != nil {
		t.Fatal(err)
	}
	if session.ID != "cv-order-123" || !strings.Contains(session.URL, "checkout.paystack.test") {
		t.Fatalf("unexpected checkout: %+v", session)
	}
	verified, err := client.VerifyTransaction(context.Background(), session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.Status != "success" || verified.Amount != 150000 || verified.Currency != "KES" {
		t.Fatalf("unexpected verified transaction: %+v", verified)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPaystackWebhookSignatureTimestampedAndLegacy(t *testing.T) {
	payload := []byte(`{"event":"charge.success"}`)
	secret := "whsec_test_secret"
	ts := fmt.Sprintf("%d", time.Now().Unix())
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(ts + "."))
	_, _ = mac.Write(payload)
	header := "t=" + ts + ",v1=whk_test:" + hex.EncodeToString(mac.Sum(nil))
	client := NewPaystackClient("sk_test_legacy", secret, "")
	if !client.VerifyWebhookSignature(payload, header, "", time.Now()) {
		t.Fatal("expected timestamped signature to verify")
	}
	legacy := hmac.New(sha512.New, []byte(client.SecretKey))
	_, _ = legacy.Write(payload)
	if !client.VerifyWebhookSignature(payload, "", hex.EncodeToString(legacy.Sum(nil)), time.Now()) {
		t.Fatal("expected legacy signature to verify")
	}
	if client.VerifyWebhookSignature(payload, "t=1,v1=bad", "", time.Now()) {
		t.Fatal("stale signature must be rejected")
	}
}

func TestPaystackTimestampedSignatureRejectsWrongSecretAndClockSkew(t *testing.T) {
	payload := []byte(`{"event":"charge.success"}`)
	now := time.Now()
	client := NewPaystackClient("sk_test", "whsec_expected", "")

	for _, delta := range []time.Duration{-6 * time.Minute, 6 * time.Minute} {
		ts := fmt.Sprintf("%d", now.Add(delta).Unix())
		mac := hmac.New(sha512.New, []byte("whsec_expected"))
		_, _ = mac.Write([]byte(ts + "."))
		_, _ = mac.Write(payload)
		header := "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
		if client.VerifyWebhookSignature(payload, header, "", now) {
			t.Fatalf("signature outside the five-minute tolerance was accepted (delta %s)", delta)
		}
	}

	ts := fmt.Sprintf("%d", now.Unix())
	mac := hmac.New(sha512.New, []byte("whsec_wrong"))
	_, _ = mac.Write([]byte(ts + "."))
	_, _ = mac.Write(payload)
	if client.VerifyWebhookSignature(payload, "t="+ts+",v1="+hex.EncodeToString(mac.Sum(nil)), "", now) {
		t.Fatal("signature generated with a different webhook secret was accepted")
	}
}

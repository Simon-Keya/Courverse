package handlers

import (
	"bytes"
	"testing"
)

func TestReadWebhookPayloadEnforcesLimit(t *testing.T) {
	valid := bytes.Repeat([]byte("x"), maxWebhookBodyBytes)
	got, err := readWebhookPayload(bytes.NewReader(valid))
	if err != nil || len(got) != maxWebhookBodyBytes {
		t.Fatalf("payload at limit should be accepted: len=%d err=%v", len(got), err)
	}
	oversized := bytes.Repeat([]byte("x"), maxWebhookBodyBytes+1)
	if _, err := readWebhookPayload(bytes.NewReader(oversized)); err == nil {
		t.Fatal("payload larger than limit must be rejected")
	}
	if got, err := readWebhookPayload(bytes.NewReader(nil)); err != nil || len(got) != 0 {
		t.Fatalf("empty payload should be read without an I/O error: len=%d err=%v", len(got), err)
	}
}

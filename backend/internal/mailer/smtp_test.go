package mailer

import (
	"strings"
	"testing"
)

func TestSafeHeaderPreventsHeaderInjection(t *testing.T) {
	got := safeHeader("subject\r\nBcc: victim@example.test")
	if strings.Contains(got, "\r") || strings.Contains(got, "\n") {
		t.Fatalf("header injection characters remain: %q", got)
	}
}
func TestSMTPValidationRequiresCredentialsTogether(t *testing.T) {
	s := &SMTP{Config: SMTPConfig{Host: "smtp.example.test", Port: 587, Username: "user", From: "no-reply@example.test", RequireTLS: true}}
	if err := s.Validate(); err == nil {
		t.Fatal("expected incomplete SMTP credentials to be rejected")
	}
}

package outbox

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/courverse/courverse-api/internal/security"
)

type fakeSender struct{ to, subject, body string }

func (f *fakeSender) Send(to, subject, body string) error {
	f.to = to
	f.subject = subject
	f.body = body
	return nil
}
func TestDispatchEmailVerificationDecryptsTokenAndBuildsFrontendURL(t *testing.T) {
	secret := "test-outbox-encryption-secret-which-is-long"
	encrypted, err := security.EncryptOutboxSecret(secret, "single-use-verification-token")
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(emailPayload{Email: "learner@example.test", VerificationToken: encrypted})
	if err != nil {
		t.Fatal(err)
	}
	sender := &fakeSender{}
	w := &Worker{Mailer: sender, EncryptionSecret: secret, AppBaseURL: "https://learn.example.test/"}
	err = w.dispatch(t.Context(), Event{ID: "evt-1", Type: "identity.email_verification.requested", Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	if sender.to != "learner@example.test" {
		t.Fatalf("unexpected recipient: %s", sender.to)
	}
	if !strings.Contains(sender.body, "https://learn.example.test/verify-email?token=single-use-verification-token") {
		t.Fatalf("verification link missing from body: %s", sender.body)
	}
	if strings.Contains(sender.body, encrypted) {
		t.Fatal("encrypted token should not be sent in the email")
	}
}
func TestDispatchRejectsUnknownEventType(t *testing.T) {
	w := &Worker{Mailer: &fakeSender{}}
	if err := w.dispatch(t.Context(), Event{Type: "unknown.event"}); err == nil {
		t.Fatal("unknown event type should fail")
	}
}

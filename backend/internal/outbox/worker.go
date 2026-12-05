package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/security"
)

type Sender interface {
	Send(to, subject, body string) error
}
type Worker struct {
	Repo                         *Repository
	Mailer                       Sender
	EncryptionSecret, AppBaseURL string
	PollInterval                 time.Duration
	Logger                       *slog.Logger
}
type emailPayload struct {
	Email             string `json:"email"`
	VerificationToken string `json:"verification_token_encrypted"`
	ResetToken        string `json:"reset_token_encrypted"`
}

func (w *Worker) Run(ctx context.Context) error {
	if w.PollInterval <= 0 {
		w.PollInterval = 3 * time.Second
	}
	if w.Logger == nil {
		w.Logger = slog.Default()
	}
	if w.Mailer == nil {
		return errors.New("outbox email sender is required")
	}
	base, err := url.Parse(w.AppBaseURL)
	if err != nil || !base.IsAbs() || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return errors.New("APP_BASE_URL must be an absolute HTTP(S) URL")
	}
	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()
	for {
		if err := w.processOne(ctx); err != nil && !errors.Is(err, context.Canceled) {
			w.Logger.Error("outbox processing failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
func (w *Worker) processOne(ctx context.Context) error {
	event, err := w.Repo.Claim(ctx)
	if err != nil {
		return err
	}
	if event == nil {
		return nil
	}
	if err = w.dispatch(ctx, *event); err != nil {
		if markErr := w.Repo.Failed(ctx, *event, err); markErr != nil {
			return fmt.Errorf("dispatch event %s: %v; mark failed: %w", event.ID, err, markErr)
		}
		w.Logger.Warn("outbox event delivery failed", "event_id", event.ID, "event_type", event.Type, "attempt", event.Attempts, "error", err)
		return nil
	}
	if err = w.Repo.Delivered(ctx, event.ID); err != nil {
		return err
	}
	w.Logger.Info("outbox event delivered", "event_id", event.ID, "event_type", event.Type)
	return nil
}
func (w *Worker) dispatch(ctx context.Context, event Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var p emailPayload
	if err := json.Unmarshal(event.Payload, &p); err != nil {
		return err
	}
	var token, subject, body, path string
	switch event.Type {
	case "identity.email_verification.requested":
		token = p.VerificationToken
		subject = "Verify your Courverse email"
		path = "/verify-email"
		body = "Welcome to Courverse. Verify your email address using the link below:\n"
	case "identity.password_reset.requested":
		token = p.ResetToken
		subject = "Reset your Courverse password"
		path = "/reset-password"
		body = "A password reset was requested for your Courverse account. Use the link below to choose a new password:\n"
	default:
		return fmt.Errorf("unsupported outbox event type: %s", event.Type)
	}
	if p.Email == "" || token == "" {
		return errors.New("email outbox payload is missing required fields")
	}
	raw, err := security.DecryptOutboxSecret(w.EncryptionSecret, token)
	if err != nil {
		return err
	}
	link := strings.TrimRight(w.AppBaseURL, "/") + path + "?token=" + url.QueryEscape(raw)
	body += link + "\n\nIf you did not request this, you can ignore this email.\n\nCourverse"
	return w.Mailer.Send(p.Email, subject, body)
}

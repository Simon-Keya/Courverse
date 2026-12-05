package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/database"
	"github.com/courverse/courverse-api/internal/mailer"
	"github.com/courverse/courverse-api/internal/outbox"
)

func main() {
	cfg, err := config.Load()
	if err == nil {
		err = cfg.ValidateWorker()
	}
	if err != nil {
		slog.Error("configuration invalid", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	slog.SetDefault(logger)
	smtpClient := &mailer.SMTP{Config: mailer.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, From: cfg.SMTPFrom, RequireTLS: cfg.SMTPRequireTLS}}
	if err = smtpClient.Validate(); err != nil {
		slog.Error("SMTP configuration invalid", "error", err)
		os.Exit(1)
	}
	if cfg.AppBaseURL == "" {
		slog.Error("APP_BASE_URL is required by the outbox worker")
		os.Exit(1)
	}
	if cfg.Env == "production" && !strings.HasPrefix(cfg.AppBaseURL, "https://") {
		slog.Error("APP_BASE_URL must use HTTPS in production")
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	worker := &outbox.Worker{Repo: outbox.NewRepository(pool), Mailer: smtpClient, EncryptionSecret: cfg.OutboxEncryptionSecret, AppBaseURL: cfg.AppBaseURL, PollInterval: cfg.OutboxPollInterval, Logger: logger}
	if err = worker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("outbox worker stopped", "error", err)
		os.Exit(1)
	}
}

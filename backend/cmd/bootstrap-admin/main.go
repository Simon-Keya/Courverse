// bootstrap-admin creates the first verified SUPER_ADMIN account exactly once.
// It is an operator CLI, not an HTTP endpoint. Remove the one-time credentials from
// the deployment environment immediately after successful execution.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/database"
	"github.com/courverse/courverse-api/internal/security"
	"github.com/jackc/pgx/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration invalid", "error", err)
		os.Exit(1)
	}
	email := strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL")))
	username := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_USERNAME"))
	password := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	first := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_FIRST_NAME"))
	last := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_LAST_NAME"))
	if email == "" || !strings.Contains(email, "@") || len(username) < 3 || len(username) > 40 || len(password) < 12 {
		slog.Error("BOOTSTRAP_ADMIN_EMAIL, BOOTSTRAP_ADMIN_USERNAME and a 12+ character BOOTSTRAP_ADMIN_PASSWORD are required")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		fatal(err)
	}
	defer tx.Rollback(ctx)
	var exists bool
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('courverse-first-super-admin'))`)
	if err != nil {
		fatal(err)
	}
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id JOIN users u ON u.id=ur.user_id WHERE r.code='SUPER_ADMIN' AND u.status='ACTIVE')`).Scan(&exists)
	if err != nil {
		fatal(err)
	}
	if exists {
		fatal(errors.New("an active SUPER_ADMIN already exists; bootstrap is disabled"))
	}
	hash, err := security.HashPassword(password, security.ArgonParams{Memory: cfg.ArgonMemory, Iterations: cfg.ArgonIterations, Parallelism: cfg.ArgonParallelism, SaltBytes: cfg.ArgonSaltBytes, KeyBytes: cfg.ArgonKeyBytes})
	if err != nil {
		fatal(err)
	}
	var userID string
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email_normalized=lower(trim($1))`, email).Scan(&userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		fatal(err)
	}
	if userID == "" {
		err = tx.QueryRow(ctx, `INSERT INTO users(email,username,password_hash,first_name,last_name,email_verified_at,status) VALUES($1,$2,$3,$4,$5,now(),'ACTIVE') RETURNING id`, email, username, hash, first, last).Scan(&userID)
		if err != nil {
			fatal(err)
		}
	} else {
		_, err = tx.Exec(ctx, `UPDATE users SET password_hash=$2,username=$3,first_name=$4,last_name=$5,email_verified_at=COALESCE(email_verified_at,now()),status='ACTIVE',updated_at=now() WHERE id=$1`, userID, hash, username, first, last)
		if err != nil {
			fatal(err)
		}
	}
	var roleSeeded bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE code='SUPER_ADMIN')`).Scan(&roleSeeded); err != nil {
		fatal(err)
	}
	if !roleSeeded {
		fatal(errors.New("SUPER_ADMIN role seed is missing"))
	}
	_, err = tx.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='SUPER_ADMIN' ON CONFLICT DO NOTHING`, userID)
	if err != nil {
		fatal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason) VALUES($1,'identity.bootstrap_super_admin','user',$1,'One-time operator bootstrap')`, userID)
	if err != nil {
		fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		fatal(err)
	}
	fmt.Printf("Created/verified first SUPER_ADMIN account: %s\n", email)
}
func fatal(err error) { slog.Error("bootstrap failed", "error", err); os.Exit(1) }

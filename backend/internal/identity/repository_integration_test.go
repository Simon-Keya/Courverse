package identity

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/security"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRefreshRotationAndReuseRevokesTokenFamily(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	var userID string
	email := fmt.Sprintf("stage2-%d@example.test", time.Now().UnixNano())
	username := fmt.Sprintf("stage2-%d", time.Now().UnixNano())
	err = pool.QueryRow(ctx, `INSERT INTO users(email,username,password_hash,email_verified_at) VALUES($1,$2,'test-hash',now()) RETURNING id`, email, username).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM user_roles WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='LEARNER'`, userID); err != nil {
		t.Fatal(err)
	}
	repo := &Repository{DB: pool}
	oldRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	newRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	family, err := security.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	oldID, err := repo.CreateSession(ctx, userID, security.HashToken(oldRaw), family, "integration-test", "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	rotatedUser, newID, err := repo.RotateSession(ctx, security.HashToken(oldRaw), security.HashToken(newRaw), time.Now().Add(time.Hour), "integration-test", "")
	if err != nil {
		t.Fatal(err)
	}
	if rotatedUser.ID != userID || newID == oldID {
		t.Fatal("refresh rotation did not create a replacement session")
	}
	active, err := repo.SessionActive(ctx, newID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("replacement session should be active")
	}
	replayRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = repo.RotateSession(ctx, security.HashToken(oldRaw), security.HashToken(replayRaw), time.Now().Add(time.Hour), "integration-test", ""); err == nil {
		t.Fatal("replayed refresh token should be rejected")
	}
	active, err = repo.SessionActive(ctx, newID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("refresh-token reuse must revoke the entire token family")
	}
}

func TestConcurrentRefreshReplayRevokesReplacementSession(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	var userID string
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,username,password_hash,email_verified_at) VALUES($1,$2,'test-hash',now()) RETURNING id`, "stage2-concurrent-"+suffix+"@example.test", "stage2-concurrent-"+suffix).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM user_roles WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='LEARNER'`, userID); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(pool)
	oldRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	familyID, err := security.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repo.CreateSession(ctx, userID, security.HashToken(oldRaw), familyID, "integration-test", "", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	type result struct {
		user User
		id   string
		err  error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for i := 0; i < 2; i++ {
		go func() {
			newRaw, tokenErr := security.NewOpaqueToken(32)
			if tokenErr != nil {
				results <- result{err: tokenErr}
				return
			}
			<-start
			u, id, rotateErr := repo.RotateSession(ctx, security.HashToken(oldRaw), security.HashToken(newRaw), time.Now().Add(time.Hour), "integration-test", "")
			results <- result{user: u, id: id, err: rotateErr}
		}()
	}
	close(start)

	var successfulID string
	successes, rejected := 0, 0
	for i := 0; i < 2; i++ {
		got := <-results
		switch {
		case got.err == nil:
			successes++
			successfulID = got.id
			if got.user.ID != userID || got.id == "" {
				t.Fatalf("unexpected successful rotation result: %#v", got)
			}
		case errors.Is(got.err, ErrNotFound):
			rejected++
		default:
			t.Fatalf("unexpected concurrent rotation error: %v", got.err)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("expected exactly one rotation and one replay rejection; successes=%d rejected=%d", successes, rejected)
	}
	active, err := repo.SessionActive(ctx, successfulID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("concurrent refresh-token reuse must revoke the replacement session family")
	}
}

func TestRegistrationVerificationAndPasswordResetLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(pool)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	email := "stage2-lifecycle-" + suffix + "@example.test"
	username := "stage2-lifecycle-" + suffix
	verificationRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	verificationHash := security.HashToken(verificationRaw)
	encryptionSecret := "stage2-integration-outbox-encryption-secret"
	encryptedVerification, err := security.EncryptOutboxSecret(encryptionSecret, verificationRaw)
	if err != nil {
		t.Fatal(err)
	}
	password := "Correct-Horse-Battery-Stage2!"
	passwordHash, err := security.HashPassword(password, security.ArgonParams{Memory: 19456, Iterations: 2, Parallelism: 1, SaltBytes: 16, KeyBytes: 32})
	if err != nil {
		t.Fatal(err)
	}
	userID, err := repo.CreateUser(ctx, email, username, passwordHash, "Test", "Learner", verificationHash, encryptedVerification, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM outbox_events WHERE aggregate_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM email_verification_tokens WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM password_reset_tokens WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM user_roles WHERE user_id=$1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()

	unverifiedUser, _, lookupErr := repo.FindByEmail(ctx, email)
	if lookupErr != nil || unverifiedUser.EmailVerifiedAt != nil {
		t.Fatalf("newly registered account should exist but remain unverified: user=%#v err=%v", unverifiedUser, lookupErr)
	}
	if err = repo.VerifyEmail(ctx, verificationHash, time.Now().UTC()); err != nil {
		t.Fatalf("verify email: %v", err)
	}
	user, _, err := repo.FindByEmail(ctx, email)
	if err != nil || user.ID != userID || user.EmailVerifiedAt == nil {
		t.Fatalf("verified user lookup failed: user=%#v err=%v", user, err)
	}

	service := &Service{Repo: repo, Config: config.Config{
		AccessTokenSecret: "stage2-integration-access-secret-32-bytes",
		AccessTokenTTL:    15 * time.Minute, RefreshTokenTTL: 30 * 24 * time.Hour,
		ArgonMemory: 19456, ArgonIterations: 2, ArgonParallelism: 1,
		ArgonSaltBytes: 16, ArgonKeyBytes: 32,
	}}
	login, err := service.Login(ctx, email, password, "integration-test", "127.0.0.1")
	if err != nil {
		t.Fatalf("verified account login failed: %v", err)
	}
	loginActive, err := repo.SessionActive(ctx, login.SessionID, userID)
	if err != nil || !loginActive {
		t.Fatalf("login should create an active session; active=%v err=%v", loginActive, err)
	}
	if err = service.Logout(ctx, login.RefreshToken); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
	loginActive, err = repo.SessionActive(ctx, login.SessionID, userID)
	if err != nil || loginActive {
		t.Fatalf("logout should revoke the login session; active=%v err=%v", loginActive, err)
	}

	refreshRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	familyID, err := security.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	sessionID, err := repo.CreateSession(ctx, userID, security.HashToken(refreshRaw), familyID, "integration-test", "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	active, err := repo.SessionActive(ctx, sessionID, userID)
	if err != nil || !active {
		t.Fatalf("new session should be active; active=%v err=%v", active, err)
	}

	resetRaw, err := security.NewOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	encryptedReset, err := security.EncryptOutboxSecret(encryptionSecret, resetRaw)
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.RequestPasswordReset(ctx, email, security.HashToken(resetRaw), encryptedReset, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("request password reset: %v", err)
	}
	if err = repo.ResetPassword(ctx, security.HashToken(resetRaw), "argon2id-new-test-hash", time.Now().UTC()); err != nil {
		t.Fatalf("reset password: %v", err)
	}
	active, err = repo.SessionActive(ctx, sessionID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("password reset must revoke all existing sessions")
	}
	if err = repo.ResetPassword(ctx, security.HashToken(resetRaw), "another-test-hash", time.Now().UTC()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("password reset token must be single-use; got %v", err)
	}
}

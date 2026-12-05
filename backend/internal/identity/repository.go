package identity

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/courverse/courverse-api/internal/database/dbq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type User struct {
	ID, Email, Username, FirstName, LastName, Role string
	EmailVerifiedAt                                *time.Time
}

type Repository struct {
	DB *pgxpool.Pool
	Q  *dbq.Queries
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db, Q: dbq.New(db)}
}

func (r *Repository) queries() *dbq.Queries {
	if r.Q != nil {
		return r.Q
	}
	// Do not lazily mutate Q: repository methods are called concurrently by
	// HTTP requests, and a first-use assignment here would race.
	return dbq.New(r.DB)
}

func (r *Repository) q(tx pgx.Tx) *dbq.Queries {
	if tx != nil {
		return r.queries().WithTx(tx)
	}
	return r.queries()
}

func (r *Repository) CreateUser(ctx context.Context, email, username, passwordHash, first, last, verificationHash, verificationRaw string, expires time.Time) (string, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	q := r.q(tx)

	id, err := q.CreateUser(ctx, email, username, passwordHash, first, last)
	if err != nil {
		if isUnique(err) {
			return "", ErrConflict
		}
		return "", err
	}
	n, err := q.AssignLearnerRole(ctx, id)
	if err != nil {
		return "", err
	}
	if n != 1 {
		return "", errors.New("LEARNER role seed is missing")
	}
	if err = q.CreateEmailVerificationToken(ctx, id, verificationHash, expires); err != nil {
		return "", err
	}
	payload, _ := json.Marshal(map[string]string{
		"email":                        email,
		"verification_token_encrypted": verificationRaw,
	})
	if err = q.InsertOutboxEvent(ctx, "identity.email_verification.requested", "user", id, payload); err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return id, nil
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (User, string, error) {
	row, err := r.queries().FindActiveUserWithRoleByEmail(ctx, email)
	if err == pgx.ErrNoRows {
		return User{}, "", ErrNotFound
	}
	if err != nil {
		return User{}, "", err
	}
	return User{
		ID: row.ID, Email: row.Email, Username: row.Username,
		FirstName: row.FirstName, LastName: row.LastName, Role: row.Role,
		EmailVerifiedAt: row.EmailVerifiedAt,
	}, row.PasswordHash, nil
}

func (r *Repository) FindUser(ctx context.Context, id string) (User, error) {
	row, err := r.queries().FindActiveUserWithRoleByID(ctx, id)
	if err == pgx.ErrNoRows {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return User{
		ID: row.ID, Email: row.Email, Username: row.Username,
		FirstName: row.FirstName, LastName: row.LastName, Role: row.Role,
		EmailVerifiedAt: row.EmailVerifiedAt,
	}, nil
}

func (r *Repository) VerifyEmail(ctx context.Context, tokenHash string, now time.Time) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := r.q(tx)
	uid, err := q.ConsumeEmailVerificationToken(ctx, tokenHash, now)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err = q.MarkEmailVerified(ctx, uid, now); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) CreateSession(ctx context.Context, userID, refreshHash, familyID, ua, ip string, expires time.Time) (string, error) {
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	return r.queries().CreateRefreshSession(ctx, userID, refreshHash, familyID, ua, ipPtr, expires)
}

func (r *Repository) RotateSession(ctx context.Context, oldHash, newHash string, newExpiry time.Time, ua, ip string) (User, string, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return User{}, "", err
	}
	defer tx.Rollback(ctx)
	q := r.q(tx)

	sess, err := q.GetSessionForRotation(ctx, oldHash)
	if err == pgx.ErrNoRows {
		return User{}, "", ErrNotFound
	}
	if err != nil {
		return User{}, "", err
	}
	// A known refresh token that has already been rotated is a replay. Revoke
	// every session in its family while holding the original session row lock.
	// This also serialises concurrent refresh attempts using the same token.
	if sess.RevokedAt != nil {
		if err = q.RevokeTokenFamily(ctx, sess.TokenFamilyID); err != nil {
			return User{}, "", err
		}
		if err = tx.Commit(ctx); err != nil {
			return User{}, "", err
		}
		return User{}, "", ErrNotFound
	}
	if !sess.ExpiresAt.After(time.Now().UTC()) {
		if err = q.RevokeSessionByID(ctx, sess.ID, nil); err != nil {
			return User{}, "", err
		}
		if err = tx.Commit(ctx); err != nil {
			return User{}, "", err
		}
		return User{}, "", ErrNotFound
	}

	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	} else if sess.IPAddress != nil {
		ipPtr = sess.IPAddress
	}
	agent := ua
	if agent == "" && sess.UserAgent != nil {
		agent = *sess.UserAgent
	}
	newID, err := q.CreateRefreshSession(ctx, sess.UserID, newHash, sess.TokenFamilyID, agent, ipPtr, newExpiry)
	if err != nil {
		return User{}, "", err
	}
	if err = q.RevokeSessionByID(ctx, sess.ID, &newID); err != nil {
		return User{}, "", err
	}

	row, err := q.FindActiveUserWithRoleByID(ctx, sess.UserID)
	if err != nil {
		return User{}, "", err
	}
	if row.EmailVerifiedAt == nil {
		return User{}, "", ErrNotFound
	}
	if err = tx.Commit(ctx); err != nil {
		return User{}, "", err
	}
	return User{
		ID: row.ID, Email: row.Email, Username: row.Username,
		FirstName: row.FirstName, LastName: row.LastName, Role: row.Role,
		EmailVerifiedAt: row.EmailVerifiedAt,
	}, newID, nil
}

func (r *Repository) RevokeSession(ctx context.Context, hash string) error {
	return r.queries().RevokeRefreshSession(ctx, hash)
}

func (r *Repository) SessionActive(ctx context.Context, id, userID string) (bool, error) {
	return r.queries().IsSessionActive(ctx, id, userID)
}

func (r *Repository) RequestPasswordReset(ctx context.Context, email, tokenHash, tokenRaw string, expires time.Time) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := r.q(tx)

	uid, err := q.FindActiveUserIDByEmail(ctx, email)
	if err == pgx.ErrNoRows {
		// Do not reveal whether the account exists.
		return tx.Commit(ctx)
	}
	if err != nil {
		return err
	}
	if err = q.CreatePasswordResetToken(ctx, uid, tokenHash, expires); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]string{
		"email":                 email,
		"reset_token_encrypted": tokenRaw,
	})
	if err = q.InsertOutboxEvent(ctx, "identity.password_reset.requested", "user", uid, payload); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) ResetPassword(ctx context.Context, tokenHash, passwordHash string, now time.Time) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := r.q(tx)

	uid, err := q.ConsumePasswordResetToken(ctx, tokenHash, now)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	n, err := q.UpdateUserPassword(ctx, uid, passwordHash, now)
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	if err = q.RevokeAllUserSessions(ctx, uid); err != nil {
		return err
	}
	if err = q.InsertAuditLog(ctx, uid, "identity.password_reset", "user", uid, "Password reset completed"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	return r.queries().HasPermission(ctx, userID, permission)
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, userID, passwordHash string) error {
	n, err := r.queries().UpdateUserPassword(ctx, userID, passwordHash, time.Now().UTC())
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeAllSessions(ctx context.Context, userID string) error {
	return r.queries().RevokeAllUserSessions(ctx, userID)
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// Package dbq is a hand-written query layer that mirrors the SQLC query definitions
// in db/queries/*.sql. It exists so Stage 2 repositories can stop embedding raw SQL
// while the real sqlc-generated package is unavailable in this environment.
//
// When sqlc generate is run successfully, replace usages of dbq with the generated
// package internal/database/generated (dbgen) and delete this package.
package dbq

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX matches the surface used by both *pgxpool.Pool and pgx.Tx.
type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Queries struct{ db DBTX }

func New(db DBTX) *Queries { return &Queries{db: db} }

func (q *Queries) WithTx(tx pgx.Tx) *Queries { return &Queries{db: tx} }

// ---------- identity ----------

type ActiveUserByEmailRow struct {
	ID              string
	Email           string
	Username        string
	FirstName       string
	LastName        string
	PasswordHash    string
	EmailVerifiedAt *time.Time
}

func (q *Queries) FindActiveUserByEmail(ctx context.Context, email string) (ActiveUserByEmailRow, error) {
	var r ActiveUserByEmailRow
	err := q.db.QueryRow(ctx, `
		SELECT u.id, u.email, COALESCE(u.username, '') AS username,
		       COALESCE(u.first_name, '') AS first_name,
		       COALESCE(u.last_name, '') AS last_name,
		       u.password_hash, u.email_verified_at
		FROM users u
		WHERE u.email_normalized = lower(trim($1)) AND u.status = 'ACTIVE'`, email).
		Scan(&r.ID, &r.Email, &r.Username, &r.FirstName, &r.LastName, &r.PasswordHash, &r.EmailVerifiedAt)
	return r, err
}

type ActiveUserWithRoleRow struct {
	ID              string
	Email           string
	Username        string
	FirstName       string
	LastName        string
	PasswordHash    string
	EmailVerifiedAt *time.Time
	Role            string
}

func (q *Queries) FindActiveUserWithRoleByEmail(ctx context.Context, email string) (ActiveUserWithRoleRow, error) {
	var r ActiveUserWithRoleRow
	err := q.db.QueryRow(ctx, `
		SELECT u.id, u.email, COALESCE(u.username, '') AS username,
		       COALESCE(u.first_name, '') AS first_name,
		       COALESCE(u.last_name, '') AS last_name,
		       u.password_hash, u.email_verified_at,
		       COALESCE((
		         SELECT ro.code FROM user_roles ur
		         JOIN roles ro ON ro.id = ur.role_id
		         WHERE ur.user_id = u.id
		         ORDER BY CASE ro.code
		           WHEN 'SUPER_ADMIN' THEN 0 WHEN 'ADMIN' THEN 1
		           WHEN 'COURSE_REVIEWER' THEN 2 WHEN 'COURSE_AUTHOR' THEN 3
		           WHEN 'SUPPORT' THEN 4 ELSE 5 END
		         LIMIT 1
		       ), 'LEARNER') AS role
		FROM users u
		WHERE u.email_normalized = lower(trim($1)) AND u.status = 'ACTIVE'`, email).
		Scan(&r.ID, &r.Email, &r.Username, &r.FirstName, &r.LastName, &r.PasswordHash, &r.EmailVerifiedAt, &r.Role)
	return r, err
}

type ActiveUserWithRoleByIDRow struct {
	ID              string
	Email           string
	Username        string
	FirstName       string
	LastName        string
	EmailVerifiedAt *time.Time
	Role            string
}

func (q *Queries) FindActiveUserWithRoleByID(ctx context.Context, userID string) (ActiveUserWithRoleByIDRow, error) {
	var r ActiveUserWithRoleByIDRow
	err := q.db.QueryRow(ctx, `
		SELECT u.id, u.email, COALESCE(u.username, '') AS username,
		       COALESCE(u.first_name, '') AS first_name,
		       COALESCE(u.last_name, '') AS last_name,
		       u.email_verified_at,
		       COALESCE((
		         SELECT ro.code FROM user_roles ur
		         JOIN roles ro ON ro.id = ur.role_id
		         WHERE ur.user_id = u.id
		         ORDER BY CASE ro.code
		           WHEN 'SUPER_ADMIN' THEN 0 WHEN 'ADMIN' THEN 1
		           WHEN 'COURSE_REVIEWER' THEN 2 WHEN 'COURSE_AUTHOR' THEN 3
		           WHEN 'SUPPORT' THEN 4 ELSE 5 END
		         LIMIT 1
		       ), 'LEARNER') AS role
		FROM users u
		WHERE u.id = $1 AND u.status = 'ACTIVE'`, userID).
		Scan(&r.ID, &r.Email, &r.Username, &r.FirstName, &r.LastName, &r.EmailVerifiedAt, &r.Role)
	return r, err
}

func (q *Queries) CreateUser(ctx context.Context, email, username, passwordHash, firstName, lastName string) (string, error) {
	var id string
	err := q.db.QueryRow(ctx, `
		INSERT INTO users(email, username, password_hash, first_name, last_name)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`, email, username, passwordHash, firstName, lastName).Scan(&id)
	return id, err
}

func (q *Queries) AssignLearnerRole(ctx context.Context, userID string) (int64, error) {
	tag, err := q.db.Exec(ctx, `
		INSERT INTO user_roles(user_id, role_id)
		SELECT $1, id FROM roles WHERE code = 'LEARNER'
		ON CONFLICT DO NOTHING`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (q *Queries) CreateEmailVerificationToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO email_verification_tokens(user_id, token_hash, expires_at)
		VALUES ($1,$2,$3)`, userID, tokenHash, expiresAt)
	return err
}

func (q *Queries) CreateRefreshSession(ctx context.Context, userID, refreshTokenHash, tokenFamilyID, userAgent string, ipAddress *string, expiresAt time.Time) (string, error) {
	var id string
	err := q.db.QueryRow(ctx, `
		INSERT INTO sessions(user_id, refresh_token_hash, token_family_id, user_agent, ip_address, expires_at, last_used_at)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')::inet,$6,now()) RETURNING id`,
		userID, refreshTokenHash, tokenFamilyID, userAgent, deref(ipAddress), expiresAt).Scan(&id)
	return id, err
}

func (q *Queries) RevokeRefreshSession(ctx context.Context, refreshTokenHash string) error {
	_, err := q.db.Exec(ctx, `
		UPDATE sessions SET revoked_at = COALESCE(revoked_at, now())
		WHERE refresh_token_hash = $1`, refreshTokenHash)
	return err
}

func (q *Queries) RevokeAllUserSessions(ctx context.Context, userID string) error {
	_, err := q.db.Exec(ctx, `
		UPDATE sessions SET revoked_at = COALESCE(revoked_at, now())
		WHERE user_id = $1`, userID)
	return err
}

func (q *Queries) IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	var ok bool
	err := q.db.QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1 FROM sessions s
		  JOIN users u ON u.id = s.user_id
		  WHERE s.id = $1 AND s.user_id = $2
		    AND s.revoked_at IS NULL AND s.expires_at > now()
		    AND u.status = 'ACTIVE'
		)`, sessionID, userID).Scan(&ok)
	return ok, err
}

func (q *Queries) ConsumeEmailVerificationToken(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	var userID string
	err := q.db.QueryRow(ctx, `
		UPDATE email_verification_tokens
		SET consumed_at = $2
		WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > $2
		RETURNING user_id`, tokenHash, now).Scan(&userID)
	return userID, err
}

func (q *Queries) MarkEmailVerified(ctx context.Context, userID string, now time.Time) error {
	_, err := q.db.Exec(ctx, `
		UPDATE users
		SET email_verified_at = COALESCE(email_verified_at, $2), updated_at = $2
		WHERE id = $1`, userID, now)
	return err
}

func (q *Queries) FindActiveUserIDByEmail(ctx context.Context, email string) (string, error) {
	var id string
	err := q.db.QueryRow(ctx, `
		SELECT id FROM users
		WHERE email_normalized = lower(trim($1)) AND status = 'ACTIVE'`, email).Scan(&id)
	return id, err
}

func (q *Queries) CreatePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO password_reset_tokens(user_id, token_hash, expires_at)
		VALUES ($1,$2,$3)`, userID, tokenHash, expiresAt)
	return err
}

func (q *Queries) ConsumePasswordResetToken(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	var userID string
	err := q.db.QueryRow(ctx, `
		UPDATE password_reset_tokens
		SET consumed_at = $2
		WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > $2
		RETURNING user_id`, tokenHash, now).Scan(&userID)
	return userID, err
}

func (q *Queries) UpdateUserPassword(ctx context.Context, userID, passwordHash string, now time.Time) (int64, error) {
	tag, err := q.db.Exec(ctx, `
		UPDATE users SET password_hash = $2, updated_at = $3
		WHERE id = $1 AND status = 'ACTIVE'`, userID, passwordHash, now)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (q *Queries) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	var ok bool
	err := q.db.QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1 FROM user_roles ur
		  JOIN role_permissions rp ON rp.role_id = ur.role_id
		  JOIN permissions p ON p.id = rp.permission_id
		  WHERE ur.user_id = $1 AND p.code = $2
		)`, userID, permission).Scan(&ok)
	return ok, err
}

func (q *Queries) InsertAuditLog(ctx context.Context, actorUserID, action, resourceType, resourceID, reason string) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO audit_logs(actor_user_id, action, resource_type, resource_id, reason)
		VALUES ($1,$2,$3,$4,$5)`, actorUserID, action, resourceType, resourceID, reason)
	return err
}

type SessionForRotationRow struct {
	ID            string
	UserID        string
	TokenFamilyID string
	UserAgent     *string
	IPAddress     *string
	ExpiresAt     time.Time
	RevokedAt     *time.Time
}

func (q *Queries) GetSessionForRotation(ctx context.Context, refreshTokenHash string) (SessionForRotationRow, error) {
	var r SessionForRotationRow
	err := q.db.QueryRow(ctx, `
		SELECT id, user_id, token_family_id, user_agent, host(ip_address)::text, expires_at, revoked_at
		FROM sessions
		WHERE refresh_token_hash = $1
		FOR UPDATE`, refreshTokenHash).
		Scan(&r.ID, &r.UserID, &r.TokenFamilyID, &r.UserAgent, &r.IPAddress, &r.ExpiresAt, &r.RevokedAt)
	return r, err
}

func (q *Queries) RevokeTokenFamily(ctx context.Context, familyID string) error {
	_, err := q.db.Exec(ctx, `
		UPDATE sessions SET revoked_at = COALESCE(revoked_at, now()), last_used_at = now()
		WHERE token_family_id = $1 AND revoked_at IS NULL`, familyID)
	return err
}

func (q *Queries) RevokeSessionByID(ctx context.Context, sessionID string, replacedBy *string) error {
	_, err := q.db.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = now(), replaced_by_session_id = $2, last_used_at = now()
		WHERE id = $1`, sessionID, replacedBy)
	return err
}

func (q *Queries) InsertOutboxEvent(ctx context.Context, eventType, aggregateType, aggregateID string, payload []byte) error {
	_, err := q.db.Exec(ctx, `
		INSERT INTO outbox_events(event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1,$2,$3,$4)`, eventType, aggregateType, aggregateID, payload)
	return err
}

// ---------- outbox worker ----------

func (q *Queries) ExpireStaleOutboxLeases(ctx context.Context) error {
	_, err := q.db.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'PENDING', locked_at = NULL, available_at = now(),
		    last_error = 'worker lease expired'
		WHERE status = 'PROCESSING' AND locked_at < now() - interval '5 minutes'`)
	return err
}

type ClaimedOutboxEvent struct {
	ID       string
	Type     string
	Payload  []byte
	Attempts int
}

func (q *Queries) ClaimOutboxEvent(ctx context.Context) (ClaimedOutboxEvent, error) {
	var e ClaimedOutboxEvent
	err := q.db.QueryRow(ctx, `
		WITH candidate AS (
		  SELECT id FROM outbox_events
		  WHERE status = 'PENDING' AND available_at <= now()
		  ORDER BY available_at, created_at
		  FOR UPDATE SKIP LOCKED
		  LIMIT 1
		)
		UPDATE outbox_events e
		SET status = 'PROCESSING', locked_at = now(), attempts = e.attempts + 1
		FROM candidate c
		WHERE e.id = c.id
		RETURNING e.id, e.event_type, e.payload, e.attempts`).
		Scan(&e.ID, &e.Type, &e.Payload, &e.Attempts)
	return e, err
}

func (q *Queries) MarkOutboxDelivered(ctx context.Context, id string) (int64, error) {
	tag, err := q.db.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'DELIVERED', delivered_at = now(), locked_at = NULL,
		    last_error = NULL, payload = '{}'::jsonb
		WHERE id = $1 AND status = 'PROCESSING'`, id)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (q *Queries) MarkOutboxFailed(ctx context.Context, id string, dead bool, availableAt time.Time, lastError string) (int64, error) {
	tag, err := q.db.Exec(ctx, `
		UPDATE outbox_events
		SET status = CASE WHEN $2 THEN 'DEAD'::outbox_status ELSE 'PENDING'::outbox_status END,
		    available_at = $3, locked_at = NULL, last_error = $4
		WHERE id = $1 AND status = 'PROCESSING'`, id, dead, availableAt, lastError)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Ensure pool satisfies DBTX at compile time.
var _ DBTX = (*pgxpool.Pool)(nil)

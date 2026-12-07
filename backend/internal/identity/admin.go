package identity

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

var ErrForbidden = errors.New("identity administration operation is not permitted")
var ErrInvalid = errors.New("invalid identity administration input")

// UpdateUserStatus applies guarded account-state changes and records an audit event atomically.
func (r *Repository) UpdateUserStatus(ctx context.Context, actorID, targetID, status, reason string) error {
	status = strings.ToUpper(strings.TrimSpace(status))
	reason = strings.TrimSpace(reason)
	if status != "ACTIVE" && status != "SUSPENDED" && status != "DEACTIVATED" {
		return ErrInvalid
	}
	if reason == "" || len(reason) > 500 {
		return ErrInvalid
	}
	if actorID == targetID {
		return ErrForbidden
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var oldStatus string
	var targetIsSuper bool
	err = tx.QueryRow(ctx, `SELECT u.status,EXISTS(SELECT 1 FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=u.id AND ro.code='SUPER_ADMIN') FROM users u WHERE u.id=$1 FOR UPDATE`, targetID).Scan(&oldStatus, &targetIsSuper)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if targetIsSuper {
		var actorIsSuper bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=$1 AND ro.code='SUPER_ADMIN')`, actorID).Scan(&actorIsSuper); err != nil {
			return err
		}
		if !actorIsSuper {
			return ErrForbidden
		}
	}
	if oldStatus == status {
		return tx.Commit(ctx)
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET status=$2,updated_at=now() WHERE id=$1`, targetID, status); err != nil {
		return err
	}
	if status != "ACTIVE" {
		if _, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE user_id=$1 AND revoked_at IS NULL`, targetID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason,before_state,after_state) VALUES($1,'admin.user.status_changed','user',$2,$3,jsonb_build_object('status',$4::text),jsonb_build_object('status',$5::text))`, actorID, targetID, reason, oldStatus, status); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ReplaceUserRoles atomically replaces a user's assigned roles. SUPER_ADMIN grants are
// restricted to an existing SUPER_ADMIN, and an actor cannot change their own roles.
func (r *Repository) ReplaceUserRoles(ctx context.Context, actorID, targetID string, roleCodes []string, reason string) error {
	if actorID == targetID {
		return ErrForbidden
	}
	if len(roleCodes) == 0 || strings.TrimSpace(reason) == "" || len(strings.TrimSpace(reason)) > 500 {
		return ErrInvalid
	}
	codes := make([]string, 0, len(roleCodes))
	seen := map[string]bool{}
	for _, code := range roleCodes {
		code = strings.ToUpper(strings.TrimSpace(code))
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		return ErrInvalid
	}
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Lock actor and target account rows in a stable order. All role-replacement
	// operations take these locks, preventing concurrent privilege changes from
	// racing the authorization decision made inside this transaction.
	lockedUsers := make(map[string]string, 2)
	rows, lockErr := tx.Query(ctx, `SELECT id,status FROM users WHERE id=$1 OR id=$2 ORDER BY id FOR UPDATE`, actorID, targetID)
	if lockErr != nil {
		return lockErr
	}
	for rows.Next() {
		var id, status string
		if scanErr := rows.Scan(&id, &status); scanErr != nil {
			rows.Close()
			return scanErr
		}
		lockedUsers[id] = status
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		rows.Close()
		return rowsErr
	}
	rows.Close()
	if len(lockedUsers) != 2 {
		return ErrNotFound
	}
	if lockedUsers[actorID] != "ACTIVE" {
		return ErrForbidden
	}
	var actorIsSuper bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=$1 AND ro.code='SUPER_ADMIN')`, actorID).Scan(&actorIsSuper); err != nil {
		return err
	}
	if seen["SUPER_ADMIN"] && !actorIsSuper {
		return ErrForbidden
	}
	var targetIsSuper bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=$1 AND ro.code='SUPER_ADMIN')`, targetID).Scan(&targetIsSuper); err != nil {
		return err
	}
	if targetIsSuper && !actorIsSuper {
		return ErrForbidden
	}
	var oldCodes []string
	if err = tx.QueryRow(ctx, `SELECT COALESCE(array_agg(ro.code ORDER BY ro.code),'{}') FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=$1`, targetID).Scan(&oldCodes); err != nil {
		return err
	}
	var found int64
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM roles WHERE code=ANY($1::text[])`, codes).Scan(&found); err != nil {
		return err
	}
	if found != int64(len(codes)) {
		return ErrInvalid
	}
	if _, err = tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1`, targetID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO user_roles(user_id,role_id,assigned_by) SELECT $1,id,$2 FROM roles WHERE code=ANY($3::text[])`, targetID, actorID, codes); err != nil {
		return err
	}
	// Role changes invalidate existing sessions so the affected user must
	// authenticate again and receive a fresh frontend role context.
	if _, err = tx.Exec(ctx, `UPDATE sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE user_id=$1 AND revoked_at IS NULL`, targetID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,resource_type,resource_id,reason,before_state,after_state) VALUES($1,'admin.user.roles_replaced','user',$2,$3,jsonb_build_object('roles',$4::text[]),jsonb_build_object('roles',$5::text[]))`, actorID, targetID, strings.TrimSpace(reason), oldCodes, codes); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

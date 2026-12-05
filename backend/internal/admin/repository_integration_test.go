package admin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/courverse/courverse-api/internal/identity"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAdminStatusChangeRevokesSessionsAndAudits(t *testing.T) {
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
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var actor, target string
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-actor-"+suffix+"@example.test").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-target-"+suffix+"@example.test").Scan(&target); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id=$1 OR resource_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM sessions WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1 OR id=$2`, actor, target)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='ADMIN'`, actor); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO sessions(user_id,refresh_token_hash,token_family_id,expires_at) VALUES($1,$2,gen_random_uuid(),now()+interval '1 day')`, target, "admin-session-"+suffix); err != nil {
		t.Fatal(err)
	}
	repo := identity.NewRepository(pool)
	if err = repo.UpdateUserStatus(ctx, actor, target, "SUSPENDED", "policy review"); err != nil {
		t.Fatal(err)
	}
	var status string
	var active int
	if err = pool.QueryRow(ctx, `SELECT status FROM users WHERE id=$1`, target).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "SUSPENDED" {
		t.Fatalf("status=%s, want SUSPENDED", status)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id=$1 AND revoked_at IS NULL`, target).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatalf("expected sessions to be revoked, found %d active", active)
	}
	var auditCount int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE actor_user_id=$1 AND resource_id=$2 AND action='admin.user.status_changed'`, actor, target).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("expected one audit record, got %d", auditCount)
	}
}

func TestAdminCannotGrantSuperAdminRole(t *testing.T) {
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
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var actor, target string
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-role-actor-"+suffix+"@example.test").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-role-target-"+suffix+"@example.test").Scan(&target); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id=$1 OR resource_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1 OR id=$2`, actor, target)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='ADMIN'`, actor); err != nil {
		t.Fatal(err)
	}
	err = identity.NewRepository(pool).ReplaceUserRoles(ctx, actor, target, []string{"SUPER_ADMIN"}, "privilege escalation test")
	if !errors.Is(err, identity.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestSuperAdminCanReplaceRolesAndAudit(t *testing.T) {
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
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var actor, target string
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-super-actor-"+suffix+"@example.test").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-super-target-"+suffix+"@example.test").Scan(&target); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id=$1 OR resource_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM sessions WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1 OR id=$2`, actor, target)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='SUPER_ADMIN'`, actor); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO sessions(user_id,refresh_token_hash,token_family_id,expires_at) VALUES($1,$2,gen_random_uuid(),now()+interval '1 day')`, target, "admin-role-session-"+suffix); err != nil {
		t.Fatal(err)
	}
	if err = identity.NewRepository(pool).ReplaceUserRoles(ctx, actor, target, []string{"COURSE_AUTHOR"}, "assign course author role"); err != nil {
		t.Fatal(err)
	}
	var activeSessions int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id=$1 AND revoked_at IS NULL`, target).Scan(&activeSessions); err != nil {
		t.Fatal(err)
	}
	if activeSessions != 0 {
		t.Fatalf("role change should revoke target sessions; found %d active", activeSessions)
	}
	var roleCount, auditCount int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM user_roles ur JOIN roles ro ON ro.id=ur.role_id WHERE ur.user_id=$1 AND ro.code='COURSE_AUTHOR' AND ur.assigned_by=$2`, target, actor).Scan(&roleCount); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE actor_user_id=$1 AND resource_id=$2 AND action='admin.user.roles_replaced'`, actor, target).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if roleCount != 1 || auditCount != 1 {
		t.Fatalf("expected assigned role and audit record; roleCount=%d auditCount=%d", roleCount, auditCount)
	}
}

func TestAdminCannotChangeSuperAdminStatus(t *testing.T) {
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
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var actor, target string
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-status-actor-"+suffix+"@example.test").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, "admin-status-super-"+suffix+"@example.test").Scan(&target); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id=$1 OR resource_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 OR user_id=$2`, actor, target)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1 OR id=$2`, actor, target)
	}()
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='ADMIN'`, actor); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,id FROM roles WHERE code='SUPER_ADMIN'`, target); err != nil {
		t.Fatal(err)
	}
	err = identity.NewRepository(pool).UpdateUserStatus(ctx, actor, target, "SUSPENDED", "attempted protected account change")
	if !errors.Is(err, identity.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

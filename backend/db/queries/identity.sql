-- name: FindActiveUserByEmail :one
SELECT u.id, u.email, COALESCE(u.username, '') AS username,
       COALESCE(u.first_name, '') AS first_name,
       COALESCE(u.last_name, '') AS last_name,
       u.password_hash, u.email_verified_at
FROM users u
WHERE u.email_normalized = lower(trim(sqlc.arg(email)))
  AND u.status = 'ACTIVE';

-- name: FindActiveUserByID :one
SELECT id, email, COALESCE(username, '') AS username,
       COALESCE(first_name, '') AS first_name,
       COALESCE(last_name, '') AS last_name, email_verified_at
FROM users WHERE id = sqlc.arg(user_id) AND status = 'ACTIVE';

-- name: FindActiveUserWithRoleByEmail :one
SELECT u.id, u.email, COALESCE(u.username, '') AS username,
       COALESCE(u.first_name, '') AS first_name,
       COALESCE(u.last_name, '') AS last_name,
       u.password_hash, u.email_verified_at,
       COALESCE((
         SELECT ro.code FROM user_roles ur
         JOIN roles ro ON ro.id = ur.role_id
         WHERE ur.user_id = u.id
         ORDER BY CASE ro.code
           WHEN 'SUPER_ADMIN' THEN 0
           WHEN 'ADMIN' THEN 1
           WHEN 'COURSE_REVIEWER' THEN 2
           WHEN 'COURSE_AUTHOR' THEN 3
           WHEN 'SUPPORT' THEN 4
           ELSE 5
         END
         LIMIT 1
       ), 'LEARNER') AS role
FROM users u
WHERE u.email_normalized = lower(trim(sqlc.arg(email)))
  AND u.status = 'ACTIVE';

-- name: FindActiveUserWithRoleByID :one
SELECT u.id, u.email, COALESCE(u.username, '') AS username,
       COALESCE(u.first_name, '') AS first_name,
       COALESCE(u.last_name, '') AS last_name,
       u.email_verified_at,
       COALESCE((
         SELECT ro.code FROM user_roles ur
         JOIN roles ro ON ro.id = ur.role_id
         WHERE ur.user_id = u.id
         ORDER BY CASE ro.code
           WHEN 'SUPER_ADMIN' THEN 0
           WHEN 'ADMIN' THEN 1
           WHEN 'COURSE_REVIEWER' THEN 2
           WHEN 'COURSE_AUTHOR' THEN 3
           WHEN 'SUPPORT' THEN 4
           ELSE 5
         END
         LIMIT 1
       ), 'LEARNER') AS role
FROM users u
WHERE u.id = sqlc.arg(user_id) AND u.status = 'ACTIVE';

-- name: CreateUser :one
INSERT INTO users(email, username, password_hash, first_name, last_name)
VALUES (sqlc.arg(email), sqlc.arg(username), sqlc.arg(password_hash), sqlc.arg(first_name), sqlc.arg(last_name))
RETURNING id;

-- name: AssignLearnerRole :execrows
INSERT INTO user_roles(user_id, role_id)
SELECT sqlc.arg(user_id), id FROM roles WHERE code = 'LEARNER'
ON CONFLICT DO NOTHING;

-- name: CreateEmailVerificationToken :exec
INSERT INTO email_verification_tokens(user_id, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- name: CreateRefreshSession :one
INSERT INTO sessions(user_id, refresh_token_hash, token_family_id, user_agent, ip_address, expires_at, last_used_at)
VALUES (sqlc.arg(user_id), sqlc.arg(refresh_token_hash), sqlc.arg(token_family_id),
        sqlc.arg(user_agent), sqlc.narg(ip_address)::inet, sqlc.arg(expires_at), now())
RETURNING id;

-- name: RevokeRefreshSession :exec
UPDATE sessions SET revoked_at = COALESCE(revoked_at, now())
WHERE refresh_token_hash = sqlc.arg(refresh_token_hash);

-- name: RevokeAllUserSessions :exec
UPDATE sessions SET revoked_at = COALESCE(revoked_at, now())
WHERE user_id = sqlc.arg(user_id);

-- name: IsSessionActive :one
SELECT EXISTS (
  SELECT 1 FROM sessions s
  JOIN users u ON u.id = s.user_id
  WHERE s.id = sqlc.arg(session_id)
    AND s.user_id = sqlc.arg(user_id)
    AND s.revoked_at IS NULL
    AND s.expires_at > now()
    AND u.status = 'ACTIVE'
);

-- name: ConsumeEmailVerificationToken :one
UPDATE email_verification_tokens
SET consumed_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash)
  AND consumed_at IS NULL
  AND expires_at > sqlc.arg(now)
RETURNING user_id;

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified_at = COALESCE(email_verified_at, sqlc.arg(now)),
    updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(user_id);

-- name: ConsumePasswordResetToken :one
UPDATE password_reset_tokens
SET consumed_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash)
  AND consumed_at IS NULL
  AND expires_at > sqlc.arg(now)
RETURNING user_id;

-- name: UpdateUserPassword :execrows
UPDATE users
SET password_hash = sqlc.arg(password_hash), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(user_id) AND status = 'ACTIVE';

-- name: CreatePasswordResetToken :exec
INSERT INTO password_reset_tokens(user_id, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- name: FindActiveUserIDByEmail :one
SELECT id FROM users
WHERE email_normalized = lower(trim(sqlc.arg(email))) AND status = 'ACTIVE';

-- name: HasPermission :one
SELECT EXISTS (
  SELECT 1 FROM user_roles ur
  JOIN role_permissions rp ON rp.role_id = ur.role_id
  JOIN permissions p ON p.id = rp.permission_id
  WHERE ur.user_id = sqlc.arg(user_id) AND p.code = sqlc.arg(permission)
);

-- name: InsertAuditLog :exec
INSERT INTO audit_logs(actor_user_id, action, resource_type, resource_id, reason)
VALUES (sqlc.arg(actor_user_id), sqlc.arg(action), sqlc.arg(resource_type), sqlc.arg(resource_id), sqlc.arg(reason));

-- name: GetSessionForRotation :one
SELECT id, user_id, token_family_id, user_agent, host(ip_address)::text AS ip_address, expires_at, revoked_at
FROM sessions
WHERE refresh_token_hash = sqlc.arg(refresh_token_hash)
FOR UPDATE;

-- name: RevokeTokenFamily :exec
UPDATE sessions
SET revoked_at = COALESCE(revoked_at, now()), last_used_at = now()
WHERE token_family_id = sqlc.arg(token_family_id) AND revoked_at IS NULL;

-- name: RevokeSessionByID :exec
UPDATE sessions
SET revoked_at = now(), replaced_by_session_id = sqlc.narg(replaced_by_session_id), last_used_at = now()
WHERE id = sqlc.arg(session_id);

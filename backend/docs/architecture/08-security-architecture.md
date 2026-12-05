# 08 — Security architecture

## Authentication/session model

- Password hashing: Argon2id with parameters benchmarked on deployment hardware.
- Email verification required before normal learner access; define restricted unverified state.
- Access token short-lived; refresh session stored hashed server-side and rotated on every refresh.
- Refresh reuse detection revokes the affected token family/session and records a security event.
- Refresh token is held in Secure HttpOnly cookie, not localStorage/sessionStorage.
- Logout revokes current session; logout-all revokes all user sessions.
- Password reset tokens are random, hashed at rest, single-use and short-lived.
- Optional MFA can be added with TOTP and recovery codes; do not block initial architecture on it unless launch policy requires it.

## Authorisation

RBAC roles map to permissions; course assignments scope author/reviewer actions. Every endpoint performs server-side permission and resource-scope checks. Frontend middleware and hidden buttons are not security boundaries.

## Key threat controls

| Threat | Control |
|---|---|
| IDOR | Query resources scoped to authenticated user/course assignment; test cross-user IDs |
| Assessment answer leakage | Separate answer-key tables and learner response DTOs; automated serialization tests |
| Fake payment callback | Verify provider credentials/signature where available, validate merchant/request identifiers, amount, currency and order mapping; reconcile with provider API |
| Duplicate callback | Unique provider event/transaction ID, idempotent state machine and transaction |
| CSRF | SameSite cookies plus CSRF token/origin checks for cookie-authenticated unsafe requests |
| Brute force | IP/account rate limits, progressive delay and alerting |
| File upload abuse | Signed uploads, MIME sniffing, size limits, extension allowlist, malware scanning where feasible, private bucket by default |
| Privilege escalation | Permission checks on server, deny-by-default, audit sensitive role changes |
| Secret exposure | Environment/secret manager, never `NEXT_PUBLIC_*`, rotate provider credentials |
| SQL injection | sqlc/parameterised SQL; no string-built queries from user input |

## Payment state machine

`CREATED → PENDING → SUCCEEDED | FAILED | CANCELLED | EXPIRED`; refunds are separate records. Do not allow arbitrary backwards transitions. Provider callbacks are evidence, but for ambiguous cases reconcile against provider transaction status before fulfilment.

## Audit

Record staff role/permission changes, course review/publication, manual completion corrections, payment reconciliation overrides, certificate revocation/reissue and account security events. Audit rows are append-only to normal application roles.

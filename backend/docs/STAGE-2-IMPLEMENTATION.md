# Stage 2 — Implementation notes and acceptance

## 1. Process architecture

The API is a single Go process. `cmd/api` loads configuration, creates a JSON `slog` logger, opens the PostgreSQL pool, composes the router and starts an HTTP server with explicit read/write/idle timeouts and graceful shutdown. The router is the composition root for the current identity module. Feature handlers must not construct their own global database connections.

## 2. Configuration policy

Configuration is read from environment variables and validated before the server starts. Database URL and a 32-character minimum access-token secret are mandatory. Production refuses insecure cookies and wildcard CORS. Argon2id settings have lower and upper bounds to avoid weak configuration and unbounded resource consumption.

Secrets must be injected by the deployment environment. Never put production secrets in `.env.example`, Docker images, frontend `NEXT_PUBLIC_*` variables or source control.

## 3. Database policy

- PostgreSQL is the system of record.
- pgxpool is created once and shared by repositories.
- Migrations are immutable after release; changes are new numbered migrations.
- Never use ORM auto-synchronisation.
- Monetary values are integer minor units; no floating-point money.
- Foreign keys and constraints enforce core invariants.
- `FOR UPDATE` is used during refresh rotation to serialise token reuse.
- The refresh token is random and only its SHA-256 hash is persisted.

The initial schema is based on Stage 1 and corrected for safe defaults and certificate order/reissue behaviour. Certificate defaults are FREE to prevent an accidental paid certificate configuration with a zero price. Authors must explicitly choose PAID and set a positive amount.

## 4. Authentication state machine

### Registration

1. Validate email, username and password.
2. Hash password using Argon2id.
3. In one transaction create the user, assign LEARNER, create a hashed single-use verification token and enqueue the email event.
4. Do not create a session.
5. Return `202 Accepted`.

### Email verification

The raw verification token is encrypted with a dedicated outbox secret before it is placed in the transactional outbox; only its SHA-256 hash is stored in `email_verification_tokens`. The included SMTP outbox worker decrypts the payload in memory immediately before sending and must never log token values. It claims events with `FOR UPDATE SKIP LOCKED`, uses a processing lease, retries with backoff, moves exhausted jobs to DEAD and clears delivered payloads. The endpoint consumes it once and marks the account verified. A verified account may then log in.

### Login

1. Find active account by normalised email.
2. Verify Argon2id hash using constant-time comparison, or verify a preserved legacy NestJS bcrypt hash during migration.
3. If a legacy bcrypt hash verifies, immediately rehash the supplied password with Argon2id and persist the upgrade.
4. Require email verification.
5. Create refresh session with token-family ID and hashed refresh token.
6. Issue a 15-minute access JWT and 30-day refresh token as HttpOnly cookies.

The API intentionally does not return tokens in JSON. This prevents the old frontend's JS-readable token storage from becoming the new security design.

### Refresh

1. Lock the matching session row.
2. Reject missing or expired sessions.
3. If a previously rotated/revoked token is reused, revoke the entire token family.
4. Insert a replacement session in the same family.
5. Revoke the old session and link it to the replacement.
6. Set fresh cookies.

Authenticated requests validate the JWT and check that the referenced session remains active. This means logout, password reset and refresh-token reuse detection invalidate already-issued access JWTs immediately at the session check.

### Logout and password reset

Logout revokes the current refresh session and clears both cookies. Password reset consumes a single-use, short-lived token, updates the password and revokes all sessions. The forgot-password response is generic to reduce account enumeration.

## 5. Authorisation

The migration seeds `SUPER_ADMIN`, `ADMIN`, `COURSE_AUTHOR`, `COURSE_REVIEWER`, `SUPPORT` and `LEARNER`, plus initial permission codes. A one-time operator-only `cmd/bootstrap-admin` command creates or promotes the first verified Super Admin and refuses to run once one exists; there is no hard-coded default administrator password. `RequirePermission` is a server-side middleware primitive. It must be applied to every protected staff route; frontend route guards and hidden buttons are UX only.

Course-specific scope is not yet implemented. Author/reviewer endpoints must later check `course_staff` assignments in addition to global permission codes.

## 6. HTTP protections

- Exact-origin CORS allowlist; credentials enabled only for allowed origins. Production requires HTTPS origins and rejects wildcard/path-based origins.
- Origin verification for unsafe cookie-authenticated requests.
- Process-local fixed-window rate limits on registration, login, refresh, logout, email verification and password-reset endpoints. A shared gateway/distributed limiter remains required for multi-instance production.
- HttpOnly, Secure-in-production, SameSite cookies.
- Request IDs and structured request logs.
- Gin trusted proxy list disabled by default; configure `TRUSTED_PROXY_CIDRS` with only known proxy networks before relying on forwarded client IPs.
- Health liveness and database readiness endpoints.
- HTTP read, header, write and idle timeouts.

Production must additionally enforce distributed edge rate limits, TLS/HSTS, email-delivery monitoring and alerting. Request bodies are bounded at the API; configure trusted proxy CIDRs only for known reverse proxies.

## 7. Implementation acceptance checklist

- [x] Go module and application package layout created.
- [x] Strict configuration validation implemented, including production PostgreSQL TLS, secure cookies, SameSite rules and exact HTTPS CORS origins.
- [x] PostgreSQL pool and readiness endpoint implemented.
- [x] Gin routing, request IDs, access logging, CORS, CSRF origin checks and request-body limits implemented.
- [x] Process-local rate limits implemented for sensitive authentication endpoints.
- [x] Argon2id password hash/verify primitives implemented.
- [x] Legacy bcrypt verification and successful-login Argon2id upgrade path implemented.
- [x] Signed short-lived access JWT primitive implemented and unit tests authored.
- [x] Registration, email verification, login, refresh, logout, forgot-password, reset-password and `/auth/me` handlers implemented.
- [x] Refresh token hashes and rotation implemented.
- [x] Refresh-token replay detection locks the token row, detects already-revoked tokens and revokes the entire token family; sequential and concurrent replay integration tests are authored.
- [x] Registration, verification, login, logout and password-reset lifecycle integration coverage authored.
- [x] Permission seed and permission middleware implemented.
- [x] One-time first-Super-Admin bootstrap CLI implemented.
- [x] Versioned PostgreSQL migrations, SQLC configuration and identity/outbox query sources authored.
- [x] Identity and outbox SQL isolated behind repository/query-layer boundaries; transaction and locking semantics are preserved. The current `dbq` implementation is handwritten and explicitly documented as such; SQLC generation is validated in CI and does not alter runtime repository semantics.
- [x] PostgreSQL-backed outbox worker, encrypted token delivery and STARTTLS/implicit-TLS SMTP adapter implemented.
- [x] OpenAPI foundation contract authored.
- [x] Next.js frontend uses HttpOnly-cookie authentication, `/auth/me` hydration and cookie-based refresh; no JWT is exposed to JavaScript or persisted in browser storage.
- [x] Root CI workflow provisions PostgreSQL 17, installs Go 1.24.13 and SQLC, validates query generation, applies migrations, runs unit/integration/race tests, vet and builds.

## 8. External validation required before production acceptance

These are environment- or operator-dependent checks, not unfinished source implementation:

- [ ] Run the root GitHub Actions workflow successfully; review Go 1.24.13 compilation, unit tests, race tests, vet, SQLC generation, PostgreSQL 17 migrations and integration-test logs.
- [ ] Configure real SMTP credentials and verify registration and password-reset delivery, retries, dead-letter handling and delivered-payload cleanup.
- [ ] Run frontend `npm ci`, typecheck, lint, unit tests and production build; complete browser acceptance for login, refresh, reload hydration, logout, logout-all, verification and password reset.
- [ ] Configure distributed rate limiting at the production gateway/API edge, plus TLS, HSTS, trusted proxy CIDRs (`TRUSTED_PROXY_CIDRS`), monitoring and alerting.
- [ ] Complete deployment security review and operator bootstrap of the first Super Admin.

Stage 2 source implementation is complete. Do not describe external validation as passed until the relevant environment produces evidence. Feature-specific direct SQL in catalogue, asset, learning and certificate handlers belongs to their respective stages and is not a Stage 2 auth/repository blocker.

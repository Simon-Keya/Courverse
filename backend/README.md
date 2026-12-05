# Courverse API — Stage 2 foundation

This repository is the first implementation slice of the Courverse Go backend. It establishes the HTTP process, PostgreSQL connection pool, initial database migration, secure cookie-based authentication, identity persistence, permission primitives, and developer tooling.

It is deliberately a **foundation**, not a claim that the complete Courverse product is implemented.

## Technology

- Go 1.24.x
- Gin HTTP router
- PostgreSQL 17
- pgx/v5 connection pool
- sqlc query-generation configuration and SQL query sources
- golang-migrate migration format
- Argon2id password hashing
- HMAC-SHA256 signed short-lived access JWTs
- Opaque, random, rotating refresh tokens stored only as SHA-256 hashes
- Docker Compose for local PostgreSQL

## Repository layout

```text
cmd/api/                         API process entrypoint
internal/app/                    Router and composition root
internal/config/                 Strict environment configuration
internal/database/               PostgreSQL pool and handle
internal/httpapi/                HTTP context, handlers and middleware
internal/identity/               User, email verification and session application logic
internal/security/               Password and token primitives
db/migrations/                   Versioned PostgreSQL migrations
db/queries/                      sqlc query sources
api/openapi.yaml                 Stage 2 API contract
sqlc.yaml                        sqlc generation configuration
```

## Local setup

1. Install Go 1.24.x, Docker Desktop (or Docker Engine), and sqlc. The Compose stack includes PostgreSQL and the migration runner. Configure SMTP before enabling the worker profile.
2. Copy `.env.example` to `.env` and set separate random secrets for `ACCESS_TOKEN_SECRET` and `OUTBOX_ENCRYPTION_KEY` (each at least 32 characters; `openssl rand -hex 32` is suitable for each). The application does not automatically load `.env` when run directly; Compose passes only the required variables to each container.
3. Start PostgreSQL, apply migrations and run the API. The local database URL in `.env.example` is:

   ```text
   postgres://courverse:courverse-local-only@localhost:5432/courverse?sslmode=disable
   ```

   ```bash
   docker compose up --build -d
   ```

   After configuring SMTP in `.env`, start the email worker:

   ```bash
   docker compose --profile worker up --build -d worker
   ```

4. For local Go execution instead of the API container, install `migrate`, set `DATABASE_URL` to the localhost URL below and apply the migration manually:

   ```text
   postgres://courverse:courverse-local-only@localhost:5432/courverse?sslmode=disable
   ```

   ```bash
   migrate -path db/migrations -database "$DATABASE_URL" up
   ```

5. Resolve and verify Go dependencies:

   ```bash
   go mod tidy
   go mod verify
   ```

6. Generate sqlc output:

   ```bash
   sqlc generate
   ```

7. Export environment variables and run:

   ```bash
   go run ./cmd/api
   ```

8. Check process and database health:

   - `GET http://localhost:8080/health/live`
   - `GET http://localhost:8080/health/ready`

## First administrator bootstrap

The migration creates role and permission records but deliberately creates no default administrator or password. After the schema is migrated, run the one-time operator command with `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_USERNAME`, `BOOTSTRAP_ADMIN_PASSWORD` (12+ characters), and optionally first/last name set in the environment:

PowerShell example (set these in your terminal, not in `.env`, so the long-running API container never receives the bootstrap password):

```powershell
$env:BOOTSTRAP_ADMIN_EMAIL = "admin@example.com"
$env:BOOTSTRAP_ADMIN_USERNAME = "courverse-admin"
$env:BOOTSTRAP_ADMIN_PASSWORD = "use-a-long-unique-password-here"
docker compose run --rm -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_USERNAME -e BOOTSTRAP_ADMIN_PASSWORD --entrypoint /app/bootstrap-admin api
Remove-Item Env:BOOTSTRAP_ADMIN_EMAIL, Env:BOOTSTRAP_ADMIN_USERNAME, Env:BOOTSTRAP_ADMIN_PASSWORD
```

Alternatively, run `go run ./cmd/bootstrap-admin` from the repository with the same environment variables.

The command refuses to run if an active `SUPER_ADMIN` already exists. It writes an audit record. Remove the bootstrap password from the environment immediately after use. Do not expose this operation as a public HTTP endpoint.

## Authentication routes

All routes are under `/api/v1` by default.

| Method | Path | Purpose |
|---|---|---|
| POST | `/auth/register` | Create a learner and queue verification email |
| POST | `/auth/signup` | Temporary route alias for existing frontend compatibility |
| POST | `/auth/verify-email` | Consume a single-use verification token |
| POST | `/auth/login` | Authenticate and set HttpOnly cookies |
| POST | `/auth/refresh` | Rotate refresh session and issue new cookies |
| POST | `/auth/logout` | Revoke current refresh session and clear cookies |
| POST | `/auth/logout-all` | Revoke all sessions for the authenticated account |
| POST | `/auth/forgot-password` | Queue a reset message without revealing account existence |
| POST | `/auth/reset-password` | Consume reset token, update password and revoke all sessions |
| GET | `/auth/me` | Return current authenticated user |
| GET | `/auth/profile` | Temporary alias for `/auth/me` |

Cookie names are `cv_access` and `cv_refresh`. Both are HttpOnly. Production requires `COOKIE_SECURE=true`, explicit CORS origins and a secret that is not committed to source control. The browser must send credentials. The Next.js frontend integration now uses HttpOnly cookies and does not read/store JWTs in localStorage, sessionStorage or JavaScript-readable cookies.

## Migration safety

`000001_initial_schema.up.sql` creates the Courverse schema and seeds the minimum system roles and permissions. Apply it to a new Courverse database first. Do not run it against the old NestJS database. Legacy data migration is a separate, rehearsed operation with explicit mappings and reconciliation.

The down migration is destructive and is intended only for a disposable development database. Never use `migrate down` against production as a routine rollback strategy. See `docs/LEGACY-AUTH-MIGRATION.md` for the old NestJS user-field mapping and bcrypt-to-Argon2id login upgrade strategy. See `docs/EXTERNAL-VERIFICATION-STAGE2.md` for the PostgreSQL 17, Go, sqlc, SMTP and frontend checks that must be run in the deployment/developer environment.

## Tests and quality checks

```bash
go mod tidy
go mod verify
gofmt -w $(find . -name '*.go' -type f)
sqlc generate
go test ./...
go test -race -p 1 ./...
go vet ./...
go build -trimpath ./cmd/api
go build -trimpath ./cmd/bootstrap-admin
go build -trimpath ./cmd/worker
```

The final source-editing environment has Go 1.23.2, while this module requires Go 1.24.13; PostgreSQL, Docker and SQLC executables and package-registry access are unavailable there. The executable backend CI workflow is at the repository root in `.github/workflows/backend-ci.yml`; it provisions PostgreSQL 17, installs Go 1.24.13 and SQLC, generates and vets query code, applies migrations and runs unit/integration/race/vet/build checks. Formatting was verified. Compilation, SQL generation and PostgreSQL-backed execution must be confirmed by that workflow or an equivalent developer environment.

## Important implementation limitations

- Email verification and password-reset messages are inserted into the transactional outbox. A PostgreSQL-backed worker and STARTTLS/implicit-TLS SMTP adapter are included. Configure `APP_BASE_URL`, `SMTP_HOST`, `SMTP_PORT` (587 with STARTTLS or 465 with implicit TLS), `SMTP_FROM`, and optional SMTP credentials, then start it with `docker compose --profile worker up --build -d worker`. The worker decrypts tokens in memory, retries transient failures with backoff, marks exhausted jobs DEAD and clears delivered payloads. The API itself does not send email. Losing or rotating `OUTBOX_ENCRYPTION_KEY` without coordinated re-encryption invalidates queued email jobs.
- Process-local fixed-window rate limits protect registration, login, refresh, logout, verification and password-reset endpoints. Multi-instance production must additionally configure a shared distributed limiter at the edge/API gateway.
- MFA, Google sign-in, staff invitation workflows and dedicated administrative account-recovery tooling are not implemented. Super Administrator-only role replacement and guarded account status administration are implemented in Stage 6; see `docs/STAGE-6-IMPLEMENTATION.md`.
- Identity and outbox SQL is encapsulated behind repository/query-layer boundaries. `internal/database/dbq` is handwritten and is not misrepresented as SQLC output; the root CI workflow runs SQLC generation and vet to validate the schema/query contract. Catalogue, asset, learning and certificate handler SQL is feature-stage work, not a Stage 2 auth blocker.
- The frontend authentication client uses `withCredentials`, `/auth/me` hydration and cookie-based refresh. Complete frontend typecheck, lint, build and browser checks in CI/deployment before release; do not expose access or refresh tokens in JSON merely to preserve old client behaviour.


## Stage 3 — Catalogue and Course Studio

Stage 3 adds migration `000002_catalogue_course_studio`, public catalogue endpoints, internal course authoring, course staff assignments, review/publish workflows, version-scoped categories and immutable published snapshots. See `docs/STAGE-3-IMPLEMENTATION.md` for delivered scope and known limitations, and `docs/EXTERNAL-VERIFICATION-STAGE3.md` for the PostgreSQL 17, Go, API and browser acceptance checklist.

Apply all migrations to a fresh Courverse database in ascending version order using the migration runner. The schema starts at `000001_initial_schema`; later migrations add catalogue, storage, payment and administration capabilities. Published course content is immutable; edits begin from a new draft version and do not replace the public version until administrator publication. Binary uploads remain disabled until an object-storage provider is selected; external HTTP(S) lesson links are supported.


### Course asset storage

Stage 3 supports private S3-compatible course resources. Start local MinIO and ClamAV with `docker compose --profile assets up -d minio clamav minio-init`. Configure the internal `STORAGE_ENDPOINT`, browser-facing `STORAGE_PUBLIC_ENDPOINT`, credentials and `CLAMAV_ADDRESS` from `.env.example`. For the Docker API, use `minio:9000` internally and `localhost:9000` as the public endpoint; for an API running directly on the host, use `localhost:9000` for both. The API returns short-lived presigned POST policies with a 50 MiB upload ceiling, validates exact file size and magic bytes, scans uploads with ClamAV, stores a SHA-256 checksum, conditionally copies the verified object to a separate final key and only permits available assets to be attached to lesson versions. Download links are short-lived presigned GET URLs. The bucket must remain private; update `infrastructure/minio-cors.json` for the exact frontend origin. Production requires TLS.


## Stage 6 — Administration and platform operations

Stage 6 admin APIs and screens are documented in `docs/STAGE-6-IMPLEMENTATION.md`. The implementation includes guarded user status and role management, operational reports, audit history, read-only payments, internal staff contributor reporting and an XP leaderboard. Apply migration `000007_stage6_admin_operations` after migrations 000001–000006. Stage 6 database-backed and browser acceptance remains outstanding until the root CI workflow and staging checks pass.

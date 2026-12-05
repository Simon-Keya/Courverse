# Stage 2 — External verification and closure checklist

This checklist is the authoritative runbook for closing Stage 2. Use a disposable PostgreSQL 17 database. Never run the migration smoke test or destructive migration checks against production.

## 1. Preferred verification: repository CI

The active workflow is at the repository root: `.github/workflows/backend-ci.yml`. GitHub Actions does not discover workflows stored under `backend/.github`.

The workflow provisions PostgreSQL 17 and runs:

- Go 1.24.13 dependency download and SQLC v1.29.0 generation plus vet validation
- `gofmt` verification
- `go test ./...`, `go vet ./...` and API/bootstrap CLI builds
- All ordered database migrations plus schema assertions
- `go test -race -p 1 ./...` with `TEST_DATABASE_URL` set

A successful workflow run is required before Stage 2 can be marked technically verified. SQLC generation validation alone does not mean repositories have adopted generated code.

## 2. Local toolchain and source checks

Run from `backend/` with Go 1.24.13 and SQLC v1.29.0 installed:

```powershell
go version
go mod tidy
go mod verify
sqlc generate
gofmt -w (Get-ChildItem -Recurse -Filter *.go | ForEach-Object FullName)
go test ./...
go test -race -p 1 ./...
go vet ./...
go build -trimpath ./cmd/api
go build -trimpath ./cmd/bootstrap-admin
go build -trimpath ./cmd/worker
```

Review the resulting `go.mod`/`go.sum` changes and commit dependency metadata deliberately. Do not silently update production dependency versions as part of a routine verification run.

## 3. PostgreSQL 17 migration and integration checks

Start a disposable PostgreSQL 17 database and configure:

```powershell
$env:DATABASE_URL = "postgres://courverse:courverse-local-only@localhost:5432/courverse?sslmode=disable"
$env:TEST_DATABASE_URL = $env:DATABASE_URL
```

Apply every migration and assert the schema:

```powershell
migrate -path db/migrations -database $env:DATABASE_URL up
psql $env:DATABASE_URL -v ON_ERROR_STOP=1 -f db/tests/assert_schema.sql
```

Run the database-backed packages:

```powershell
go test -race -p 1 ./internal/identity ./internal/outbox ./internal/httpapi/handlers
```

Integration cases currently authored include:

- Refresh rotation, sequential replay detection and family revocation
- Concurrent refresh-token reuse: exactly one rotation is accepted, the replay is rejected, and the replacement session family is revoked
- Registration transaction, unverified account state, single-use email verification, password-reset token consumption and session revocation
- Outbox claim, retry and delivered-payload cleanup
- Concurrent outbox workers cannot claim the same event
- Verified login creates an active session; logout revokes that session

The tests skip when `TEST_DATABASE_URL` is absent. A green unit-only `go test ./...` run is not evidence that these database cases executed. Verify the CI logs show the PostgreSQL integration/race step ran successfully.

## 4. SQLC query validation

The root CI workflow installs SQLC v1.29.0, runs `sqlc generate` and `sqlc vet` against the checked-in `sqlc.yaml`. The identity and outbox repositories already encapsulate SQL behind the query layer; `internal/database/dbq` is intentionally handwritten and is not represented as generated output. SQLC generation is a schema/query validation step and does not change runtime transaction or refresh-token locking semantics.

Catalogue, asset, learning and certificate handlers belong to later feature stages. Their parameterized SQL should be extracted into their feature repositories as part of those stages, not treated as an unfinished Stage 2 authentication task.

## 5. SMTP delivery

Configure `APP_BASE_URL`, `OUTBOX_ENCRYPTION_KEY`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` and the appropriate SMTP credentials. Use port 587 with STARTTLS or port 465 with implicit TLS. Start the worker using the documented Docker Compose worker profile.

Verify a registration email and password-reset email arrive, links resolve to the intended frontend, tokens are single-use, delivered payloads are cleared, transient failures retry, and exhausted events move to `DEAD`. Never log raw tokens or SMTP credentials.

## 6. Frontend cookie-auth acceptance

From `frontend/`:

```powershell
npm ci
npm run typecheck
npm run lint
npm test -- --run
npm run build
```

Browser-test registration, verification, login, `/auth/me` hydration after reload, refresh after access-token expiry, logout, logout-all, password reset and unauthenticated route handling. Confirm access/refresh tokens are HttpOnly cookies, JavaScript cannot read them, refresh is scoped to the API auth path, CORS allows only configured origins, and unsafe cookie-authenticated requests require a trusted Origin. Do not reintroduce access or refresh tokens in JSON/localStorage to satisfy old frontend assumptions.

## 7. Security and operational sign-off

Before public launch, verify:

- Edge/API-gateway rate limits for login, registration, refresh, forgot/reset password and verification endpoints, backed by a distributed limiter where multiple API instances are deployed
- TLS, HSTS, trusted proxy CIDRs (`TRUSTED_PROXY_CIDRS`), CORS origins, cookie Secure/SameSite/domain settings and secret injection
- SMTP delivery and outbox monitoring/alerting
- Bootstrap-admin is run once by an operator and cannot create a second Super Admin
- Audit records, account suspension and session revocation behave as intended
- No production secrets, tokens or personal data appear in logs or repository files

## 8. Current honest status

Stage 2 source implementation is complete. The editing environment used for the final source pass has Go 1.23.2 while `go.mod` requires Go 1.24.0/toolchain 1.24.13, and it has no PostgreSQL, Docker or SQLC executable. Consequently, no Go compilation, SQLC generation, migration execution or PostgreSQL integration/race test is claimed as passed here. The only remaining Stage 2 items are the external checks in sections 1–3 and 5–7: successful root CI execution, real SMTP delivery, frontend browser acceptance, and production infrastructure/security sign-off.

# Courverse — Cumulative Project Handover

This archive combines the supplied Stage 1 architecture, Stage 2 Go backend, Stage 3 catalogue/Course Studio and secure resource-storage overlay, the cumulative Stage 4 learning engine and Stage 5 certificate/payment work, and the existing Next.js frontend. The legacy NestJS backend archive is intentionally excluded; the active backend is Go.


> **Current status (2026-12-05):** Use `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md` as the authoritative current engineering and verification record. Earlier progress notes in this handover/changelog are historical snapshots and may describe an earlier stage of implementation. The final internal pass added Playwright browser tests, fixed frontend auth restoration and route guards, removed unsupported About-page claims, removed duplicated frontend source and the stale duplicate CI workflow, and tightened the required CI gates. Go/npm/PostgreSQL/Docker/provider execution remains pending; this archive is not production-certified.

## Repository layout

- `backend/` — Go 1.24.13 modular monolith, Gin, pgx/v5, PostgreSQL migrations, storage, learning and certificate modules.
- `frontend/` — Next.js 15 / React 19 application, with Stage 3 and cumulative learner/staff/certificate screens overlaid.
- `backend/docs/architecture/` — Stage 1 architecture, ADRs and the current modular-monolith package map.
- `backend/docs/stages/` — Stage 5 implementation notes and remaining acceptance work.
- `backend/docs/STAGE-7-HARDENING-AND-ACCEPTANCE.md` — production acceptance checklist.

## Database migration order

Apply migrations in lexical order:

1. `backend/db/migrations/000001_initial_schema.up.sql`
2. `backend/db/migrations/000002_catalogue_course_studio.up.sql`
3. `backend/db/migrations/000003_course_asset_storage.up.sql`
4. `backend/db/migrations/000004_stage5_payment_integrity.up.sql`
5. `backend/db/migrations/000005_payment_country.up.sql`
6. `backend/db/migrations/000006_payment_checkout_url.up.sql`

Back up the database before applying migrations to any environment containing data. Do not run down migrations against production without a reviewed recovery plan.

## Local verification commands

Backend (Go 1.24.13 required):

```bash
cd backend
go mod tidy
gofmt -w $(find . -name '*.go')
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/api
```

Frontend (Node 20+):

```bash
cd frontend
npm ci
npm run typecheck
npm run lint
npm test
npm run build
# Browser journeys (CI installs this runner explicitly; pin it in devDependencies when online)
npm install --no-save --package-lock=false "@playwright/test@^1.51.1"
npx playwright install chromium
npm run e2e
```

Start PostgreSQL 17, MinIO and ClamAV using the supplied backend compose file and configure `.env` from `backend/.env.example` before running integration tests.

## Important environment requirements

- PostgreSQL 17 and a valid `DATABASE_URL`.
- Go 1.24.13.
- Node.js 20 or newer.
- MinIO/S3-compatible storage and ClamAV for secure lesson resources.
- `ACCESS_TOKEN_SECRET` and `OUTBOX_ENCRYPTION_KEY` must be distinct high-entropy secrets of at least 32 characters.
- SMTP credentials for email delivery.
- Stripe API/webhook secrets for explicitly enabled countries and Paystack credentials plus a dashboard webhook signing secret for Kenya-specific M-Pesa/card checkout. No credentials are included.

## Current known gaps

- Identity and outbox SQL is encapsulated behind repository/query-layer boundaries. `dbq` is deliberately handwritten; root CI runs SQLC generation and vet as schema/query validation. Catalogue, asset, learning and certificate SQL extraction remains part of those feature stages.
- The backend follows the modular-monolith deployment model in ADR-001. See `backend/docs/architecture/13-modular-monolith-package-map.md` for package responsibilities and the remaining boundary-hardening caveat: some handlers still execute SQL directly.
- Stage 2 source includes sequential and concurrent refresh-token replay detection under a row lock, family-wide revocation, process-local auth rate limits, strict production cookie/CORS validation, explicit trusted-proxy CIDRs and validated SMTP worker configuration. Go 1.24.13/PostgreSQL 17 integration, race and external acceptance verification remain outstanding.
- Stage 5 uses Stripe as the primary international provider in explicitly enabled countries and Paystack for Kenya-specific M-Pesa/card checkout. Kenya is not automatically enabled for Stripe; verify the actual merchant account before adding `KE` to `STRIPE_ENABLED_COUNTRIES`. Stripe checkout also requires the certificate currency to be present in `STRIPE_ENABLED_CURRENCIES`.
- Certificate PDF rendering needs Unicode, print-layout and visual acceptance.
- Certificate revocation/reissuance endpoints and the `/admin/certificates` screen are implemented; permission, transaction and audit-history integration tests remain pending.
- Stage 6 administration is substantially implemented: paginated user administration, audited account status and role changes with Super Admin safeguards, live operational reports, audit search, a read-only payment ledger, internal staff contributor reporting, XP rewards leaderboard and deployment-operations guidance. Migration 000007 adds admin query indexes. Stage 6 staging/browser/security acceptance remains outstanding; payment mutation/reconciliation is intentionally provider-controlled rather than a manual admin override. See `backend/docs/EXTERNAL-VERIFICATION-STAGE6.md` for the remaining staging acceptance checklist.

## Honesty of verification

This is a cumulative implementation source bundle, not a production certification. Go formatting passed. Paystack initialization, verification and webhook-signature tests passed in an isolated Go 1.23 harness. Full Go tests/build were blocked because only Go 1.23.2 is available and the project requires Go 1.24.13. Frontend `npm ci` timed out; frontend typecheck, lint, tests, build and browser testing were not executed. PostgreSQL migrations and integration tests were not executed in this environment.


## Latest continuation — Stage 5 Stripe + Paystack

The current cumulative source implements a provider-independent `PaymentProvider` contract. Stripe is the primary international provider for explicitly allowlisted countries. Paystack provides Kenyan hosted checkout with M-Pesa and card channels. The backend verifies Paystack webhook signatures and independently calls Verify Transaction before issuing a certificate. Configure `PAYSTACK_SECRET_KEY`, `PAYSTACK_WEBHOOK_SECRET`, and `PAYSTACK_REDIRECT_URL`; set the webhook destination in the Paystack dashboard to `/api/v1/payments/paystack/webhook`.

The learner certificate page saves a billing country, retrieves eligible methods, and returns from Paystack checkout to poll the authenticated status endpoint (`GET /api/v1/payments/paystack/:reference/status`). Paystack test credentials and a public HTTPS webhook endpoint are still required for end-to-end acceptance. The full backend suite, PostgreSQL integration and frontend browser acceptance remain pending due the constrained toolchain/service environment. Certificate revocation/reissue admin endpoints and UI are implemented; repository tests exist but require Go 1.24.13/PostgreSQL execution and staging acceptance.


## Latest Stage 2 continuation — refresh-token replay correction

The Stage 2 identity repository previously selected only non-revoked refresh sessions. That meant a replayed token was rejected but its replacement session family was not revoked. The query now locks the session row and returns revoked rows too; `RotateSession` revokes the full token family when a previously rotated token is presented. Expired sessions are also explicitly revoked. The source is formatted, but the PostgreSQL integration test could not be executed in this environment.


## 2026-12-03 — Stage 2 continuation

- Added PostgreSQL integration coverage for concurrent refresh-token replay and the registration → email verification → password-reset/session-revocation lifecycle.
- Removed a lazy initialization data race in the identity repository and replaced brittle unique-error string matching with PostgreSQL SQLSTATE `23505` detection.
- Logout now reports persistence failures instead of silently returning success; cookie deletion mirrors the configured SameSite policy.
- Moved backend CI into the repository-root `.github/workflows/backend-ci.yml` (GitHub does not discover workflows nested under `backend/.github`) and added SQLC generation validation.
- Stage 2 source implementation is complete. Only external validation remains: successful Go 1.24.13/PostgreSQL 17/SQLC CI execution, real SMTP delivery, frontend browser acceptance, and production distributed rate limiting/TLS/security sign-off.


## 2026-12-03 — Stage 2 source completion pass

- Fixed a concurrent first-use data race in the outbox repository query initialization, matching the safe non-mutating pattern used by identity.
- Added process-local fixed-window rate limits to registration, login, refresh, logout, email verification and password-reset routes, with `429` and `Retry-After` responses. Multi-instance deployments still require a distributed edge limiter.
- Added rate-limit tests for threshold enforcement, response headers and client isolation.
- Tightened API configuration validation: SameSite values are restricted, `SameSite=None` requires Secure cookies, production requires Secure cookies and exact HTTPS CORS origins, and wildcard/path/credential-bearing origins are rejected.
- Added a production non-HTTPS-origin regression test and service-level registration password bounds.
- Expanded PostgreSQL identity lifecycle coverage to include verified login, active session creation and logout revocation.
- Expanded root CI to run `sqlc vet` after generation.
- Updated Stage 2 acceptance and handover docs: implementation is source-complete; only external CI/database execution, SMTP delivery, browser acceptance and production infrastructure/security sign-off remain.
- Local Go execution remains blocked because this environment has Go 1.23.2 and the module requires Go 1.24.13; no test execution is claimed.


## Stage 7 progress — 2026-12-03

Stage 7 production-hardening implementation has started. This increment adds API security headers, production-only HSTS, strict bounded webhook body reads, safer route-template access logging, an explicit 32 KiB HTTP header limit, frontend CI, and a Go vulnerability scan in backend CI. See `backend/docs/STAGE-7-IMPLEMENTATION.md` and `backend/docs/STAGE-7-HARDENING-AND-ACCEPTANCE.md`.

Do not mark Stage 7 production accepted yet. Full Go 1.24.13 and PostgreSQL CI, frontend CI, provider sandbox tests, production edge/TLS configuration, backup/restore drills, and independent security review remain outstanding.


## Stage 7 continuation — container runtime hardening

The API image now has a distroless-compatible health-check command and Docker health check. API and worker Compose services use read-only root filesystems, bounded temporary storage, dropped Linux capabilities, `no-new-privileges`, and resource limits. Local service ports bind to loopback. These are local-stack defaults; production still requires a TLS ingress, managed secrets/database/storage, network policy, backups, and platform-specific resource controls. See `backend/docs/STAGE-7-IMPLEMENTATION.md` and `backend/docs/STAGE-7-HARDENING-AND-ACCEPTANCE.md`.


### Stage 7 continuation — database recovery

PostgreSQL backup, guarded restore and retention scripts are in `backend/ops/`; operating instructions are in `backend/docs/STAGE-7-DISASTER-RECOVERY.md`. Production backup encryption is enforced by the backup script. Off-host replication and an actual restore drill remain operator acceptance tasks.

Incident procedures and suggested alert signals are documented in `backend/docs/STAGE-7-INCIDENT-RESPONSE.md`; monitoring, paging, named responders and SLO/RPO/RTO values still require organization-specific configuration.


## Final deployment and launch preparation

- Production Compose and deployment instructions: `deploy/compose.production.yml` and `deploy/README.md`.
- Next.js production runtime uses standalone output and a dedicated health route.
- `RELEASE-READINESS.md` is the operator sign-off record.
- No production infrastructure has been provisioned or deployed from this workspace. Complete all external acceptance and approval items before public launch.


## QA and code-review continuation (2026-12-03)

A further QA pass has added regression tests for frontend RBAC boundaries, Stripe checkout request construction/failure handling, Stripe webhook malformed headers, and backend CORS/CSRF middleware. See `docs/quality/QUALITY-ASSURANCE-REPORT.md`, `docs/quality/TEST-MATRIX.md`, `docs/quality/SECURITY-REVIEW.md`, and `docs/quality/COURVERSE-QUALITY-ASSURANCE-AND-CODE-REVIEW-PROMPT.md`. The test additions have not yet been executed: the environment could not download Go 1.24.13 or npm dependencies. Run the documented backend and frontend commands in a connected environment before treating the suites as passing. No production deployment or security certification is claimed.


## 2026-12-04 — QA/code-review continuation

- Applied the repository QA prompt to both the Go backend and Next.js frontend, plus deployment scripts/configuration.
- Added six runnable Python regression tests for production environment validation; all six passed in this workspace.
- Fixed a payment fulfilment state-transition issue: a late success event can no longer revive a failed, expired, cancelled or inconsistent certificate order. Added table-driven Go regression cases; execution is pending the required Go 1.24.13 toolchain.
- Static checks passed: gofmt on all Go files, TypeScript syntax transpilation across 286 TS/TSX files, four YAML parses, five shell syntax checks and Python compilation.
- Full Go and frontend suites remain unexecuted because the Go toolchain download failed on DNS/network access and npm dependency installation timed out. See `docs/quality/QUALITY-ASSURANCE-REPORT.md`.

# Courverse cumulative implementation changelog — 3 December 2026

## Combined stages included

- Stage 1: architecture, product requirements, workflows, domain/database/API/frontend/security/infrastructure documents and ADRs.
- Stage 2: Go backend foundation, identity/session/authentication, permissions, audit/outbox foundations, PostgreSQL migration 000001, SQL query sources and deployment scaffolding.
- Stage 3: catalogue/course studio, staff assignments, resource storage, MinIO/S3 and ClamAV overlays, migrations 000002–000003, corresponding frontend screens and APIs.
- Stage 4: enrolment, learning entitlements, lesson delivery, progress, assessments, course completion and learner-facing frontend overlays from the cumulative source supplied by the owner.
- Stage 5: certificate eligibility/issuance, optional Stripe checkout, webhook handling, public verification, PDF delivery and learner certificate UI from the cumulative source supplied by the owner, plus the current Stage 5 integrity fixes and migration 000004.
- Frontend authentication alignment: cookie-based Go session integration overlay, applied to the supplied Next.js baseline.

## Stage 5 fixes in this batch

1. Corrected certificate persistence to match the actual initial schema: certificate rows now populate `recipient_name_snapshot` and `course_title_snapshot`; they no longer write to a nonexistent `certificates.course_version_id` column.
2. Certificate list and credential lookup now read immutable snapshots rather than joining mutable user/course display data.
3. Free certificate issuance uses conflict-safe insertion and returns the already-issued valid certificate after a concurrent duplicate request.
4. Paid certificate order creation serializes concurrent requests for the same learner/completion pair with a PostgreSQL transaction advisory lock, while retaining the unique partial index as the final guard.
5. Reworked Stripe webhook handling so event receipt, event lock, payment verification, order transition, certificate issuance and event completion happen in one database transaction. A failed transaction leaves the event retryable.
6. Stripe paid fulfillment now checks session ID, payment status, amount, currency and order reference against the stored payment/order before fulfillment.
7. Added handling for asynchronous payment failure and expired checkout sessions.
8. Added a stable Stripe Checkout `Idempotency-Key` based on the certificate order reference.
9. Added migration 000004 with unique provider/order and provider/checkout-session indexes and a database trigger enforcing payment amount/currency equality with the certificate order.
10. Added unit tests for Stripe webhook signature validation and timestamp tolerance.

## Verification actually performed

- All Go source files in the cumulative backend were formatted with the available `gofmt`; a second formatting-diff check returned no differences.
- Archive contents were assembled from the supplied Stage 1, Stage 2, Stage 3, original Next.js frontend, frontend-auth patch and cumulative Stage 4/5 overlay.
- `go test ./...` was attempted but could not start: the project pins Go 1.24.13 and the environment only has Go 1.23.2; downloading the pinned toolchain failed because DNS/network access to `proxy.golang.org` was unavailable.
- `npm ci` was attempted but timed out. No `node_modules` were produced. Frontend typecheck, lint, tests, build and browser tests were therefore not run.
- PostgreSQL 17, Docker, psql and SQLC are unavailable in this environment. Migrations, integration tests and SQLC generation were not run.

## Remaining work (not represented as complete)

- The handwritten `dbq` package remains the explicit runtime query adapter for identity/outbox; SQLC generation and vet are run in root CI to validate query/schema sources. Catalogue, asset, learning and certificate SQL extraction is tracked in those feature stages.
- Execute all migrations against PostgreSQL 17 and run backend unit/integration/race tests.
- Run Stripe and Paystack sandbox/production acceptance for the provider-neutral payment implementation; the previous direct Daraja adapter has been superseded and removed.
- Complete certificate administration staging acceptance: permissioned revocation, reissuance, audit history and end-to-end workflows are implemented in source.
- Improve PDF rendering for multilingual names and production print quality.
- Run Stage 6 PostgreSQL integration, role/status authorization and browser acceptance; complete Stage 7 production/browser/security acceptance.


## Historical Stage 5 Daraja implementation batch — 3 December 2026 (superseded and removed in the latest provider revision)

- Added a Daraja client with sandbox/production base URLs, OAuth client-credentials token caching, STK Push initiation, STK Query confirmation and callback parsing.
- Added Kenyan mobile-number normalization and validation.
- Added provider-aware certificate order payment rows so the same pending certificate order can be paid using Stripe or M-Pesa without coupling the certificate domain to one provider.
- Added an M-Pesa callback endpoint. Successful callbacks are correlated to a stored CheckoutRequestID, independently queried with Daraja STK Query, checked against the stored KES amount and receipt metadata, and fulfilled transactionally.
- Added runtime Daraja configuration and `.env.example` entries. No credentials are included.
- Updated the learner certificate UI to collect a phone number for paid certificate checkout and display the STK Push pending message.
- Added unit tests for phone normalization, callback parsing, OAuth caching, STK Push and STK Query HTTP flow. The four tests passed in an isolated standard-library-only Go 1.23 harness; this does not substitute for the full Go 1.24.13 backend test suite.
- Added an authenticated owner-only M-Pesa payment-status endpoint and learner-side polling until payment reaches a terminal state.
- Added permission-protected administrator certificate revocation and reissuance endpoints using the existing `certificates.manage` permission.
- Revocation/reissue and audit-log writes are transactional. Reissued credentials link to the replaced credential, preserve immutable learner/course snapshots and do not trigger a second learner payment.
- Added `/admin/certificates` administration UI and navigation entry for lookup, revoke and reissue workflows.
- Frontend certificate screen and API TypeScript syntax transpilation passed; full typecheck/lint/build remain pending because npm dependencies are unavailable.
- Remaining: real sandbox execution, callback network reachability, callback-loss reconciliation, PostgreSQL integration tests for payment and certificate lifecycle, and PDF visual/Unicode acceptance.

## Payment provider priority correction — 2026-12-03

- Corrected certificate checkout so Stripe is the primary and implicit default provider.
- At that point, M-Pesa Daraja was retained as an explicitly selected local alternative. This direct adapter was subsequently removed and replaced by Paystack in the latest provider architecture revision.
- Updated the learner certificate UI with an explicit provider selector defaulting to Stripe; the M-Pesa phone field is shown only when M-Pesa is selected.
- Updated the API client to send the selected provider explicitly and updated project/stage documentation to remove the previous contradictory default/fallback description.
- Free learning and course access remain independent of optional certificate payments.


## Stage 5 provider architecture revision — Stripe + Paystack — 3 December 2026

- Replaced the direct Safaricom Daraja adapter and its routes/configuration with Paystack hosted checkout for Kenya-specific M-Pesa and card payments.
- Added a shared `PaymentProvider` checkout contract implemented by Stripe and Paystack adapters. Payment records/events remain provider-neutral and provider identifiers are stored in the same certificate order/payment schema.
- Stripe remains the primary international provider, but is only offered when both the learner country (`STRIPE_ENABLED_COUNTRIES`) and course currency (`STRIPE_ENABLED_CURRENCIES`) are explicitly allowlisted. Kenya must not be added until the merchant account's Kenyan onboarding, product and settlement capabilities have been confirmed.
- Paystack is offered only for a saved Kenyan (`KE`) billing country and KES certificate pricing. Its hosted checkout is initialized with card and mobile-money channels; the Paystack account must be eligible for Kenyan services.
- Added `users.country_code` via migration `000005_payment_country`, persisted hosted checkout URL via `000006_payment_checkout_url`, plus authenticated `GET /payments/methods` and `PATCH /auth/payment-country` endpoints. Payment-method selection checks both the learner country and certificate currency; payment-country selection does not affect free course enrolment or access.
- Added Paystack webhook verification for timestamped `Paystack-Signature` (HMAC-SHA512, five-minute tolerance) and legacy `X-Paystack-Signature`, followed by independent server-to-server Verify Transaction validation before transactional certificate issuance.
- Added an authenticated owner-scoped Paystack status endpoint with server-side verification fallback for delayed webhooks.
- Updated the learner certificate checkout UI to save billing country, render only eligible provider options and redirect to hosted checkout. Repeated pending Paystack requests reuse the stored checkout URL.
- Added Paystack initialization, transaction verification and webhook signature unit tests; all passed in an isolated standard-library-only Go 1.23 harness.
- Full Go 1.24.13 tests, PostgreSQL 17 migration/integration tests, frontend dependency-backed typecheck/build and provider sandbox transactions remain outstanding. No merchant credentials were supplied.

## 2026-12-03 — Stage 2 security hardening continuation

- Final review found a refresh-token replay gap: the query only selected non-revoked sessions, so reuse of an already-rotated token returned `not found` without revoking its active replacement family, contrary to the Stage 2 integration-test expectation.
- Updated the interim query to lock and retrieve the session by token hash regardless of revocation state (`SELECT ... FOR UPDATE`).
- `RotateSession` now detects a previously revoked token and revokes every still-active session in its token family inside the same transaction. The row lock serializes concurrent refresh attempts using the same token; the second attempt observes the committed revocation and invalidates the family.
- Expired refresh sessions are now explicitly revoked with errors propagated instead of silently ignored.
- Updated the SQLC source query and Stage 2/handover documentation. Sequential and concurrent replay integration coverage is authored; execution remains blocked here by missing Go 1.24.13 and PostgreSQL.
- This closes the source-level refresh security defect. Stage 2 source implementation is complete; external Go/PostgreSQL/SQLC CI execution, SMTP delivery, frontend browser acceptance and production infrastructure/security sign-off remain to be performed.

## 2026-12-03 — Stage 6 administration foundation and architecture clarification

- Confirmed the backend remains a Go modular monolith, not a collection of independently deployed microservices. `cmd/api` and `cmd/worker` are separate processes built from the same Go module; domain packages remain within one deployable backend and share the PostgreSQL boundary.
- Added a dedicated `internal/admin` module for administration read models (user directory, aggregate overview and audit history), with HTTP transport adapters in `internal/httpapi/handlers`.
- Added permission-protected staff endpoints: `GET /staff/users` (`users.read`), `GET /staff/reports/overview` (`reports.read`) and `GET /staff/audit-logs` (`audit.read`). User directory supports bounded pagination, search and status filtering; responses omit password/session/security data.
- Replaced the previously speculative `/admin/users`, `/admin/reports` and `/admin/logs` frontend calls with actual implemented endpoints. Dashboard user count now comes from the backend aggregate.
- This is the first Stage 6 admin integration increment, not completion of the full admin suite. User mutation/role management, payment reconciliation UI, publisher/reward management and settings require separately designed domain workflows and permissions.


## 2026-12-03 — Stage 2 hardening continuation

- Added concurrent refresh-token replay integration coverage; verifies exactly one rotation succeeds and replay revokes the replacement token family.
- Added registration/verification/password-reset lifecycle integration coverage, including single-use reset tokens and session revocation.
- Made identity query access safe under concurrent first use; PostgreSQL unique conflicts now use SQLSTATE detection.
- Logout no longer masks session-revocation failures and cookie clearing preserves configured SameSite.
- Activated backend CI by moving its workflow to the repository root; SQLC generation is validated in CI.
- No Go tests, SQLC generation, migration execution or PostgreSQL integration tests could be run in this offline Go 1.23.2 environment.


## 2026-12-03 — Stage 2 source completion

- Removed the outbox repository's lazy-initialization race by avoiding mutation of shared query state on concurrent first use.
- Added process-local fixed-window rate limiting to sensitive auth endpoints and regression tests for threshold, `Retry-After` and client isolation.
- Enforced exact CORS origins, HTTPS origins and Secure cookies in production; validated SameSite values and required Secure when SameSite=None.
- Added service-level registration password length validation and PostgreSQL lifecycle coverage for login/session creation/logout revocation.
- Added SQLC vet to the root PostgreSQL 17 CI workflow.
- Reconciled Stage 2 documentation: source implementation is complete. Remaining tasks require external environments or operators: CI execution, SMTP delivery, frontend browser acceptance, distributed edge rate limiting, TLS/HSTS/proxy configuration and security sign-off.

- Implemented the missing worker configuration validator, covering database URL, outbox encryption secret, SMTP address/credentials/TLS, app base URL and production database TLS.
- Added opt-in trusted reverse-proxy CIDR validation and applied only those CIDRs to Gin's proxy trust configuration.

## 2026-12-03 — Stage 6 administration and operations expansion

- Expanded `internal/admin` with paginated role directory, read-only payment ledger, internal course contributor reporting and XP rewards leaderboard. Identity account status and role mutations live in `internal/identity`, preserving domain ownership.
- Account suspension/deactivation revokes active refresh sessions in the same transaction as the status change and audit record. Self-lockout is blocked; operations against Super Administrators require Super Administrator privileges.
- Role replacement is transactional, requires a reason, blocks self-role changes, validates role codes and serializes actor/target account locks before evaluating Super Administrator privileges. Granting `SUPER_ADMIN` is restricted to an existing Super Administrator; target sessions are revoked after role changes.
- Added permission-protected staff routes for user status, role management, payment records, contributors and rewards.
- Reworked the admin user, dashboard, reports, audit, contributor, rewards, payments and operations screens to use implemented Go endpoints and actual schema-backed data. Removed false dependency on legacy publisher/reward/settings API paths.
- Redirected legacy publisher workspace/public URLs into the supported staff/course experience, removed publisher navigation and unsupported commission pricing, and aligned pricing copy with free course learning plus optional course certificates.
- Payment operations are read-only by design; provider confirmation and webhook processing remain authoritative. Stripe remains primary internationally and Paystack remains Kenya-specific.
- Added Stage 6 database indexes in migration `000007_stage6_admin_operations`, OpenAPI path documentation, unit tests for pagination bounds and PostgreSQL integration tests for status/session revocation/audit and Super Admin grant protection.
- YAML parsing passed for OpenAPI and CI files; all admin TypeScript files passed TypeScript syntax transpilation; Go formatting passed. Full Go compile/tests and database integration tests remain blocked in this environment by the Go 1.24.13/PostgreSQL requirements.

## 2026-12-03 — Stage 6 administration UX follow-up

- Replaced native browser prompts for user suspension, deactivation and reactivation with an accessible confirmation dialog.
- Added explicit impact explanation, required audit reason, character count, pending state and inline mutation failure feedback.
- Kept all account-state authorization, audit and session-revocation decisions server-side.


## 2026-12-03 — Stage 7 production hardening increment

- Added API security response headers and production-only HSTS middleware.
- Bounded Stripe and Paystack webhook payload reads at 1 MiB and reject oversize requests with HTTP 413 rather than signature-checking truncated payloads.
- Changed access logging to use route templates instead of raw parameterized paths; query strings and request bodies remain excluded.
- Set a 32 KiB API request-header budget while retaining explicit server timeouts.
- Added frontend CI for locked install, typecheck, lint, Vitest and production build; added govulncheck to backend CI.
- Recorded the implementation and remaining external acceptance items in `backend/docs/STAGE-7-IMPLEMENTATION.md`.


Stage 7 production hardening continuation (2026-12-03):
- backend/cmd/api/main.go — distroless-compatible HTTP health-check command
- backend/cmd/api/healthcheck_test.go — healthy/unhealthy/unreachable health-check tests
- backend/Dockerfile — Go module verification, OCI metadata and container health check
- backend/docker-compose.yml — loopback-only local port publishing and API/worker runtime hardening
- backend/docs/STAGE-7-IMPLEMENTATION.md — container deployment hardening notes and verification record
- backend/docs/STAGE-7-HARDENING-AND-ACCEPTANCE.md — container acceptance checklist and local deployment guidance


## 2026-12-03 — Stage 7 disaster recovery

- Added PostgreSQL custom-format backup, checksum, manifest, production age encryption enforcement, guarded restore, and retention pruning scripts.
- Added disaster recovery runbook and Makefile targets.
- Changed container health status to database readiness and added shell syntax validation to backend CI.
- Added incident response and alert-signal runbook covering API/database, outbox, storage/ClamAV, payment providers and credential compromise.


## 2026-12-03 — Final deployment and launch preparation

- Added production Compose topology for the Next.js standalone web runtime, Go API, Go outbox worker and one-shot migration service.
- Production topology uses external TLS PostgreSQL, private external S3-compatible storage/ClamAV, loopback-only host bindings, read-only filesystems, dropped capabilities and bounded resources.
- Added frontend standalone Dockerfile, build-time public URL arguments, health endpoint and Docker ignore rules.
- Added production environment template, reverse-proxy example, deployment runbook and final release acceptance checklist.
- Corrected root migration inventory to include Stage 6 migration 000007.
- These are deployment assets and instructions; no cloud provisioning, credential setup, merchant approval or production acceptance is claimed.


## 2026-12-03 — Applied QA and regression-test expansion

- Added focused frontend route/RBAC tests for nested paths, prefix boundaries, unknown roles, staff/learner restrictions and landing routes.
- Added Stripe checkout request-contract, idempotency, provider-error, malformed-response and webhook-header negative tests.
- Added CORS preflight and cookie-CSRF middleware tests.
- Added `docs/quality/` QA prompt, test matrix, preliminary security review and execution report.
- Full test execution remains blocked in this workspace: Go 1.24.13 could not be downloaded because registry DNS/network access is unavailable, and `npm ci` could not reach the npm registry. The new tests are added but not represented as passing.


## 2026-12-04 — Quality assurance continuation

- Added production environment validator unit/regression tests (6 cases).
- Guarded Stripe and Paystack certificate fulfilment against invalid payment/order state transitions; added eight table-driven Go cases.
- Updated QA report and test matrix with executed checks and explicit toolchain blockers.


## 2026-12-05 — Final internal engineering completion pass

- Added Playwright configuration and 11 critical-journey browser tests for desktop/mobile Chromium, public discovery, catalogue/search, account validation, mocked registration/login, protected route redirects and learner/admin role boundaries.
- Added the `npm run e2e` script and made the root frontend CI install the browser runner, install Chromium and execute the browser suite after the production build.
- Removed path filters from the authoritative frontend workflow and deleted the stale duplicate frontend workflow whose working directory pointed to a missing `courverse` directory.
- Added a required non-empty `TEST_DATABASE_URL` guard before the backend PostgreSQL/race suite.
- Fixed auth restoration: the Zustand store now exposes `isRestoring`, defers persisted state hydration until the client effect, and waits for server `/auth/me` validation before protected layouts render or redirect. Learner and admin layouts now wait for restoration and enforce route authorization.
- Removed unsupported About-page metrics and founder-history claims, and removed the accidental duplicate `frontend/src/src/` tree.
- Expanded payment-state, Paystack signature clock-skew/wrong-secret and webhook body-boundary regression tests; added six PostgreSQL-backed Stripe/Paystack repository cases for mismatch, duplicate delivery, late event and concurrent certificate issuance. Execution remains pending PostgreSQL/Go 1.24.13.
- Added `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md` and reconciled QA, security, test matrix, handover and release-readiness documentation.
- Static checks passed: 6 Python validator tests, four YAML parses, five shell syntax checks, Python compilation, gofmt on 58 Go files, and syntax transpilation of 276 TypeScript/TSX files. Go/npm/PostgreSQL/Docker/provider/restore execution remains blocked or external; no production certification is claimed.

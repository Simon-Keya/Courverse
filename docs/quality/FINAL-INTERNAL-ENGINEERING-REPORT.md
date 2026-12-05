# Courverse — Final Internal Engineering Completion Report

**Review date:** 2026-12-05  
**Review scope:** Cumulative seven-stage modular-monolith source archive  
**Disposition:** Internal source completion pass applied; external validation remains required.  
**Architecture decision:** Preserve one Go modular monolith and the existing Next.js frontend. No microservice split or architecture rewrite was introduced.

## Executive summary

This pass completed the repository-side work that could be safely implemented and statically verified in the available environment. It adds a Playwright browser-test framework and 11 critical-journey test cases; expands payment-state and Paystack signature regression coverage; fixes an authentication hydration/route-guard defect; removes fabricated About-page scale and founder-history claims; removes a duplicate nested frontend source tree and a stale CI workflow; and tightens CI so database integration and browser tests are explicit required steps rather than optional omissions.

The work is **not a production certification**. The workspace has Go 1.23.2 while the repository pins Go 1.24.13, npm dependencies are not installed because registry access was unavailable in the previous install attempt, and there is no PostgreSQL or Docker runtime available here. Accordingly, the Go, Vitest, Playwright, TypeScript typecheck, ESLint, frontend production build, database migration/integration, container, provider sandbox and restore-drill results are not claimed as passed.

## Applied engineering changes

### 1. Playwright framework and browser journeys

Added:
- `frontend/playwright.config.ts` — CI-aware browser configuration, local Next.js production server, Chromium desktop and Pixel 7 mobile projects, traces/screenshots/videos on failure, CI retries and HTML/GitHub reporters.
- `frontend/e2e/critical-journeys.spec.ts` — 12 browser tests covering:
  - public home page and primary course/category navigation;
  - About-page capability copy and regression protection against unsupported scale claims;
  - course catalogue empty-state behavior with controlled API fixtures;
  - search query submission;
  - login validation;
  - registration validation;
  - reciprocal login/register navigation;
  - successful mocked registration to email verification;
  - successful mocked learner login to learner dashboard;
  - unauthenticated learner/staff/admin route redirects;
  - learner denial from the administrator workspace;
  - free course enrolment and first-lesson access, with an assertion that no payment request is initiated.
- `npm run e2e` script.

The CI workflow installs the Playwright runner explicitly after `npm ci`, installs Chromium and runs the suite on desktop and mobile Chromium. The runner is pinned to exact `@playwright/test@1.51.1` in CI and installed with `--no-save --package-lock=false` because the current offline workspace could not regenerate the npm lockfile. The attempt to regenerate the lockfile timed out against the npm registry. This remains an outstanding dependency reproducibility task: add a reviewed, current `@playwright/test` version to `devDependencies` and regenerate `package-lock.json` together in a connected environment. Do not commit a partial or hand-written lockfile entry.

The E2E API interactions are deterministic mocks. They validate frontend flows and routing, not real API/database integration. Staff authoring, review/publish, lesson completion, paid certificate checkout, provider webhook delivery and administrative mutation remain covered by backend tests and external acceptance rather than being represented as completed live browser journeys.

### 2. Payment and security regression coverage

- Extended the shared certificate-payment state table with unknown/empty states and failed/expired payment-to-pending-order combinations; all must fail closed.
- Extended webhook body-reader tests to cover an empty body as well as the exact maximum and over-limit payload boundaries.
- Added Paystack timestamped webhook-signature tests for both past and future clock skew beyond the five-minute tolerance and for a signature generated with the wrong webhook secret.
- Retained the existing provider contract tests for Stripe checkout construction/failure paths, Stripe webhook signatures, Paystack initialization/verification and CORS/CSRF middleware.
- Retained the shared `canFulfillPaidOrder` invariant used by both Stripe and Paystack: pending payment/order pairs may be fulfilled; an already succeeded/paid pair is idempotent; failed, expired, cancelled, unknown or inconsistent pairs are rejected.
- Added `backend/internal/certificates/repository_integration_test.go` with disposable-record PostgreSQL fixtures and six repository integration cases: Stripe amount/currency/reference mismatch, duplicate delivery idempotency, concurrent distinct success events issuing at most one certificate, late success on a failed order, Paystack duplicate-delivery idempotency and Paystack amount mismatch. These tests are wired into the existing `TEST_DATABASE_URL`-guarded backend race job.

The new repository-level payment tests are present but have not been executed in this workspace because Go 1.24.13/PostgreSQL are unavailable. Their presence is not reported as a passing integration result.

### 3. Source-level findings and fixes

**Authentication restoration race (fixed):** `StaffLayout` selected `isRestoring` from the Zustand auth store, but the state was not declared in the store. More importantly, the root `AuthProvider` called `/auth/me` asynchronously while route layouts could redirect before session restoration completed. This could misroute a valid returning user and was also a TypeScript type error. The store now has an explicit restoration state, persisted-state hydration is deferred until the client effect to avoid SSR/localStorage hydration mismatch, and `AuthProvider` verifies the server session before clearing the restoration state.

**Protected learner routes (fixed):** the learner route-group layout previously rendered without a common authentication/role guard. It now waits for restoration, redirects unauthenticated visitors to login with the requested callback path, and checks the existing role-route map before rendering protected learner pages. The admin layout now also waits for restoration and renders a loading boundary while redirecting unauthorized users. Backend authentication and permission checks remain the actual security boundary.

**Unsupported public claims (fixed):** the About page presented invented platform metrics and a first-person founder-history narrative without evidence. It now describes implemented platform capabilities rather than fabricated user/course/certificate counts or invented history.

**Duplicate source tree (fixed):** removed `frontend/src/src/`, a nested duplicate copy of 13 frontend files. Twelve files were byte-identical to active source and the remaining duplicate `permissions/roles.ts` was stale. The active `frontend/src/` tree is authoritative.

**Stale CI workflow (fixed):** removed `frontend/.github/workflows/ci.yml`, which ran from a non-existent `courverse` directory and duplicated the authoritative repository-root frontend workflow.

**Payment state transition (fixed in preceding QA pass):** shared fail-closed payment/order state validation prevents late success events from reviving terminal or inconsistent orders.

No additional confirmed backend exploit was established by this bounded source review. Several backend handlers still contain direct SQL; this is a documented modular-monolith boundary-hardening task, not a reason to split the application into services.

## Seven-stage source review

| Stage | Source reviewed | Assessment and remaining work |
|---|---|---|
| 1 — Architecture and product foundation | Architecture requirements, workflows, domain/data/API/security/frontend/infrastructure documents, modular-monolith package map, OpenAPI contract | Architecture remains coherent as one Go module with separate API and worker processes and PostgreSQL. Preserve this structure. Some feature handlers still issue SQL directly; progressively move those queries behind domain repository interfaces without changing deployment topology. |
| 2 — Identity and backend foundation | Config, identity service/repository, password/token security, HTTP middleware, API/bootstrap/worker commands, outbox and migrations | Argon2id with legacy bcrypt upgrade, opaque refresh tokens, token-family replay revocation, server-side permission checks, origin-based CSRF and exact-origin CORS are present. Fixed the frontend auth restoration race and missing restoration-state contract. Full Go, PostgreSQL, race and SMTP execution remains outstanding. |
| 3 — Catalogue, Course Studio and secure assets | Catalogue handlers/domain, course versioning, staff assignment, asset upload/complete/download, S3 and ClamAV | Source includes versioned course content, role/assignment checks, bounded file reservations, MIME sniffing, malware scanning and ETag-guarded promotion from staging to final object keys. Full PostgreSQL/object-store/ClamAV adversarial integration and ownership-boundary tests remain required. |
| 4 — Learning and assessment | Learning repository/handlers, enrollment entitlements, lesson progress, course completion, assessment attempts/submission | Free enrollment and entitlement-backed learning paths are present; progress and assessment state are persisted in PostgreSQL. Integration coverage for concurrent attempts, completion idempotency, answer ownership and entitlement revocation should be expanded and run against PostgreSQL 17. |
| 5 — Certificates and payments | Certificate repository/handlers, PDF generation, Stripe/Paystack clients, payment migrations and webhook routes | Optional certificate checkout is separate from free learning. Provider signature/verification, amount/currency/reference checks and transactional event processing are present. Fixed payment/order state validation and expanded signature/boundary tests. PostgreSQL-backed duplicate/replay/concurrency/reconciliation cases, PDF visual/Unicode acceptance and provider sandbox tests remain required. |
| 6 — Administration and operations | Admin repository/handlers, route permissions, audit trail, user status/role changes, reports, payment ledger, certificates and migration 000007 | Server-side permission middleware is applied to sensitive administration routes; status/role changes and certificate actions have audit-related coverage. Validate every role/permission combination and transaction/audit invariants in PostgreSQL and a staging browser session. Payment state remains provider-controlled; no manual payment-success override is introduced. |
| 7 — Production hardening and operations | Production Compose, Dockerfiles, environment validator, Caddy example, backup/restore/prune scripts, disaster recovery, incident response and release checklist | Hardened deployment templates and runbooks exist. Static config/script checks passed. Actual image build/runtime, TLS ingress, secrets, monitoring/alerts, encrypted off-host backup, restore drill, RPO/RTO confirmation and incident exercise remain operator tasks. |

## CI enforcement changes

- Frontend CI now runs on every push and pull request to `main`/`develop`, without path filters that could silently skip frontend checks when a change is incorrectly classified.
- The stale nested frontend workflow was removed; only `.github/workflows/frontend-ci.yml` is authoritative for the frontend.
- Frontend CI runs `npm ci`, installs the browser runner, TypeScript, ESLint, Vitest, production build, Chromium installation and Playwright critical journeys. Any failed step fails the job.
- Backend CI provisions PostgreSQL 17 and Go 1.24.13, validates scripts, downloads/verifies modules, runs `govulncheck`, SQLC generate/vet, gofmt, Go tests, vet/builds, migrations and race-enabled tests.
- The database/race step now explicitly asserts `TEST_DATABASE_URL` is non-empty before executing `go test -race -p 1 ./...`, preventing integration tests from silently skipping because the CI environment variable was omitted.
- Branch protection must still be configured in GitHub to require both workflow checks. Workflow files cannot enforce repository branch-protection settings themselves. A read-only GitHub check identified `Simon-Keya/Courverse`. Its `main` branch is currently unprotected, with required status checks disabled; the Actions API reports zero workflow runs and the remote `.github/workflows` directory is absent. The connected identity has `pull` but no `push` or `admin` permission, so the release workflows could not be published and branch protection could not be enabled. See `docs/quality/BRANCH-PROTECTION.md` for the verified state and administrator steps.

## Verification executed in this workspace

| Check | Result |
|---|---|
| Production environment validator | **Passed:** 6 Python tests executed, 6 passed. |
| YAML parsing | **Passed:** both active CI workflows, production Compose and backend Compose parsed. |
| Shell syntax | **Passed:** backup, restore, prune, PostgreSQL migration smoke and frontend pre-commit scripts (5). |
| Python compilation | **Passed:** production environment validator and its test module. |
| Go formatting | **Passed:** all 58 Go source files are gofmt-clean. |
| TypeScript/TSX syntax transpilation | **Passed:** 276 files, zero syntax diagnostics. This is syntax-only, not typechecking. |
| Frontend package JSON | **Passed:** `package.json` and `package-lock.json` parse as JSON. |
| Source test inventory | 66 Go test functions, 8 Vitest cases, 12 Playwright cases and 6 Python validator tests are present. These are counts, not all passing execution results. |
| Go unit/integration tests, vet, build and race | **Not run:** installed Go is 1.23.2; module requires Go 1.24.13 and toolchain download was blocked by network/DNS. |
| Frontend typecheck, ESLint, Vitest, Next build and Playwright | **Not run:** `node_modules` is absent; the prior npm registry install attempt timed out / was blocked by DNS. |
| PostgreSQL migration and integration suite | **Not run:** no local PostgreSQL service/client available. CI provisions PostgreSQL 17. |
| Docker image/Compose runtime | **Not run:** Docker CLI/daemon unavailable. |
| Live SMTP, S3, ClamAV, Stripe and Paystack | **Not run:** external services and credentials unavailable. |
| Backup restore drill / penetration test | **Not run:** require isolated infrastructure and operator/security ownership. |

## Test counts and what they mean

- **66 Go test functions:** source inventory; no Go test execution result is claimed.
- **8 Vitest cases:** source inventory; no Vitest execution result is claimed.
- **12 Playwright cases:** source inventory; browser tests have not run in this offline workspace.
- **6 Python validator tests:** actually executed and passed in this workspace.

## Remaining external validation gates

1. Publish this release to `Simon-Keya/Courverse` using an account with push permission. The currently connected GitHub identity is read-only; the remote `main` branch is unprotected, has no required checks, and the remote repository currently has no `.github/workflows` directory or Actions runs. Then run the two workflows on the release commit and configure branch protection requiring both checks.
2. Resolve all Go 1.24.13 test/vet/build/race and `govulncheck` findings; confirm PostgreSQL integration tests execute rather than skip.
3. Install the locked frontend dependencies, pin Playwright in `devDependencies` and regenerate the lockfile, then pass typecheck, lint, Vitest, Next build and Playwright on desktop/mobile Chromium.
4. Run PostgreSQL migration/integration tests, including the new Stripe/Paystack repository cases for mismatches, duplicate delivery, late events and concurrent certificate issuance; add any additional cases exposed by CI.
5. Run API-level author/reviewer/publisher/admin permission matrix tests and learner course-progress/assessment completion journeys.
6. Build and run production containers; validate TLS/CORS/cookies/trusted proxies, secret management, S3/ClamAV, SMTP and monitoring.
7. Complete Stripe and Paystack sandbox transactions and webhook replay/reconciliation tests using approved test credentials.
8. Perform an encrypted backup and isolated restore drill; record verified RPO/RTO.
9. Complete independent security review/DAST, accessibility review and production-like browser acceptance.

## Release decision

**Internal source completion pass: applied. GitHub publication and branch protection: blocked by repository permissions. Production launch: not cleared.** The cumulative archive is suitable for the next connected CI/staging validation pass, not for an unverified production deployment. This continuation adds one further Playwright regression for free enrolment without payment; the total browser inventory is now 12. No external validation, production deployment, provider approval or security certification is implied by this report.


## 2026-12-05 R3 continuation addendum

- Pinned the CI Playwright bootstrap install to exact version `1.51.1`; added explicit frontend/backend job timeouts and concurrency cancellation. The package lock remains intentionally unchanged because registry access timed out and package metadata was not cached. The connected environment must add the dependency and regenerate the lockfile; no integrity fields were fabricated.
- Reconciled remote repository topology and documented safe publication choices. `Simon-Keya/Courverse` is a frontend repository with the project nested under `courverse/`; its workflow is also nested and therefore not discovered. `Simon-Keya/Courverse-backend` is a separate legacy NestJS backend under `courverse-backend/`. Both have zero Actions runs. The cumulative release combines Next.js and the Go modular monolith. A migration/consolidation choice and write/admin permissions are prerequisites to publication.
- No remote write was attempted because the available GitHub identity has `pull` permission only. Branch protection cannot be activated by this connection.
- Revalidation after this continuation: production environment validator 6/6 tests passed; four YAML files parsed; package and lock JSON parsed; five shell scripts passed syntax checks; all 58 Go files are gofmt-clean. Playwright, TypeScript typecheck, ESLint, Vitest, Go tests/build/vet/race, PostgreSQL and Docker remain unexecuted due the previously documented environment blockers.
- The updated archive is a release candidate for an authorized repository migration and connected CI run, not a claim that the outstanding remote/dependency tasks are complete.

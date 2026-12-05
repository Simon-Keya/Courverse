# Courverse Test Matrix — Final Internal Pass

This matrix inventories the current automated tests and distinguishes source presence from execution evidence. The detailed stage review and final execution table are in `FINAL-INTERNAL-ENGINEERING-REPORT.md`.

| Area | Test locations | Coverage focus | Execution status in this workspace |
|---|---|---|---|
| Identity/session lifecycle | `backend/internal/identity/repository_integration_test.go`, `backend/internal/httpapi/handlers/auth_test.go` | Registration/login lifecycle, refresh rotation/replay family revocation, logout/session behavior | Not run — Go 1.24.13 unavailable; PostgreSQL integration requires CI DB |
| Passwords/tokens/encryption | `backend/internal/security/security_test.go` | Argon2id, legacy bcrypt upgrade, token expiry/signature, outbox encryption | Not run — Go 1.24.13 unavailable |
| Configuration | `backend/internal/config/config_test.go` | Production TLS, CORS, cookies, SMTP, storage and proxy validation | Not run — Go 1.24.13 unavailable |
| HTTP middleware | `backend/internal/httpapi/middleware/*_test.go` | Rate limits, security headers, CORS, cookie CSRF and safe methods | Tests present; not run — Go 1.24.13 unavailable |
| Catalogue/course validation | `backend/internal/httpapi/handlers/catalog_test.go`, `backend/internal/catalog/immutability_integration_test.go` | Course fields, URL validation, certificate pricing, immutable published snapshots | Tests present; PostgreSQL integration not run |
| Asset/storage | `backend/internal/httpapi/handlers/assets_test.go`, `backend/internal/storage/clamav_test.go` | MIME allowlist, content matching, clean/infected scanner behavior | Tests present; not run; live object storage/ClamAV not available |
| Learning/progress/assessment | `backend/internal/learning/repository.go`, handlers and routes | Free enrollment, entitlement, lessons, progress, completion and attempts | Source reviewed; add/run more PostgreSQL concurrency and ownership tests |
| Payments/certificates | `backend/internal/certificates/*_test.go`, `backend/internal/certificates/payment_state_test.go`, `backend/internal/certificates/repository_integration_test.go`, `backend/internal/httpapi/handlers/certificates_test.go` | Stripe/Paystack contracts, signatures, bounded payloads, fail-closed state matrix, amount/currency/reference mismatch, duplicate delivery, late event, concurrent Stripe issuance, PDF generation | Unit and PostgreSQL integration tests present; not run — Go 1.24.13/PostgreSQL unavailable |
| Outbox/email | `backend/internal/outbox/*_test.go`, `backend/internal/mailer/smtp_test.go` | Claim/retry/concurrency, payload cleanup, email handling | Tests present; not run — Go 1.24.13 unavailable |
| Admin operations | `backend/internal/admin/*_test.go` | Pagination, status/role changes, Super Admin safeguards, audit/session revocation | Tests present; PostgreSQL integration not run |
| Frontend RBAC | `frontend/src/permissions/roles.test.ts` | Route boundaries, role allow/deny, landing pages, unknown roles | 8 Vitest cases in inventory; not run — npm dependencies unavailable |
| Frontend browser journeys | `frontend/e2e/critical-journeys.spec.ts`, `frontend/playwright.config.ts` | Home/catalogue/search, About claims, auth validation, registration/login routing, unauthenticated guards, learner/admin role boundary, free enrolment without payment, desktop/mobile Chromium | 12 Playwright cases added; not run in this workspace |
| Frontend auth restoration | `frontend/src/store/auth.store.ts`, `frontend/src/providers/AuthProvider.tsx`, learner/admin/staff layouts | Deferred persisted-state hydration, server session validation, protected-route loading/redirect behavior | Source fix applied; full typecheck/browser execution pending |
| Database migrations | `backend/tests/postgres-migration-smoke.sh`, `backend/db/tests/assert_schema.sql` | Empty DB migration application and schema assertions | Not run locally; backend CI provisions PostgreSQL 17 |
| Operations scripts | `backend/ops/*.sh`, `backend/tests/postgres-migration-smoke.sh` | Backup/restore/prune syntax and operational behavior | Shell syntax passed; backup/restore execution not run |
| Production environment | `deploy/validate-production-env.py`, `deploy/tests/test_validate_production_env.py` | Fail-closed secrets, TLS, cookies, CORS, provider config and CA checks | **Passed:** 6 Python tests executed and passed |

## Explicit coverage gaps before launch

1. Execute the added PostgreSQL-backed payment repository tests on PostgreSQL 17 and add any provider-specific cases exposed by the run (including Paystack concurrency/reconciliation if needed).
2. PostgreSQL-backed learning tests for concurrent assessment attempts, completion idempotency, object ownership and entitlement revocation.
3. Complete staff author/reviewer/publisher browser journey from course creation through review, changes, approval and publication.
4. Authenticated learner browser journey through free enrolment, lesson completion, assessment submission and certificate eligibility.
5. Provider sandbox/browser journey for optional paid certificate checkout, provider webhook delivery, reconciliation and replay.
6. Accessibility checks (keyboard, focus order, labels, contrast and screen reader) and browser console/network error review.
7. Isolated PostgreSQL backup/restore drill and S3/ClamAV/SMTP integration runs.

## Execution evidence

The workspace executed six production environment validator tests successfully, parsed four YAML files, validated five shell scripts, compiled two Python modules, checked all 58 Go files with gofmt and syntax-transpiled 276 TypeScript/TSX files with zero syntax diagnostics. These checks do not substitute for Go tests, TypeScript typechecking, ESLint, Vitest, Next build, Playwright, PostgreSQL or Docker execution. See the final engineering report for exact blockers.

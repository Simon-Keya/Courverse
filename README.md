# Courverse — Cumulative Project Handover

This archive combines the supplied Stage 1 architecture, Stage 2 Go backend, Stage 3 catalogue/Course Studio and secure resource-storage overlay, the cumulative Stage 4 learning engine, Stage 5 certificate/payment work, Stage 6 administration and platform operations, and the existing Next.js frontend. The legacy NestJS backend archive is intentionally excluded; the active backend is Go.


> **Current status (2026-12-05):** Use `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md` as the authoritative current engineering and verification record. Earlier progress notes in this handover/changelog are historical snapshots and may describe an earlier stage of implementation. The final internal pass added Playwright browser tests, fixed frontend auth restoration and route guards, removed unsupported About-page claims, removed duplicated frontend source and the stale duplicate CI workflow, and tightened the required CI gates. Go/npm/PostgreSQL/Docker/provider execution remains pending; this archive is not production-certified.

## Repository layout

- `backend/` — Go 1.24.13 modular monolith, Gin, pgx/v5, PostgreSQL migrations, storage, learning and certificate modules.
- `frontend/` — Next.js 15 / React 19 application, with Stage 3 and cumulative learner/staff/certificate screens overlaid.
- `backend/docs/architecture/` — Stage 1 architecture, ADRs and the current modular-monolith package map.
- `backend/docs/stages/` — Stage 5 certificate and payment implementation notes and remaining acceptance work.
- `backend/docs/STAGE-7-HARDENING-AND-ACCEPTANCE.md` — production acceptance checklist.
- `.github/workflows/backend-ci.yml` — active repository-root Go/PostgreSQL 17/SQLC CI workflow.
- `deploy/` — production Compose topology, Next.js standalone deployment, reverse-proxy example and environment template.
- `RELEASE-READINESS.md` — final operator, security, payment and end-to-end launch acceptance record.

## Database migration order

Apply migrations in lexical order:

1. `backend/db/migrations/000001_initial_schema.up.sql`
2. `backend/db/migrations/000002_catalogue_course_studio.up.sql`
3. `backend/db/migrations/000003_course_asset_storage.up.sql`
4. `backend/db/migrations/000004_stage5_payment_integrity.up.sql`
5. `backend/db/migrations/000005_payment_country.up.sql`
6. `backend/db/migrations/000006_payment_checkout_url.up.sql`
7. `backend/db/migrations/000007_stage6_admin_operations.up.sql`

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
- Stripe API/webhook secrets for explicitly enabled international markets and Paystack credentials for Kenya-specific M-Pesa/card checkout. Configure the Paystack webhook in its dashboard; production endpoints must use HTTPS. No credentials are included.

## Current known gaps

- Identity and outbox queries are encapsulated behind repository boundaries. The handwritten `dbq` layer is not represented as generated code; root CI validates SQLC generation and vet. Later feature modules own their query extraction.
- The backend follows the modular-monolith deployment model in ADR-001. See `backend/docs/architecture/13-modular-monolith-package-map.md` for package responsibilities and the remaining boundary-hardening caveat: some handlers still execute SQL directly.
- Stage 2 source implementation is complete, including refresh replay protection, auth rate limits, strict production cookie/CORS validation and identity/outbox repository boundaries. External Go 1.24.13/PostgreSQL 17 CI execution, SMTP delivery, frontend browser acceptance and production infrastructure/security sign-off remain outstanding. Stage 3 also requires Go/PostgreSQL integration verification.
- Stage 5 uses Stripe as the primary international provider for explicitly allowlisted markets and Paystack for Kenyan M-Pesa/card checkout. Kenyan Stripe availability is opt-in and must be confirmed against the merchant account; both learner country and certificate currency must be explicitly allowlisted. Paystack test-mode, webhook, reconciliation and production acceptance remain outstanding.
- Certificate PDF rendering needs Unicode, print-layout and visual acceptance.
- Certificate revocation/reissuance endpoints and the admin screen are implemented; some permission/status/audit integration tests are present but unexecuted here, and the complete authorization/transaction matrix still requires PostgreSQL staging acceptance.
- Stage 6 administration is substantially implemented: paginated user administration, audited account status and role changes with Super Admin safeguards, live operational reports, audit search, a read-only payment ledger, internal staff contributor reporting, XP rewards leaderboard and deployment-operations guidance. Migration 000007 adds admin query indexes. Stage 6 staging/browser/security acceptance remains outstanding; payment mutation/reconciliation is intentionally provider-controlled rather than a manual admin override. See `backend/docs/EXTERNAL-VERIFICATION-STAGE6.md` for the remaining staging acceptance checklist.

## Production deployment preparation

See `deploy/README.md` for the production topology and deployment procedure. The production Compose stack uses an external TLS-enforced PostgreSQL database, external private object storage and ClamAV, separate API/worker processes from the same Go image, and a Next.js standalone web runtime. It binds public-facing application ports to host loopback for a separate TLS ingress. The deployment template is not a live deployment and still requires operator-provided infrastructure, credentials, merchant approval and acceptance evidence.

## Honesty of verification

The final internal source review and actual checks are recorded in `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md`. In this workspace, six Python environment-validator tests passed; YAML, shell syntax, Python compilation, Go formatting and TypeScript syntax transpilation passed. The Go suite/build/vet/race checks, frontend typecheck/lint/Vitest/build/Playwright, PostgreSQL migrations/integration, Docker runtime, live provider tests and backup restore drill were not executed because the required toolchains or services were unavailable. Do not interpret source test counts or syntax checks as full test passes.

## Quality assurance and code review

The applied repository-wide QA prompt, test matrix, security review and evidence-based execution report are maintained under `docs/quality/`.

Run the production environment validator regression suite from the repository root:

```bash
python3 -m unittest discover -s deploy/tests -v
```

Run the complete backend and frontend gates using the toolchain versions declared by the repository and CI workflows; see `docs/quality/QUALITY-ASSURANCE-REPORT.md` for the exact commands, results and environment blockers recorded in the latest pass. Do not treat syntax checks as substitutes for full tests, and do not deploy until all required gates and external acceptance steps are complete.

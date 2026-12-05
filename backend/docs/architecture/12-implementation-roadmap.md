# 12 — Implementation roadmap and acceptance

## Stage 1 status

Architecture package prepared from source inspection. The following decisions are established: free learning at launch; optional per-course paid/free certificates; independent completion; internal staff authoring; Go/Gin modular monolith; PostgreSQL; Next.js retained; no mandatory publisher accounts.

## Decisions to confirm before implementation

1. Currency/country policy and M-Pesa account/business entity.
2. Certificate issuer legal name, template, signature/seal and PDF branding.
3. Course completion policy defaults and whether final assessments are mandatory.
4. Whether content is pinned to enrolment version or learners migrate to latest published version.
5. Whether ratings/reviews are in launch scope.
6. Which optional existing features (wishlist, XP, badges, challenges, real-time notifications) are launch-critical.
7. Email provider and object-storage provider.
8. Privacy, retention, age and account-deletion policy.

## Stage 2 — Go foundation and schema

- Initialise Go module, config, slog, Gin router, PostgreSQL pool, health checks.
- Add migrations, sqlc generation, testcontainers and CI.
- Implement identity, session, permissions and audit foundations.
- Acceptance: clean startup, migrations repeat safely, DB integration tests, auth/session security tests.

## Stage 3 — Catalogue and Course Studio

- Categories, courses, staff assignments, course lifecycle, content versions and resource storage.
- Acceptance: author/reviewer/admin workflows enforce permissions and immutable published snapshots.

## Stage 4 — Learning engine

- Free enrolment, entitlements, lesson content, progress, assessments, attempts, grading and completion.
- Acceptance: no payment required for learning; no answer-key leakage; progress and completion idempotent; version history preserved.

## Stage 5 — Certificates and optional payments (Stripe + Paystack)

- Certificate eligibility, free issuance, paid certificate orders, Stripe and Paystack hosted checkout, verified webhooks, payment status confirmation, PDF, verification and revocation.
- Acceptance: payment mismatch never issues certificate; duplicate callback/order cannot duplicate payment or credential; failed payment never removes completion; free certificate needs no order.

## Stage 6 — Frontend integration and administration

- Replace the legacy external-publisher model with internal staff assignments; retain one Next.js frontend and the Go modular monolith.
- Implement admin user search/pagination, account suspension/reactivation/deactivation, guarded role assignment, operational reports, audit history, read-only payment ledger, contributor directory and XP leaderboard.
- Keep payment state provider-authoritative; do not expose manual paid-state overrides or secrets in admin settings.
- Acceptance: PostgreSQL integration tests for role/status safeguards, staging checks with ADMIN and SUPER_ADMIN accounts, browser tests for responsive/accessibility states and payment-ledger comparison with provider sandbox records.

## Stage 7 — Migration, production hardening and launch

- Legacy data migration rehearsal, reconciliation, backups/restore, monitoring, security review, load tests and operational runbooks.
- Acceptance: documented rollback, zero unresolved critical data mismatches, payment reconciliation tested, backup restore proven.

## Stage 1 exit checklist

- [x] Existing frontend/backend inventories inspected.
- [x] Product/business model documented.
- [x] Core workflows documented.
- [x] Domain boundaries and invariants documented.
- [x] ERD and schema baseline drafted.
- [x] API surface and security contract documented.
- [x] Frontend migration direction documented.
- [x] Legacy migration inventory documented.
- [ ] Open product decisions confirmed by owner.
- [ ] OpenAPI expanded to every request/response schema and validated.
- [ ] Database schema reviewed and approved before migration implementation.

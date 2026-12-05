# Stage 7 — Hardening & acceptance checklist

Implementation notes are recorded in `STAGE-7-IMPLEMENTATION.md`. Checked source items below mean implemented in the repository, not externally accepted or production verified.

## Security

- [ ] Access tokens short-lived; refresh rotation verified
- [ ] Password hashing Argon2id only
- [ ] No client-supplied role/userId trusted for authorization
- [ ] CSRF origin checks on cookie-authenticated mutating requests
- [ ] Stripe webhook signature, timestamp, amount, currency, session and order reference verified
- [ ] Payment event receipt and fulfillment are transactionally idempotent
- [ ] Paystack webhook signature and Verify Transaction confirmation tested in sandbox before fulfillment
- [ ] Asset uploads: size, MIME, signature, ClamAV fail-closed, private bucket
- [ ] Learner downloads require active entitlement
- [ ] Secrets only from environment (no hardcoded payment/DB keys)
- [x] API security response headers and production-only HSTS middleware
- [x] Bounded webhook body reads with explicit oversized-payload rejection
- [x] Access logs use route templates and omit query strings/request bodies
- [x] API server header-size limit and explicit HTTP timeouts
- [x] Frontend CI workflow and Go vulnerability scan step added
- [x] API/worker container read-only filesystem, dropped capabilities, no-new-privileges and resource limits
- [x] Local Compose service ports bound to loopback
- [x] Distroless-compatible API container health check with unit coverage
- [ ] Production: `COOKIE_SECURE=true`, `STORAGE_USE_SSL=true`, strong `ACCESS_TOKEN_SECRET`

## Database

- [x] Custom-format PostgreSQL backup script with archive validation, SHA-256 sidecars and non-secret manifest
- [x] Production backup encryption enforced when using the backup script (`age` recipient required)
- [x] Destructive restore requires explicit target database confirmation and verifies checksum/source manifest
- [x] Retention pruning restricted to Courverse backup filename patterns
- [ ] Off-host backup replication, retention lock and quarterly restore drill
- [ ] Configure hosting/database/worker/provider alerts and assign named on-call responders

- [ ] Fresh DB: migrations 000001 → 000007 apply cleanly on PostgreSQL 17
- [ ] Rollback scripts reviewed for 000002/000003/000004/000005/000006
- [ ] Payment provider/order and checkout-session uniqueness constraints verified; billing country and hosted checkout URL migrations verified
- [ ] Indexes present on enrollments, sessions, outbox, certificates and payments
- [ ] SQLC v1.29.0 generation and generated repository integration completed (outstanding)

## Backend acceptance commands

```bash
cd backend
go mod tidy
gofmt -w .
go vet ./...
go test ./... -count=1
go test -race ./internal/identity/... ./internal/outbox/... ./internal/learning/... ./internal/certificates/... -count=1
go build -o bin/api ./cmd/api
go build -o bin/worker ./cmd/worker
```

## Frontend acceptance

A separate `.github/workflows/frontend-ci.yml` runs the commands below on frontend changes. This workflow has not yet been executed in this environment.

```bash
cd frontend
npm ci
npm run typecheck
npm run lint
npm test
npm run build
```

## Browser smoke (minimum)

1. Register learner → login → logout.
2. Discover published course → enrol without payment.
3. Open lesson → mark complete → progress updates.
4. Take assessment (auto-grade and manual-grade paths where configured).
5. Complete course → free certificate or optional paid certificate.
6. Public `/verify/{credentialId}` and PDF download.
7. Duplicate/replayed payment callback cannot issue a duplicate certificate.
8. Altered amount, currency, session or order reference is rejected.
9. Failed/expired checkout does not issue a certificate.
10. Staff: create course, assign staff, upload resource, submit/review/publish.
11. Admin category manage; non-staff blocked from `/staff`.

## Stripe sandbox

```bash
export STRIPE_SECRET_KEY=sk_test_...
export STRIPE_WEBHOOK_SECRET=whsec_...
stripe listen --forward-to localhost:8080/api/v1/payments/stripe/webhook
# Card: 4242 4242 4242 4242
```

## Paystack Kenya payments (outstanding)

Run Paystack sandbox M-Pesa and card checkout tests with a verified Kenyan business account, public HTTPS webhook and dashboard signing secret. Confirm raw-body signature verification, Verify Transaction matching, duplicate-event idempotency and delayed-webhook reconciliation. Do not treat the browser redirect or webhook payload alone as payment proof.

## SQLC

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0
sqlc generate
```

The checked-in SQL query sources are present, but generated code and repository conversion must be run and verified before Stage 2 is accepted.

## Container verification

```bash
cd backend
docker compose config
docker compose build --no-cache api worker
docker compose up -d postgres migrate api
docker compose ps
# Confirm the API container reports healthy and the host-only endpoint responds.
curl --fail http://127.0.0.1:8080/health/live
```

The checked-in Compose file is intentionally a local development stack. Published ports bind to `127.0.0.1`; put a production API behind a TLS ingress rather than exposing the container port directly. Do not reuse the local Postgres credentials or local MinIO defaults in production. Apply secret management, database/storage TLS, private networking, backups, and deployment-specific resource controls.

## Disaster recovery

See `STAGE-7-DISASTER-RECOVERY.md` for backup, encryption, restore, retention and recovery-drill procedures. See `STAGE-7-INCIDENT-RESPONSE.md` for severity, alert signals and response procedures. The scripts do not upload backups off-host; operators must configure private off-host replication and test restores before production sign-off.

## Production notes

The API security-header middleware adds HSTS only in production when secure cookies are enabled. It intentionally omits `includeSubDomains`; enable broader HSTS policies at the edge only after confirming every affected subdomain is HTTPS-ready.

- Private S3-compatible bucket + ClamAV mandatory when storage is enabled.
- Configure CORS to the exact frontend origin.
- Document owner-held secrets; never commit `.env`.
- Health: `/health/live`, `/health/ready`.


## Frontend browser regression gate (2026-12-05)

The repository-root `.github/workflows/frontend-ci.yml` now runs the Playwright critical-journey suite on desktop and mobile Chromium after the production build. The suite covers public discovery, catalogue/search, auth validation, mocked registration/login, and learner/staff/admin route boundaries. It is a frontend regression gate, not a substitute for staging workflows using real Go API identities, provider sandboxes, storage, email and PostgreSQL.

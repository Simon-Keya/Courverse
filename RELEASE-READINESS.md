# Courverse final deployment and launch readiness

This checklist is the handoff boundary between source implementation and operator-controlled launch. A checked item must be supported by an execution record, not merely by the presence of a script or configuration file.

## Release artifacts and deployment

- [ ] Select and tag the exact reviewed source commit; record backend/frontend image digests.
- [ ] Run the pinned backend and frontend CI workflows successfully, including the Playwright desktop/mobile Chromium journey suite.
- [ ] Build production API, worker and Next.js standalone images from the tagged commit.
- [ ] Review dependency and container vulnerability reports; resolve or formally accept every high/critical finding.
- [ ] Configure production deployment from `deploy/compose.production.yml` and `deploy/.env.production`.
- [ ] Verify DNS, HTTPS, TLS renewal, reverse-proxy headers, exact CORS origins and trusted proxy CIDRs.
- [ ] Verify frontend build-time `NEXT_PUBLIC_API_URL` and `NEXT_PUBLIC_SITE_URL` values.

## Data, recovery and operations

- [ ] PostgreSQL 17+ is private, TLS-enforced, backed up off-host and monitored.
- [ ] Migrations `000001` through `000007` apply successfully to a clean PostgreSQL database and a representative staging copy.
- [ ] Run and document a restore drill to a separate database; verify checksum, decryptability and application-level records.
- [ ] Confirm backup retention, encryption-key custody, access control and recovery-point/recovery-time objectives with the service owner.
- [ ] Configure private S3-compatible storage, bucket policy, lifecycle/retention, TLS and ClamAV availability/fail-closed behavior.
- [ ] Configure SMTP sender authentication, TLS, SPF, DKIM and DMARC; test verification and password-reset delivery.
- [ ] Configure alerts for API readiness, database capacity/connections, worker/outbox backlog, dead letters, storage/scanner failures, certificate issuance failures and payment webhook errors.
- [ ] Assign named primary/backup operators and test incident escalation.

## Security and identity

- [ ] Use distinct high-entropy `ACCESS_TOKEN_SECRET` and `OUTBOX_ENCRYPTION_KEY`; store in a secret manager and document rotation/recovery.
- [ ] Confirm `COOKIE_SECURE=true`, exact HTTPS CORS origin, SameSite policy, cookie domain and trusted proxy ranges.
- [ ] Confirm no development credentials, debug logging, mock data or local-only service endpoints in production.
- [ ] Bootstrap exactly one first Super Admin using the one-time CLI; remove temporary bootstrap credentials immediately.
- [ ] Test learner, staff, admin and Super Admin authorization boundaries with separate accounts.
- [ ] Complete independent security review, including CSRF, session rotation/replay, rate limits, upload scanning, private asset access and administrative audit trail.

## Payments and commercial readiness

- [ ] Stripe merchant account is approved for each enabled country/currency; configure only verified allowlist pairs.
- [ ] Paystack merchant account and Kenyan M-Pesa/card channels are approved before enabling its credentials.
- [ ] Configure public HTTPS webhook endpoints and verify signatures against provider sandbox events.
- [ ] Confirm provider transaction verification, amount/currency/order matching, replay idempotency and delayed webhook reconciliation.
- [ ] Confirm no payment redirect or unverified webhook can issue a certificate.
- [ ] Confirm free course learning/enrolment and optional certificate purchase behavior in production-like tests.
- [ ] Obtain business approval for displayed certificate pricing, refunds, support and learner-facing terms.

## End-to-end launch acceptance

- [ ] Register, verify email, login, refresh session, logout and reset password.
- [ ] Discover a published course and enrol without payment.
- [ ] Open lessons, track progress, complete assessment and verify course completion.
- [ ] Issue an eligible free certificate and optionally purchase a paid certificate.
- [ ] Verify certificate public lookup and PDF rendering, including Unicode and print layout.
- [ ] Create/edit/submit course as staff; review, request changes, approve and publish with correct permissions.
- [ ] Verify private resource upload, malware scan, entitlement-gated download and failure handling.
- [ ] Verify admin user management, audit history, payment ledger, certificates and reporting.
- [ ] Review Playwright desktop/mobile reports, then test responsive layouts, keyboard accessibility, screen-reader labels and critical browser console/network errors against staging.
- [ ] Complete a controlled production smoke test and confirm rollback owner and communications plan.

## Launch decision

- [ ] All blocking checks above have evidence attached to the release record.
- [ ] Product owner, technical owner and operations owner approve launch.
- [ ] Record launch date/time, deployed commit, image digests, migration version, operator contacts and rollback decision.

**Do not describe Courverse as production-approved or launch-ready until the external checks have been executed and approved.** The repository includes deployment templates and procedures; it cannot provision real cloud resources, obtain merchant approval, create credentials, or substitute for a restore/security drill.

# Stage 7 — Production hardening implementation

This document records source changes delivered for Stage 7. It does not claim that CI, production deployment, or external provider acceptance has passed.

## Implemented in this increment

### API response security

- Added a shared security-header middleware to every API and health response.
- Emits `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, restrictive `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Resource-Policy`, and an API-appropriate restrictive Content Security Policy.
- Emits HSTS only when `APP_ENV=production` and `COOKIE_SECURE=true`; TLS termination must still be confirmed by the operator before production rollout; `includeSubDomains` is deliberately omitted because the API cannot assume control of every sibling subdomain.
- Reduced the API HTTP header budget to 32 KiB while retaining explicit read-header, read, write, and idle timeouts.

### Webhook request handling

- Stripe and Paystack webhook bodies are now read through a shared 1 MiB bounded reader.
- Oversized payloads are rejected with HTTP 413 instead of silently truncating the body before signature verification.
- Provider signature verification and server-side payment verification remain required; browser redirects are not payment proof.

### Operational logging

- Access logs use Gin's registered route pattern rather than the raw URL path, reducing accidental exposure of path identifiers.
- Query strings and request bodies are not logged.

### Continuous integration

- Added a dedicated frontend CI workflow: Node 22, lockfile-based `npm ci`, TypeScript, ESLint, Vitest, and production Next.js build.
- Added `govulncheck` to backend CI after dependency verification.
- Backend CI continues to run Go tests, race tests, vet, builds, SQLC source validation, and PostgreSQL migration smoke checks.

### Container and local deployment hardening

- The API and worker containers run read-only with a bounded `/tmp` tmpfs, all Linux capabilities dropped, and `no-new-privileges` enabled.
- Compose resource limits are defined for API and worker processes.
- Local Postgres, API, MinIO console/API, and ClamAV published ports bind to loopback rather than every host interface.
- The API image verifies downloaded Go modules during the build and includes a distroless-compatible health-check command; Docker health checks call `/health/live` without requiring a shell or `curl` in the runtime image.
- The health-check command has tests for healthy, unhealthy, and unreachable endpoints.
- The Compose file is a local development stack, not a production deployment recipe. Production must expose the API only through a TLS-terminating ingress, use managed/secret-mounted credentials, managed database/storage, and explicit network policy.

### Database recovery tooling

- Added `ops/backup-postgres.sh` for PostgreSQL custom-format dumps, archive validation, checksums and non-secret manifests.
- Production backups require an `age` encryption recipient; the script refuses unencrypted production backups.
- Added `ops/restore-postgres.sh` with checksum verification, optional age decryption, archive validation, source-database guard and explicit destructive target confirmation.
- Added `ops/prune-backups.sh` with a configurable retention period and a strict Courverse filename allowlist.
- Added Makefile targets, `STAGE-7-DISASTER-RECOVERY.md`, and an incident response/alert guide in `STAGE-7-INCIDENT-RESPONSE.md`.
- Container health status now uses database readiness rather than liveness.

## Local verification performed for this increment

- `gofmt` on changed Go files.
- Shell/YAML syntax validation where local parsers are available.
- Static source review of middleware registration and webhook call sites.
- `gofmt` on the API health-check command and tests.
- Compose YAML parsing and review of loopback-only published ports, read-only filesystems, capability drops, and resource limits.

Full Go 1.24.13 CI, PostgreSQL integration/race tests, frontend dependency-backed checks, and live Stripe/Paystack sandbox verification have not been run in this workspace.

## Production acceptance still required

1. Execute both GitHub Actions workflows and resolve every failure.
2. Verify HSTS at the public edge and confirm all subdomains support HTTPS before enabling `includeSubDomains`.
3. Verify exact CORS origins, trusted proxy CIDRs, TLS, secure cookies, database TLS, storage TLS, private bucket policy, and ClamAV fail-closed behavior.
4. Run Stripe and Paystack sandbox tests for signature rejection, amount/currency/reference mismatch, replay, duplicate events, delayed delivery, and reconciliation.
5. Run browser acceptance for registration, email verification, refresh rotation, logout, learning, uploads, course review, certificate issuance, and admin RBAC.
6. Configure distributed edge rate limits, alerting, backup retention, restore drills, and incident response contacts.
7. Complete an independent security review before production launch.
8. Build and run the hardened container image with Docker, verify its runtime health status, and confirm the deployment platform honors the configured resource limits and read-only filesystem.

## Important boundaries

- Stripe remains the primary international provider, enabled only for configured country/currency combinations.
- Paystack remains the Kenya-specific option for KES and billing country KE.
- Learning and enrolment remain free by default; certificate purchase is optional.
- Admin payment reporting is read-only. Payment fulfillment remains provider-confirmed and idempotent.
- Courverse remains a Go modular monolith with separately runnable API and worker processes, not a microservices deployment.


## Final deployment preparation

A separate production Compose topology now deploys the existing Go API and worker from the same modular-monolith image, a Next.js standalone web runtime, and a one-shot migration job. It expects externally managed TLS PostgreSQL, private S3-compatible storage and ClamAV, SMTP, and a TLS ingress. It does not include local development credentials or publicly expose database/storage/scanner ports. See repository `deploy/README.md` and `RELEASE-READINESS.md`.

These deployment templates do not constitute a live deployment or acceptance evidence. Cloud resources, DNS, certificates, secrets, payment-provider approval, database restore drills, and end-to-end launch acceptance remain operator-controlled.

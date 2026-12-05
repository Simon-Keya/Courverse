# Courverse Security Review — Final Internal Source Pass

**Date:** 2026-12-05  
**Status:** Preliminary source-level review; not a penetration test or security certification.

## Architecture and trust boundaries

The active application remains a Go modular monolith: one Go module with separate API and worker processes, PostgreSQL persistence, Next.js frontend, private S3-compatible asset storage, ClamAV scanning and transactional outbox processing. No microservice split was introduced. Backend authentication and permission middleware remain the security boundary; frontend route guards are user-experience controls only.

## Controls observed in source

- Password hashing uses Argon2id with bounded parameters and a legacy bcrypt verification/upgrade path.
- Access tokens are signed and expiry-checked; refresh tokens are opaque, stored hashed and rotated with token-family replay revocation.
- Cookie-authenticated unsafe requests require a trusted origin; CORS uses exact configured origins.
- Sensitive API routes use server-side `RequirePermission` checks; the UI does not replace API authorization.
- Request body limits, security headers, production HSTS, rate limits and bounded webhook body reads are present.
- Stripe and Paystack webhook signatures are checked; Paystack additionally verifies the transaction with the provider before fulfilment. Amount, currency and order references are matched before certificate issuance.
- Payment fulfilment uses a shared fail-closed state invariant to reject late success on failed, expired, cancelled, unknown or inconsistent order/payment states.
- Uploads use MIME allowlists and content sniffing, bounded size reservations, ClamAV scanning and ETag-guarded promotion from staging to final storage keys.
- Admin operations use permission middleware and audit-related repository flows; Super Admin protections have repository tests.
- Production templates bind application ports to loopback, separate API/worker processes, use read-only/non-root container posture and rely on externally managed database/storage/secrets.
- Backup/restore scripts and incident/recovery runbooks exist; actual restore and incident exercises remain outstanding.

## Findings fixed in source

| Finding | Evidence | Change |
|---|---|---|
| Authentication restoration race and missing state contract | `StaffLayout` selected `isRestoring`, but the Zustand auth store did not define it; `AuthProvider` verified `/auth/me` asynchronously while route layouts could redirect before the request completed. | Added `isRestoring`, deferred persisted-state hydration, server-session verification before ending restoration, learner route guard and restoration-aware admin guard. |
| Learner workspace lacked a common route guard | Learner route-group layout rendered its children without shared authentication/role validation. | Added authentication restoration and route-map enforcement. Backend API auth remains authoritative. |
| Unsupported public platform scale/history claims | About page showed unsupported learner/course/certificate counts and a founder-history narrative. | Replaced unverified claims with implemented platform capability descriptions. |
| Duplicate frontend source and invalid duplicate CI workflow | `frontend/src/src/` duplicated active sources (one stale roles map); nested CI workflow used a non-existent `courverse` working directory. | Removed duplicate tree and stale workflow; root workflow is authoritative. |
| Late payment success could revive a terminal/inconsistent certificate order | Prior Stripe fulfilment path lacked a shared state precondition before payment/order update and certificate issuance. | Shared `canFulfillPaidOrder` guard applied to Stripe and Paystack; regression cases added. |

## Remaining security coverage gaps

| Priority | Gap | Required evidence |
|---|---|---|
| High | Payment replay/reconciliation and concurrency | PostgreSQL-backed Stripe mismatch, duplicate, late-event and concurrent issuance tests plus Paystack mismatch/duplicate tests are now present; execute them on PostgreSQL 17 and add Paystack concurrency/reconciliation if needed, then attach provider sandbox evidence |
| High | Full role/object authorization matrix | Integration tests for every staff/admin endpoint and resource ownership boundary |
| High | Deployed upload boundary | Isolated S3/ClamAV tests for malicious content, MIME spoofing, object replacement races and private downloads |
| Medium | Authenticated browser and accessibility acceptance | Playwright against staging with real test identities, responsive layouts, keyboard/focus/screen-reader review |
| Medium | Dependency and container supply-chain evidence | `govulncheck`, frontend dependency scan, SBOM/license review, container scan on exact release digests |
| Medium | Backup/restore and incident response | Encrypted off-host backup, verified isolated restore, documented RPO/RTO and incident exercise |

## Verification limitations

The six Python production-environment validator tests passed. Static checks passed for YAML, shell syntax, Python compilation, Go formatting and TypeScript syntax transpilation. Go 1.24.13 was unavailable (only Go 1.23.2 installed and toolchain download blocked); npm dependencies were unavailable; PostgreSQL, Docker and provider credentials were unavailable. Therefore Go tests, typecheck, lint, Vitest, Playwright, migrations, race detector, dependency scan, container runtime, real provider transactions, restore drill and DAST were not executed here.

No confirmed Critical or High exploitable vulnerability was established in this bounded review. That is not proof that no vulnerabilities exist. The source review is not a full independent line-by-line audit, penetration test or certification. Production launch remains blocked until the external evidence listed above is recorded.

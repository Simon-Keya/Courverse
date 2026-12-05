# Stage 6 — External validation checklist

The Stage 6 source implementation is included in this bundle. The checks below require a real PostgreSQL 17 database, the pinned Go toolchain, installed frontend dependencies and staging credentials.

## 1. Automated CI

Run the root `.github/workflows/backend-ci.yml` workflow. It provisions PostgreSQL 17 and Go 1.24.13, runs SQLC generation/vet, applies the full migration chain, runs unit and integration tests (including the new `internal/admin` tests), race tests, vet and builds all backend executables.

Required results: every step green; no skipped admin integration tests due to missing `TEST_DATABASE_URL`; migration `000007_stage6_admin_operations` present.

## 2. Staging role and account checks

Use separate test accounts:

- `SUPER_ADMIN`: may list roles and replace roles on another account; may grant `SUPER_ADMIN`.
- `ADMIN`: may search users and change non-Super-Admin account status; must receive 403 for role management and for changing a Super Administrator.
- Learner/support: must not reach admin-only UI and must receive 403 for admin mutations.

Verify:

- An administrator cannot suspend/deactivate themselves.
- Suspending or deactivating another account revokes its active refresh sessions.
- Reactivating an account does not restore old sessions; the user must authenticate again.
- Every status/role change requires a reason and produces one corresponding audit event.
- Role replacement revokes the target’s existing sessions; the target must sign in again and receives the updated role context.
- A non-Super-Admin cannot grant `SUPER_ADMIN` or change a Super Administrator account.
- A Super Administrator cannot modify their own role assignment through the UI/API.

## 3. Payment ledger checks

Use Stripe and Paystack sandbox transactions already supported by the learner certificate checkout flow. Compare the `/admin/payments` rows against provider dashboards and database records for provider, order reference, amount, currency, status and transaction ID.

Confirm the admin console is read-only: no manual paid-state override is exposed. Payment fulfilment remains dependent on verified provider callbacks/server-side verification. Do not treat payment record counts as revenue or settlement totals.

## 4. Frontend checks

From `frontend/` run:

```bash
npm ci
npm run typecheck
npm run lint
npm test
npm run build
```

Then browser-test at desktop and mobile widths:

- user search, status filter and pagination;
- suspend, deactivate and reactivate flows, including error and success states;
- Super Administrator role editor and permission-denied behavior for ADMIN;
- course list and review queue;
- payment search/provider/status filters and pagination;
- contributor and XP leaderboard empty/loading/error states;
- audit filters and pagination;
- keyboard navigation, visible focus, modal labeling, table overflow and screen-reader announcements.

## 5. Production operations

Configure deployment-managed TLS/HSTS, exact CORS origins, trusted proxy CIDRs, distributed edge rate limiting, database backups/restore, SMTP, object storage and malware scanning. Do not put secrets in the admin UI or source archive. Confirm monitoring and incident escalation before production enablement.

## Sign-off

Record CI run URL, migration version, tested account roles, provider sandbox references, browser/device matrix and reviewer/date. Stage 6 should be marked externally accepted only after the above checks pass.

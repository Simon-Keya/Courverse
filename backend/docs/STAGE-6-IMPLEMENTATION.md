# Stage 6 — Administration and platform operations

## Implemented in this increment

- Live administration overview backed by PostgreSQL counts for users, courses, enrolments, certificates and payment records.
- Paginated/searchable user directory with account status filtering.
- Account status changes (`ACTIVE`, `SUSPENDED`, `DEACTIVATED`) implemented in the identity domain with actor/reason audit records. Suspending or deactivating a user revokes all active refresh sessions. Self-lockout is blocked; super-administrator targets require a super-administrator actor.
- Super-administrator-only role directory and role replacement implemented in the identity domain. Self-role changes are blocked, granting `SUPER_ADMIN` requires an existing `SUPER_ADMIN`, unknown roles are rejected, and changes are transactionally audited.
- Read-only payment ledger with provider, status and text filters. It does not permit staff to mark a payment paid or bypass provider verification.
- Paginated and filterable audit history. Before/after state and provider payloads remain private to the database.
- Staff contributor directory based on `course_staff`. The old external-publisher concept is not represented in the current Go modular monolith; internal staff assignments are the supported model.
- Rewards leaderboard based on immutable XP transactions. The admin screen does not permit manual point alteration.
- Operations page accurately documents deployment-managed settings rather than calling a nonexistent legacy `/admin/settings` endpoint or exposing secrets.
- Legacy publisher workspace URLs redirect to the staff Course Studio; public publisher discovery and unsupported commission/pricing claims have been removed from navigation. Pricing copy now reflects free course learning/enrolment and optional course certificates only.
- Stage 6 query indexes in migration `000007_stage6_admin_operations`.

## API surface

All endpoints are under the configured API prefix and authenticated `/staff` group:

| Method | Path | Permission |
|---|---|---|
| GET | `/staff/users` | `users.read` |
| PATCH | `/staff/users/:userID/status` | `users.manage` |
| PUT | `/staff/users/:userID/roles` | `roles.manage` (Super Admin baseline) |
| GET | `/staff/roles` | `roles.manage` |
| GET | `/staff/reports/overview` | `reports.read` |
| GET | `/staff/audit-logs` | `audit.read` |
| GET | `/staff/payments` | `payments.read` |
| GET | `/staff/contributors` | `reports.read` |
| GET | `/staff/rewards` | `reports.read` |

## Safety and architecture decisions

- Server-side RBAC is mandatory. Hiding UI controls is not treated as authorization.
- User status/role changes and audit entries commit in the same database transaction.
- Status changes and role replacement revoke active refresh sessions; affected users must authenticate again. Reactivation does not restore old sessions.
- Payment state remains controlled by verified Stripe/Paystack webhook and server-side provider confirmation. Admin UI is intentionally read-only.
- Stripe remains the primary international provider; Paystack remains the Kenya-specific provider. No direct Daraja integration is introduced.
- Course authors/reviewers/managers are internal users assigned through `course_staff`; no separate publisher microservice or publisher account model is added.
- Rewards reporting reads `xp_transactions`; there is no fabricated reward configuration table.
- Environment secrets and deployment settings are not editable or readable through the web admin console.

## Automated tests added

- Pagination bound normalization unit test.
- PostgreSQL integration test that verifies a user status change revokes sessions and writes an audit event.
- PostgreSQL integration test that verifies a normal administrator cannot grant `SUPER_ADMIN`.
- PostgreSQL integration test that verifies role replacement revokes the target user’s active sessions and records the new role/audit event.

These database tests require `TEST_DATABASE_URL` and the full migration set. The root CI workflow runs the full suite against PostgreSQL 17 with the pinned Go toolchain.

## Remaining validation

- Run root GitHub Actions CI and resolve any compiler, SQLC, migration or test failures.
- Exercise account status and role workflows using separate ADMIN and SUPER_ADMIN accounts in staging.
- Verify payment ledger contents against Stripe/Paystack sandbox records.
- Perform browser accessibility/responsive checks and review production permissions with the actual bootstrap Super Admin.
- Stage 2 external validation remains separately tracked in `EXTERNAL-VERIFICATION-STAGE2.md`.

## Follow-up administration UX hardening

- Replaced browser-native `window.prompt()` account status changes with an accessible in-page confirmation dialog.
- The dialog identifies the affected account and explains the session/access consequences of suspension, deactivation and reactivation.
- A non-empty audit reason (up to 500 characters) is required before submission; pending and failed mutation states are shown in the dialog.
- Successful changes close the dialog and invalidate the user-directory query so the displayed status refreshes from the server.
- This is a frontend workflow improvement only; the API's existing RBAC, transactional audit and session-revocation safeguards remain authoritative.

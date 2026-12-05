# Courverse R3 cumulative release manifest

Release: Final Internal Engineering Completion — R3
Date: 2026-12-05

Includes the cumulative Next.js frontend and Go modular-monolith backend, all prior stage implementations, migrations, operational assets, QA/security/payment regressions, Playwright journeys, strengthened CI workflows, and reconciled handover documentation.

Key documentation:
- `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md`
- `docs/quality/RELEASE-STATUS-R3.md`
- `docs/quality/REPOSITORY-PUBLICATION-AND-RECONCILIATION.md`
- `docs/quality/BRANCH-PROTECTION.md`

Important limitations:
- `@playwright/test@1.51.1` is pinned in CI bootstrap but not yet in `package.json` / lockfile; npm registry access prevented safe lockfile regeneration.
- GitHub publication and branch protection are blocked by read-only repository permissions and a remote repository-layout mismatch. See reconciliation guide.
- Full Go/npm/Playwright/PostgreSQL/Docker/provider execution remains pending; see engineering report.

This archive is a release candidate for authorized repository migration and connected CI validation. It is not a production certification.

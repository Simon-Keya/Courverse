# Courverse Quality Assurance Report

The current authoritative report is [`FINAL-INTERNAL-ENGINEERING-REPORT.md`](./FINAL-INTERNAL-ENGINEERING-REPORT.md). It records the 2026-12-05 internal engineering completion pass, source changes, seven-stage review, CI enforcement, test inventory, actual verification evidence and outstanding external validation gates.

The earlier 2026-12-04 QA findings are retained in the repository history and supporting test matrix/security review. Do not treat the presence of a test as evidence it passed; use the execution table in the final internal engineering report.


## 2026-12-05 continuation addendum

The cumulative release now includes 12 Playwright journeys, including a free-enrolment-to-first-lesson path that asserts no payment request is initiated. The frontend workflow installs the Playwright runner at an exact CI version (`1.51.1`) and has an explicit job timeout and concurrency cancellation. The runner is not yet represented in `package.json`/`package-lock.json`: registry access timed out and no cached package metadata was available, so the lockfile was deliberately not hand-edited. A connected environment must add the exact devDependency and regenerate the lockfile before removing the CI bootstrap install.

A deeper remote reconciliation found two existing repositories rather than one matching the release archive: `Simon-Keya/Courverse` contains a frontend nested at `courverse/` with its workflow incorrectly nested at `courverse/.github/workflows/ci.yml`; `Simon-Keya/Courverse-backend` contains a legacy NestJS backend nested at `courverse-backend/`. The release archive is a combined Next.js + Go modular-monolith project. Neither remote repository can safely be overwritten without an explicit consolidation/replacement decision. The connected GitHub identity has read-only permission, so no push, workflow publication or branch protection change was possible. See `REPOSITORY-PUBLICATION-AND-RECONCILIATION.md`.

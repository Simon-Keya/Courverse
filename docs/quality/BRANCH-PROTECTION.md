# GitHub branch protection — required release settings

Repository branch protection is an administrator-side setting. The source archive contains CI workflows but cannot activate repository rules by itself. The connected GitHub account can read the Courverse repositories but has no push or administrator permission. These settings have **not** been applied.

## Configure on `main` (and `develop` if it is a protected integration branch)

1. Open **Settings → Rules → Rulesets** (or **Settings → Branches → Branch protection rules**, depending on the repository UI).
2. Create a ruleset targeting `main`.
3. Require a pull request before merging; require at least one approval if the team has another reviewer.
4. Require status checks to pass before merging. Select the exact check names emitted by the two workflows: the frontend `validate` job and backend `test` job. GitHub may display these as `Frontend CI / validate` and `Go API CI / test`; select the exact names shown after the first successful run.
5. Require branches to be up to date before merging.
6. Require conversation resolution.
7. Block force pushes and branch deletion.
8. Do not allow administrators to bypass the rules for routine merges; retain emergency bypass only if organizational policy requires it and audit it.
9. Save the ruleset and verify a test pull request is blocked when either required check is failing or missing.

## Workflow prerequisites

- `.github/workflows/frontend-ci.yml` must complete `npm ci`, typecheck, lint, Vitest, production build, Chromium installation and Playwright journeys.
- `.github/workflows/backend-ci.yml` must complete Go module verification, `govulncheck`, SQLC validation, formatting, unit tests, vet/build, PostgreSQL migrations and race-enabled integration tests.
- Do not mark a check as optional or use `continue-on-error` for required quality gates.
- If check names change, update the ruleset to match the actual check-run names.

## Current status

**Confirmed not configured on the current remote default branch.** A read-only GitHub check of `Simon-Keya/Courverse` reported `main` at `f05f7f89dfa385b7d898afa38d6bb795e70070be` with `protected: false` and required status checks disabled. The Actions API reported zero workflow runs, and the remote `.github/workflows` directory returned 404. The connected GitHub identity has read-only (`pull`) repository permission, with no push or admin permission. The current `Simon-Keya/Courverse` default branch contains the frontend under `courverse/`, with its existing workflow nested at `courverse/.github/workflows/ci.yml`; GitHub does not discover that nested workflow as a repository workflow. The current `Simon-Keya/Courverse-backend` default branch contains a legacy NestJS backend under `courverse-backend/`, not the Go modular monolith in this release. Both repositories report zero Actions runs. The release archive is a combined `frontend/` + Go `backend/` project, so it must not be blindly copied over either existing repository. A repository owner must decide whether to consolidate into a single repository or retain separate repositories with a clearly documented deployment boundary, then publish the corresponding workflow files at each repository root. Branch protection cannot be enabled by the connected read-only identity. This is an explicit handover blocker, not a completed setting. The administrator must publish the release source, verify the workflows appear and run, then enable the ruleset above.

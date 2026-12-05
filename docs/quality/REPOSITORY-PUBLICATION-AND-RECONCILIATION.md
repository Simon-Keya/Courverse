# Courverse repository publication and reconciliation runbook

**Status:** Prepared; publication blocked by repository permissions and a source-layout mismatch.

## Verified remote state (2026-12-05)

### `Simon-Keya/Courverse`
- Default branch: `main`.
- Observed head: `f05f7f89dfa385b7d898afa38d6bb795e70070be`.
- Frontend project is nested under `courverse/`.
- The existing workflow is `courverse/.github/workflows/ci.yml`, not root `.github/workflows/`; GitHub Actions does not discover workflows from nested project directories.
- The repository API reports no root `.github/workflows` directory, zero workflow runs and `main` unprotected.
- Connected GitHub identity has read-only `pull` permission, without `push` or `admin`.

### `Simon-Keya/Courverse-backend`
- Default branch: `main`.
- The backend project is nested under `courverse-backend/` and is a legacy NestJS application.
- It is not the Go modular monolith in this release.
- The repository API reports zero workflow runs.

## Do not blindly overwrite either repository

The release archive is a unified project root containing `frontend/`, `backend/` (Go modular monolith), and root `.github/workflows/`. The currently published repositories use a different split and different backend technology. A direct copy or force push would risk replacing or orphaning existing application code. No such remote mutation was attempted.

## Required owner decision

Choose one of these publication layouts before the first push:

1. **Consolidated repository (recommended if the intention is one release unit):** create/prepare a migration branch in `Simon-Keya/Courverse`, move the active Next.js app into `frontend/`, add the Go modular monolith under `backend/`, place workflows at repository-root `.github/workflows/`, preserve historical source in a migration tag/branch, and validate environment/deployment references before merge.
2. **Separate repositories:** publish `frontend/` to the root of `Simon-Keya/Courverse` with a root `.github/workflows/frontend-ci.yml`; publish `backend/` to the root of `Simon-Keya/Courverse-backend` only after explicitly approving replacement of the legacy NestJS service and planning data/API migration. Put backend workflow at that repository's root. Document API compatibility and release coordination.

Do not split the Go modular monolith into microservices. Separate Git repositories do not require separate runtime services; if separate repositories are selected, deploy the Go API and worker from the same Go module/build context.

## Playwright dependency status

The frontend CI installs exact `@playwright/test@1.51.1` after `npm ci` with `--no-save --package-lock=false`. This pins the CI runner version but does not make it part of the frontend lockfile. The package lock could not be regenerated because npm registry access timed out and the required package metadata/tarballs were not cached. Do not hand-edit lockfile integrity values. In a connected developer environment run:

```bash
cd frontend
npm install --save-dev --save-exact @playwright/test@1.51.1
npm ci
npm run typecheck
npm run lint
npm test
npm run build
npx playwright install --with-deps chromium
npm run e2e
```

Review and update Playwright to a currently supported release before production if `1.51.1` is no longer supported; regenerate `package-lock.json` with the chosen exact version. Once locked, remove the separate CI `npm install --no-save` step.

## Branch protection after first successful workflow run

1. Enable Actions for the repository and verify the root workflow files appear.
2. Open a pull request and wait for frontend and backend checks to finish.
3. In Settings → Rules → Rulesets, target `main`.
4. Require pull requests, require the exact frontend and backend check names, require up-to-date branches, require conversation resolution, block force pushes and branch deletion.
5. Verify a test PR cannot merge when either required check is failing or missing.

Branch protection requires repository administrator permission. It cannot be applied by this read-only integration.

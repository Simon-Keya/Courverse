# Courverse R3 release status

## Completed in this continuation

- Pin Playwright bootstrap install to exact `@playwright/test@1.51.1` in frontend CI.
- Add explicit job timeouts and concurrency cancellation to frontend and backend CI.
- Reconcile the actual remote repository layout and document safe publication paths.
- Clarify that the Playwright package remains outside the lockfile until a connected npm environment can regenerate it safely.
- Preserve the Go modular monolith; no microservice split or blind repository overwrite.

## Verified locally

- Production environment validator: 6/6 passed.
- YAML parsing: 4 files passed.
- `package.json` and `package-lock.json`: valid JSON.
- Shell syntax: 5 scripts passed.
- Go formatting: 58 files clean.
- ZIP integrity: checked during packaging.

## Not completed (blocked)

- `@playwright/test` added to `devDependencies` and lockfile: npm registry unavailable; exact package metadata/tarball integrity not cached.
- Publish to GitHub: connected account has read-only permission.
- Enable branch protection: requires repository administrator permission.
- Repository consolidation: remote frontend and legacy NestJS backend are in separate nested repositories; the Go modular monolith release is a different architecture. Owner decision required before any overwrite/migration.
- Full Go/npm/browser/database/container/provider execution: toolchains/services not available in this environment.

## Required owner action

Use `docs/quality/REPOSITORY-PUBLICATION-AND-RECONCILIATION.md` to choose a safe repository layout, grant write/admin access to the publishing identity, regenerate the npm lockfile in a connected environment, publish root-level workflows, run CI, and then enforce required checks on `main`.

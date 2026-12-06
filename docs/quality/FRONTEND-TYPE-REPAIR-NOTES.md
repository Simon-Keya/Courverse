# Frontend type and quality repair notes

## TypeScript project boundaries

- `tsconfig.app.json` checks application source and Next.js generated types.
- `tsconfig.e2e.json` checks Playwright configuration and browser journey tests.
- `npm run typecheck` checks the application.
- `npm run typecheck:e2e` checks E2E sources and requires `@playwright/test` to be installed.
- Frontend CI installs the Playwright runner without mutating the committed dependency lockfile, then runs both checks before lint, unit tests, production build and browser tests.

This separation is intentional: the browser-test runner is provisioned in CI, while the production application dependency graph remains unchanged.

## Dependency security

The committed lockfile resolves Vitest and all `@vitest/*` packages to 4.1.12. The reviewed Vitest advisories identify 4.1.12 as the fixed release for the 4.x line. Do not downgrade to 3.x or use `npm audit fix --force` as a generic remediation.

## Functional corrections

- Replaced unsupported `Button asChild` usage with ordinary Next.js links styled as buttons.
- Learner navigation now reads the authenticated user and live notification API instead of importing nonexistent demo exports; logout calls the API and clears the local session.
- Added the missing learner certificates API compatibility method while retaining the existing `/certificates/mine` endpoint.
- Normalized optional category slugs and nullable difficulty values at the API-to-UI course boundary.
- Reconciled curriculum lesson typing with the existing Zod schema.
- Kept absent payment amounts visibly unavailable rather than silently treating them as zero.
- Tightened publisher mapper input typing and mapped unknown enum values to the existing supported defaults.
- Removed lint warnings and corrected JSX text escaping without disabling lint rules.

## Validation status for this repair archive

The uploaded archive did not contain `node_modules`. A clean install was attempted in the repair environment, but the npm registry could not be resolved (`EAI_AGAIN`) and npm exited with `Exit handler never called`. Therefore the complete TypeScript, ESLint, Vitest, Next.js production build and Playwright suites could not be executed here. A global TypeScript executable was available, but without project dependencies it emitted missing-module/JSX cascades and is not a valid project typecheck. The independently identifiable additional issues from that attempt were also corrected (publisher mapper ID/nullability and upload form field conversion).

The CI workflow retains clean-install validation and explicitly installs Playwright 1.65.2 before both E2E typechecking and browser tests. The Node engine floor is aligned to `>=22.22.1`; CI uses Node 22. The frontend package lock resolves Vitest and `@vitest/*` at 4.1.12. The 4.1.12 release is the fixed 4.x line for the October 2026 `@vitest/mocker` advisories; see the [Vitest security advisories](https://github.com/vitest-dev/vitest/security/advisories) and [Playwright npm package](https://www.npmjs.com/package/%40playwright/test).

Do not interpret the source edits as a claim that local build/test validation passed. Run the handover commands in a network-enabled environment after extracting this archive.

## Dependency audit snapshot reconciliation

The two `npm-audit-*.json` files in the uploaded frontend are historical snapshots and were not regenerated because registry access failed. The current committed lockfile has these materially relevant versions:

- Next.js `15.5.29` (the patched 15.5 maintenance release for the November 2026 Next.js security update).
- PostCSS `8.5.34` (above the affected `<=8.5.22` range in the uploaded report).
- `brace-expansion` `1.1.22` (above the vulnerable `<1.1.21` ranges in the uploaded report).
- Vitest and all seven `@vitest/*` packages at `4.1.12`.
- No `tinypool` package entry in the lockfile, so the two historical tinypool advisories from the older Vitest 3 dependency tree do not apply to this lockfile.

These are lockfile-level observations, not a substitute for a fresh `npm audit` against the live registry. The latest audit must be rerun after restoring network access.

## Repair-session verification performed

- Parsed `package.json`, `package-lock.json`, and both TypeScript project configurations successfully.
- Parsed `.github/workflows/frontend-ci.yml` successfully.
- Compared manifest dependency/devDependency maps with the lockfile root package metadata: exact match.
- Confirmed all locked Vitest packages and `@vitest/mocker` are `4.1.12`; confirmed the lockfile contains no `tinypool`.
- Confirmed locked Next.js `15.5.29`, PostCSS `8.5.34` and brace-expansion `1.1.22`.
- Confirmed no remaining `Button asChild` call sites.
- TypeScript parser pass over changed TypeScript/TSX sources found zero syntax diagnostics.
- Isolated strict TypeScript check of the publisher mapper and its domain types passed.
- `npm ci --dry-run --offline --no-audit` exited successfully, confirming npm can resolve the manifest/lockfile relationship, but it emitted an engine warning because the repair container has Node `22.16.0`, below the declared minimum `22.22.1`.
- A full `npm ci` could not complete because registry requests failed with DNS `EAI_AGAIN`; no project test or production build is claimed as passing in this environment.

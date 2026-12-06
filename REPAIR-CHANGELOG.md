# Courverse repair changelog

This repair is based on the uploaded `Courverse-main (2).zip` and preserves the existing repository layout and Next.js 15 / Go modular-monolith architecture.

## Repairs

- Removed unsupported `Button asChild` props and replaced them with styled Next.js links.
- Split application and Playwright TypeScript checks into explicit configurations; CI now installs Playwright 1.65.2 before E2E typechecking and browser tests.
- Added a repeatable `npm run e2e:setup` workflow for local browser-test setup.
- Replaced the learner topbar's nonexistent demo imports with the real authenticated user store; added real API logout behavior and removed invented streak/avatar/notification data.
- Checked the backend router: it has no notification routes. The learner notifications UI now clearly reports that the feature is not yet implemented rather than calling an unsupported endpoint.
- Added `certificatesApi.myCertificates()` as a compatibility alias to the existing `/certificates/mine` endpoint.
- Corrected nullable payment amount formatting, curriculum lesson typing, upload callback return typing and multipart form field conversion.
- Normalized API category slugs and nullable difficulty values.
- Added a `Testimonial` domain type and corrected shared type exports.
- Replaced explicit `any` in the publisher mapper with a typed API boundary, conservative enum mapping and partial-statistics normalization.
- Replaced empty DTO interfaces with type aliases.
- Fixed JSX apostrophe escaping, unused imports/variables and unstable assessment hook dependencies.
- Renamed the Vitest config to `.mts` and changed its path resolution to ESM-safe `import.meta.url`.
- Added regression tests for publisher mapping and course normalization.
- Added a reusable high-assurance repair/regression prompt and E2E setup guide.
- Aligned Node engine metadata with the existing lint-staged runtime requirement.

## Validation limitation

The repair container could not reach `registry.npmjs.org` (`EAI_AGAIN`), so a clean install, full project typecheck, ESLint, Vitest, Next.js production build and Playwright execution were not possible. Static structure/configuration checks and the isolated publisher mapper typecheck are recorded in `docs/quality/FRONTEND-TYPE-REPAIR-NOTES.md`. Do not interpret the archive as having passed the full release gate.

# Courverse Stage 3 — Catalogue and Course Studio

## Scope delivered in this implementation slice

Stage 3 follows the approved Stage 1 roadmap: categories, public course discovery, internal course authoring assignments, course lifecycle, versioned curriculum, review workflow and immutable published snapshots.

### Backend

- Public `GET /categories`, `GET /courses`, `GET /courses/{id-or-slug}` and `GET /courses/slug/{slug}` endpoints.
- Paginated public course search with difficulty and category filters. Only courses with a published snapshot are returned; archived courses are excluded.
- Category administration with slug/name validation, deactivation and hierarchical-cycle protection.
- Internal staff-only course creation and assignment. Public registration remains learner-only; no publisher self-service is added.
- Course metadata, category membership, modules, reading-first lessons and external lesson-resource links.
- Course author, reviewer, administrator and super-administrator workflows, enforced by server-side permission checks and course assignments.
- Submission, reviewer change requests, approval, administrator publication and archive transitions, with review history and audit records.
- New draft version creation clones the latest published metadata, category membership, modules, lesson versions and resources. The existing published snapshot remains visible until the new version is published.
- PostgreSQL triggers reject insert/update/delete operations against published course versions and their curriculum descendants. Version-scoped category membership is also immutable.
- Course content uses the Stage 1 `schemaVersion: 1` JSON envelope and a server-side allowlist of block types.

### Frontend

- Added a staff Course Studio workspace at `/staff` with assigned-course listing, draft creation, course overview editing, module creation, reading-lesson creation/editing, submit-for-review and version creation.
- Added a reviewer queue with approve and request-changes actions.
- Added an admin category-management screen.
- Public course browsing now sends the selected category ID to the catalogue API.
- Author/reviewer login landing route now points to `/staff/courses`.

## API permissions

- `courses.create`: create course drafts.
- `courses.edit_assigned`: author editing permission, combined with an explicit course staff assignment.
- `courses.review`: reviewer permission, combined with a reviewer/manager assignment unless the actor is an administrator.
- `courses.publish`: administrator publication permission.
- `courses.manage_all`: archive permission.
- `courses.assign_staff`: assign internal authors/reviewers/managers.
- `categories.manage`: create/update/deactivate catalogue categories.

The UI is not an authorization boundary. Every write operation is authenticated and permission/assignment checked by the Go API.

## Important invariants

1. `courses.access_mode` remains `FREE`; the initial schema's database check is not relaxed.
2. Certificate settings are separate from course access. They may be disabled, free or paid, but no course checkout is introduced.
3. A published version is immutable. Authors must create a new draft version to change published content.
4. Category membership belongs to a course version. Editing a draft cannot silently change the categories of the live published version.
5. A course with a previous published version remains discoverable while a replacement draft is being authored or reviewed. The old version is replaced only by the publication transaction.
6. Public course detail returns curriculum outline, not answer keys or learner assessment payloads. Assessments and learner delivery are Stage 4.

## Stage 3 implementation completion notes

- Staff assignment management is available in the administrator Course Studio: search eligible internal accounts, list course assignments, assign and remove authors/reviewers/managers. The API enforces `courses.assign_staff` and validates that the target account has an eligible internal role.
- Binary lesson resources use S3-compatible private object storage (MinIO locally; compatible managed storage in staging/production). The browser receives short-lived presigned POST policies. The API verifies ownership, exact size, file signature and MIME allowlist, scans through ClamAV, computes SHA-256 and only then marks the asset available. Download URLs are short-lived and require course-team access.
- Supported files are PDF, JPEG, PNG and WebP up to 50 MiB. The bucket must remain private. Browser CORS must include the exact frontend origin. Production storage requires TLS. ClamAV is mandatory when storage is enabled and failures are fail-closed.
- Migration `000003_course_asset_storage` adds upload lifecycle and scan metadata plus the asset-to-lesson reference. A database trigger prevents new lesson resources from referencing assets that have not passed the verification/scanning pipeline.
- Course thumbnail selection is not a separate Stage 3 acceptance item in the approved roadmap; the implemented storage workflow covers lesson resources. Learner-facing resource authorization/download is added with Stage 4 enrolment and entitlement checks.
- SQLC query sources and generation configuration are in place, and the root CI workflow runs SQLC generation and vet. Stage 2 identity/outbox SQL is isolated behind the typed handwritten `dbq` query layer; catalogue, asset, learning and certificate handlers still contain parameterized SQL owned by their respective feature-stage repository work.
- Other Stage 1 product decisions (certificate issuer branding, exact completion policy, supported languages, privacy/retention and age policy) remain product-owner decisions and are not silently inferred here.

## Verification status

Source formatting and frontend TypeScript syntax transpilation were checked in the editing environment. Full Go compilation/tests, SQL migration execution, PostgreSQL integration tests and Next.js typecheck/lint/build require the project's Go 1.24.13 toolchain, PostgreSQL 17, sqlc and the frontend npm dependencies. The editing environment only has Go 1.23.2 and does not have PostgreSQL/Docker/sqlc or cached frontend dependencies; therefore no full-build or database-success claim is made.

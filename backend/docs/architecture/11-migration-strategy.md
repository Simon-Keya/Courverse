# 11 — Existing-system migration strategy

## Source inventory

### Frontend
- Next.js 15.5.3, React 19, TypeScript, Tailwind CSS 4, TanStack Query, Zustand and Axios.
- Public routes include courses/categories/search/about/contact and publisher directory pages.
- Auth routes include register/login/verify-email/forgot/reset/callback.
- Learner routes include dashboard, my learning, course reader, certificates, notifications, profile, rewards and wishlist.
- Admin routes include dashboard, users, courses, categories, publishers, reports, logs, rewards and settings.
- Publisher routes include dashboard, course authoring, quizzes, earnings, certificates, students and analytics.
- API modules include auth, courses, categories, enrollments, progress, certificates, notifications, publishers, publisher, admin and wishlist.

### Backend
- NestJS 10 + TypeORM + PostgreSQL; global prefix `/api/v1`; Swagger; JWT/Passport; Socket.IO.
- Modules include auth/users, courses/publishers, categories, sections, lessons, quizzes/attempts, enrollments, progress, certificates, rewards, notifications, wishlist, challenges, admin and monitoring.
- Existing course status lifecycle: draft/submitted/approved/rejected/published/archived.
- Existing course requires `publisherId`; this conflicts with the internal Courverse authoring model and must be redesigned.
- Existing lesson enum defaults to VIDEO and supports READING; new default is reading-first structured content.
- Existing quiz entity stores `correctIndex` inside learner-readable `questions` JSONB; new design separates answer keys.
- Existing enrollment stores progress counters/percentage; new design treats progress facts as source and percentages as derived summaries.
- Existing certificate is unique per `(userId, courseId)` but has no order/payment/completion linkage or lifecycle/revocation fields.
- Existing user role enum is learner/publisher/admin/super_admin; new design uses internal staff roles + permissions and course-scoped assignments.

## Retain, redesign, retire

| Existing capability | Decision |
|---|---|
| Public catalogue/course detail | Retain and align DTOs to new course model |
| Learner dashboard/reader/progress | Retain UI; redesign data contracts and completion states |
| Course authoring | Retain reusable editor pieces; convert publisher portal to staff Course Studio |
| External publisher profiles/directory/earnings | Retire from launch unless a separately approved requirement exists |
| Quiz UI | Retain where suitable; redesign API/data to protect answer keys and preserve versions |
| Certificates | Retain display/download concepts; redesign eligibility, paid/free collection and verification |
| Wishlist, rewards, notifications | Optional retention after product priority review; do not let them delay learning/completion/certificates |
| Challenges | Defer unless explicitly confirmed as a launch learning requirement |
| Socket.IO | Do not carry forward by default; use HTTP/polling for launch notifications unless real-time requirement is proven |
| NestJS/TypeORM | Replace with Go/Gin + pgx/sqlc |

## Data migration mapping

- `users`: migrate UUID, email, username, names, active/verified flags; rehash passwords only if compatible or force secure reset. Do not migrate plaintext credentials.
- `publishers`: do not migrate as platform users. Preserve course attribution as legacy metadata only if needed; map course ownership to internal staff or platform-owned records after manual review.
- `courses`: map core metadata/status/category/tags/outcomes; convert `price/isFree/isPremium` to `access_mode=FREE` and per-course certificate policy only when reliable source data exists. Do not infer certificate price from course price.
- `sections`: map to `course_modules` preserving order.
- `lessons`: map to lesson versions; transform legacy HTML/text to validated blocks; flag unsupported video/challenge/assignment types for manual review.
- `quizzes`: migrate prompts/options; move `correctIndex` into protected answer-key table; version each assessment and preserve existing attempts.
- `enrollments`: migrate unique learner/course links; retain status and dates; recalculate progress from lesson progress where available.
- `lesson_progress`: migrate facts and completion timestamps; validate lesson/course/user consistency.
- `certificates`: preserve credential IDs and issue dates as legacy credentials; attach completion records only where verifiable; mark legacy origin and avoid pretending historical payment status is known.
- `notifications`, rewards, wishlist: migrate only if retained and data quality is acceptable.

## Cutover approach

1. Snapshot/backup old DB and object assets.
2. Build repeatable export/transform/import scripts with dry-run and reconciliation reports.
3. Import users/courses/curriculum first; verify counts and referential integrity.
4. Import enrolments/progress/attempts/completions; reconcile progress and completion rules.
5. Import certificates as legacy credentials with verification semantics explicitly marked.
6. Run parallel read-only comparisons and authenticated acceptance tests.
7. Freeze old writes, perform final delta import, switch frontend API base URL, monitor.
8. Keep rollback path and old database read-only until sign-off.

No production migration should occur until mapping exceptions, privacy/retention and password strategy are approved.

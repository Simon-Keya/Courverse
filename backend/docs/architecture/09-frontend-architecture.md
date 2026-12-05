# 09 — Frontend architecture

## Existing frontend findings

The supplied frontend is Next.js 15.5.3 / React 19 / TypeScript, Tailwind CSS 4 and shadcn/ui. It already has public, auth, learner, admin and publisher route groups; Axios API client/modules; TanStack Query; Zustand auth store; feature-oriented modules; course, lesson, quiz, payment, certificate, progress, analytics, user and notification UI. This is a useful base and should not be replaced wholesale.

The current publisher experience is the largest product-model mismatch. Convert it into internal staff/course-author/reviewer workspaces. Retain reusable course editor, quiz, analytics and table components where they fit. Public publisher discovery pages should be reconsidered; they should not imply an external publisher marketplace unless that product decision is made.

## Recommended route groups

- `(public)`: homepage, catalogue, category, course detail, about/contact, certificate verification.
- `(auth)`: register, login, verify email, forgot/reset password, optional MFA.
- `(learner)`: dashboard, my learning, reader, assessments, completions, certificates, profile, notifications, rewards.
- `(staff)`: assigned courses, Course Studio, curriculum editor, assessment builder, review queue.
- `(admin)`: users, staff/permissions, courses, payments/orders, certificates, reports, audit logs, settings.

Use one Next.js application and shared design system. Route groups do not imply separate deployables.

## State ownership

- TanStack Query: server state, caching, invalidation and mutation lifecycle.
- Zustand: small client-only UI state (e.g. transient navigation/editor state), not a second copy of server entities.
- React Hook Form + Zod: form state and client validation; server remains authoritative.
- Generated OpenAPI client/types: API contract; remove hand-maintained DTO duplication as migration proceeds.

## Authentication migration

The current `src/api/client.ts` reads access and refresh tokens from browser storage and writes a JS-readable `accessToken` cookie. The migration target is HttpOnly cookies and server-managed sessions. Remove JS token storage and bearer injection when backend cookie contract is live. Add CSRF/origin protection and `withCredentials` only with explicit CORS/cookie configuration. Middleware should use a non-authoritative session hint or server-side session check; it must not treat decoded unsigned JWT claims as proof of authorisation.

## UX requirements

All pages need loading, empty, error, retry and success states. Reader must clearly distinguish required/optional items, completed/pending assessments, and course completion from certificate collection. Certificate purchase must be a separate action from learning. Use accessible forms, keyboard-operable editors and responsive layouts.

# Courverse Frontend Architecture

## Stack
- **Framework:** Next.js 15 App Router, React 19, TypeScript (strict)
- **Styling:** Tailwind CSS v4 with `@theme` tokens in `src/app/globals.css`
- **Server state:** TanStack Query v5 (`QueryProvider` defaults: staleTime 60s)
- **Client state:** Zustand auth store (profile and UI authentication hint only; no tokens)
- **HTTP:** Axios singleton `src/api/client.ts` + modules under `src/api/modules/*`
- **Forms:** react-hook-form + zod
- **Player:** react-player, markdown (react-markdown + remark-gfm), PDF via iframe

## Canonical rules
1. **One API client** — never add parallel axios instances.
2. **One Course UI type** — `@/types/course` + `normalizeCourse()` (Zod at boundary).
3. **No production mocks** — loading / error / empty only.
4. **Security** — middleware is navigation UX only; the Go API is authoritative.
5. **No `export {}` stubs** — delete empty modules.

## Route groups
| Group | Purpose |
|-------|---------|
| `(public)` | Catalog, marketing, SEO |
| `(auth)` | Login / register / callback |
| `(learner)` | Dashboard, learning, player |
| `publisher/` | Instructor console |
| `admin/` | Platform console |

## Auth flow
1. Public registration creates a learner and queues an email verification message; it does not create an authenticated session or assign staff privileges.
2. Login → `authApi` → backend sets `cv_access` and `cv_refresh` HttpOnly cookies.
3. API requests use Axios `withCredentials`; JavaScript never reads or stores authentication tokens.
4. 401 → single-flight cookie-based `POST /auth/refresh` → retry or clear local profile state.
5. Frontend middleware does not gate routes because the API-host HttpOnly cookie may not be visible to a separate frontend host. `AuthProvider` resolves the session through `/auth/me`; the Go API enforces every role and permission.

## Environment
| Variable | Required | Notes |
|----------|----------|-------|
| `NEXT_PUBLIC_API_URL` | Yes (prod) | e.g. `https://api.example.com/api/v1` |
| `NEXT_PUBLIC_SITE_URL` | Recommended | Sitemap + canonical + OG |
| `NEXT_PUBLIC_SENTRY_DSN` | Optional | Enables instrumentation messaging |

## Render
- Root directory: `courverse`
- Build: `npm ci && npm run build`
- Start: `npm run start` (honours `$PORT`)
- Free plan: cold starts 50s+ can hurt conversion pages — consider a paid instance for production.

## Testing
- Unit: `npm test` (Vitest) — RBAC map covered
- E2E: Playwright not wired yet (see MIGRATION-NOTES)

## Related
`MIGRATION-NOTES.md` — backend contracts (refresh, HttpOnly, admin endpoints)

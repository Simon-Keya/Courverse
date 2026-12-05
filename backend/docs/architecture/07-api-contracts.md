# 07 — API contracts

Base path: `/api/v1`. JSON request/response bodies use snake_case consistently. Dates are RFC 3339 UTC. IDs are UUIDs. Pagination uses `page`, `page_size`, and returns `data` plus `meta`.

## Public

- `GET /courses` — published catalogue with search/category/difficulty/sort filters.
- `GET /courses/{slug}` — public course details and published curriculum outline; no protected lesson body.
- `GET /categories`, `GET /categories/{slug}`.
- `GET /certificates/{credential_id}/verify` — public validity and minimal credential details.

## Authentication

- `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/logout-all`.
- `POST /auth/email-verification/request`, `/auth/email-verification/confirm`.
- `POST /auth/password/forgot`, `/auth/password/reset`.
- `GET /auth/me`.

Preferred production cookie contract: backend sets `HttpOnly; Secure; SameSite=Lax` session cookies scoped to the web origin. If web and API are cross-site, explicitly document `SameSite=None; Secure`, CSRF protection and exact CORS origins. Do not expose refresh tokens to browser JavaScript. Frontend middleware must not decode a JS-readable JWT as an authorisation source.

## Learner

- `POST /me/enrollments` `{course_id}`; idempotent free enrolment.
- `GET /me/enrollments`, `GET /me/enrollments/{course_id}`.
- `GET /me/courses/{course_id}/content` — authorised published snapshot.
- `POST /me/lessons/{lesson_id}/complete`.
- `GET /me/courses/{course_id}/progress`.
- `GET /me/assessments/{assessment_id}` — answer-key-free projection.
- `POST /me/assessments/{assessment_id}/attempts`.
- `POST /me/assessment-attempts/{attempt_id}/submit`.
- `GET /me/assessment-attempts/{attempt_id}/result`.
- `GET /me/completions`, `GET /me/certificates`.

## Staff/course studio

- `POST /staff/courses`, `GET /staff/courses`, `GET /staff/courses/{id}`, `PATCH /staff/courses/{id}`.
- `POST /staff/courses/{id}/modules`, `PATCH /staff/modules/{id}`, `POST /staff/modules/{id}/lessons`.
- `PUT /staff/lessons/{id}/draft-content`.
- `POST /staff/courses/{id}/submit-review`, `/approve`, `/request-changes`, `/publish`, `/archive`.
- Assessment authoring routes under `/staff/assessments`.
- All actions require fine-grained permission and course assignment checks.

## Certificate commerce

- `POST /me/completions/{completion_id}/certificate-orders` — create/retrieve pending order; reject if ineligible or certificate free/disabled.
- `GET /me/certificate-orders`.
- `GET /api/v1/payments/methods` and `PATCH /api/v1/auth/payment-country` for country-based eligibility.
- `POST /api/v1/payments/paystack/webhook` — signed webhook, independently verified with Paystack Verify Transaction.
- `POST /api/v1/payments/stripe/webhook` — signed Stripe webhook.
- `GET /me/payments`.

Free certificate issuance is initiated by completion/certificate policy and does not call certificate-order endpoints.

## Administration

- `GET /admin/dashboard`, `/admin/users`, `/admin/courses`, `/admin/payments`, `/admin/certificates`, `/admin/audit-logs`.
- `POST /admin/certificates/{id}/revoke`, `/reissue` with reason and audit record.
- Reporting endpoints for enrolment, learning, certificate and payment summaries.

## Standard errors

Use RFC 9457-style problem details with `type`, `title`, `status`, `detail`, `instance`, and optional stable `code`/`field_errors`. Common statuses: 400 malformed request, 401 unauthenticated, 403 forbidden, 404 missing/hidden resource, 409 state conflict/idempotency conflict, 422 validation/business rule, 429 rate limit, 500 unexpected error.

## Contract rules

OpenAPI is authoritative. Generate TypeScript types/client from it. Do not manually duplicate DTO shapes in frontend. Every mutation documents idempotency where relevant. The `api/openapi.yaml` file in this package is an initial skeleton and must be expanded to full schemas before Stage 2 endpoint implementation.

# 05 — Database design

The accompanying `db/migrations/0001_core_schema.sql` is a proposed PostgreSQL starting schema for the launch-critical model. It is not a migration to run against production without review, backup and data mapping.

## Entity relationship overview

```mermaid
erDiagram
  users ||--o{ sessions : has
  users ||--o{ user_roles : assigned
  roles ||--o{ user_roles : grants
  roles ||--o{ role_permissions : includes
  permissions ||--o{ role_permissions : maps
  courses ||--o{ course_staff : assigned
  users ||--o{ course_staff : authors
  courses ||--o{ course_versions : versions
  course_versions ||--o{ modules : contains
  modules ||--o{ lessons : contains
  lessons ||--o{ lesson_versions : versions
  users ||--o{ enrollments : enrols
  courses ||--o{ enrollments : receives
  enrollments ||--o{ lesson_progress : tracks
  users ||--o{ assessment_attempts : attempts
  assessments ||--o{ assessment_versions : versions
  assessment_versions ||--o{ assessment_questions : contains
  assessment_attempts ||--o{ assessment_responses : answers
  users ||--o{ course_completions : earns
  courses ||--o{ course_completions : completed
  course_completions ||--o| certificates : credentials
  course_completions ||--o{ certificate_orders : purchases
  certificate_orders ||--o{ payments : paid_by
  payments ||--o{ payment_events : receives
  users ||--o{ certificates : receives
```

## Schema conventions

- UUID primary keys (`gen_random_uuid()`).
- `timestamptz` UTC timestamps.
- `numeric` only where decimal accounting is needed; preferred money representation is `bigint` minor units plus ISO currency.
- Explicit `created_at`, `updated_at`; actor columns for administrative transitions.
- Unique constraints enforce idempotency and one-to-one business relationships.
- Avoid cascading deletes for financial, completion, certificate and audit history. Prefer archival/status transitions and restrictive foreign keys.
- JSONB is reserved for validated content payloads, provider payload snapshots and event metadata—not unstructured substitutes for relational state.

## Key tables

Identity/access: `users`, `sessions`, `email_verification_tokens`, `password_reset_tokens`, `roles`, `permissions`, `user_roles`, `role_permissions`, `course_staff`.

Course/content: `categories`, `courses`, `course_versions`, `course_categories`, `course_modules`, `lessons`, `lesson_versions`, `lesson_resources`, `course_publications`.

Assessment: `assessments`, `assessment_versions`, `assessment_questions`, `assessment_options`, `assessment_answer_keys`, `assessment_attempts`, `assessment_responses`.

Learning: `enrollments`, `course_entitlements`, `lesson_progress`, `module_progress`, `course_completions`, `learning_events`.

Commerce/certificates: `certificate_orders`, `payments`, `payment_events`, `refunds`, `certificates`, `certificate_templates`, `outbox_events`.

Platform: `notifications`, `audit_logs`, `xp_transactions`, `badges`, `user_badges`.

## Progress model

Store per-lesson progress and assessment results as the source facts. A percentage is a derived summary. If cached, it must be recomputable. `course_completions` stores the evaluated requirements and version IDs as a JSONB snapshot for auditability.

## Course and certificate pricing

`courses.access_mode` reserves `FREE` and `PAID`, but launch validation only permits `FREE`. Certificate pricing is independent: `certificate_mode` is `DISABLED`, `FREE` or `PAID`. A paid price must be positive; a free certificate has price zero and no order requirement.

## Indexing strategy

- Unique indexes: normalized user email, username, course slug, `(user_id, course_id)` enrolment, `(enrollment_id, lesson_id)` progress, `(user_id, course_id, policy_version)` completion, credential ID, provider event ID, order reference, idempotency keys.
- Catalogue: published status + publication timestamp; category join indexes; trigram/full-text indexes for title/description after query patterns are measured.
- Learner dashboard: `(user_id, enrolled_at DESC)`, `(user_id, status)`.
- Worker: partial index on pending outbox events by `available_at`.
- Admin payments: status + created timestamp; provider reference unique where present.

## Retention and deletion

Do not hard-delete users with financial, assessment, completion, certificate or audit history. Use account deactivation/anonymisation workflows with legal review. Delete temporary tokens after expiry/use. Preserve provider events and payment audit history according to finance/legal retention requirements.

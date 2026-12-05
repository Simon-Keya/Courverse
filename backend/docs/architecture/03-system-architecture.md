# 03 — System architecture

## Context

```mermaid
flowchart LR
  Visitor[Visitor / Learner / Staff] --> Web[Next.js Web Application]
  Web -->|HTTPS /api/v1| API[Go + Gin API]
  API --> DB[(PostgreSQL)]
  API --> Obj[(S3-compatible Object Storage)]
  API --> Mail[Email Provider]
  API --> Stripe[Stripe: enabled international markets]
  API --> Paystack[Paystack: Kenya M-Pesa + card]
  Paystack -->|Signed webhook| API
  Worker[Go Worker] --> DB
  Worker --> Obj
  Worker --> Mail
```

## Deployment shape

- One Next.js web service.
- One Go API service.
- One PostgreSQL database.
- One Go worker process using the same codebase and shared domain/application packages.
- S3-compatible object storage for course assets and certificate PDFs.
- External email provider, Stripe (enabled international markets), and Paystack (Kenya M-Pesa/card).

The API and worker are separate processes for operational isolation, not separate microservices. A single repository and release version are preferred initially.

## Backend request path

HTTP router → middleware (request ID, logging, recovery, CORS, rate limit, authentication) → transport handler → application service → domain policy → sqlc query/repository → PostgreSQL.

Handlers parse/validate transport data and map errors. They must not contain business workflows. Domain services own invariants. Cross-domain calls use explicit application interfaces, not direct access to another module's SQL queries.

## Module boundaries

- Identity: registration, login, sessions, verification, reset, MFA.
- Access: roles, permissions, staff assignments, authorisation policy.
- Catalogue: public course/category/search read models.
- Course Studio: course metadata, workflow, staff assignment, publication.
- Curriculum & Content: modules, lessons, content blocks, resources, versions.
- Assessments: question bank, protected answer keys, attempts, grading.
- Enrolment: free enrolment and access entitlements.
- Learning: lesson progress, learning events and completion evaluation.
- Commerce: certificate orders, payments, provider adapters, refunds/reconciliation.
- Certificates: eligibility, issuance, PDF, verification, revocation/reissue.
- Notifications: in-app/email delivery.
- Gamification: XP ledger, badges, streaks; derived from verified learning events.
- Administration & Audit: support actions, system settings and audit trail.
- Analytics: read-only reporting projections/queries.

## Dependency rules

- Catalogue reads published Course Studio/Curriculum projections; it does not own authoring writes.
- Learning depends on published content/assessment interfaces and enrolment access checks.
- Completion evaluator does not depend on certificate payment.
- Certificates depend on completion and, only for paid certificates, verified order/payment state.
- Commerce does not write arbitrary learning tables; successful payment emits an internal event/outbox message.
- Gamification consumes validated learning events and uses idempotent awards.
- Analytics reads domain-owned tables or projections and cannot mutate operational state.

## Background work

Use `outbox_events` written in the same transaction as the business state change. Worker claims rows using `FOR UPDATE SKIP LOCKED`, applies bounded retries with backoff, and records attempts/errors. Initial jobs: certificate PDF generation, email delivery, payment reconciliation, notification delivery and analytics projection updates.

## Scaling path

Scale API/worker replicas horizontally when measured load requires it. Add Redis only for a demonstrated cache/coordination need; add a broker or split services only when independent scaling/reliability boundaries justify the operational cost.

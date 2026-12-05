# Courverse backend package map and modular-monolith rules

## Deployment shape

Courverse is a **modular monolith**. The API (`cmd/api`) and background worker (`cmd/worker`) are separate executable processes built from the same Go module and deployed from the same backend codebase. They are not independently versioned microservices. PostgreSQL is the shared transactional datastore; S3-compatible storage and external payment/email providers are infrastructure integrations.

## Current domain packages

| Package | Responsibility | Boundary guidance |
|---|---|---|
| `internal/identity` | Accounts, sessions, identity, RBAC and guarded user/role administration | Own identity persistence, account lifecycle and authorization policy |
| `internal/catalog` | Course catalogue and course authoring domain | Own course lifecycle and catalogue invariants |
| `internal/learning` | Enrolment, entitlements, lesson progress and assessments | Own learner progression rules |
| `internal/certificates` | Completion credentials, optional certificate orders and payment-provider adapters | Own certificate/payment lifecycle; provider SDK/API details stay behind adapters |
| `internal/admin` | Administrative read models and cross-domain reporting queries | Read-oriented aggregation only; delegate identity mutations to `identity` and course/payment mutations to their owning domains |
| `internal/storage` | S3-compatible object storage and malware scanning integrations | Infrastructure adapter; never owns course/lesson authorization |
| `internal/outbox` | Durable event dispatch and worker processing | Own delivery/retry mechanics, not business decisions |
| `internal/mailer` | SMTP delivery adapter | Infrastructure adapter |
| `internal/security` | Password/token primitives | Stateless security primitives |
| `internal/database` | PostgreSQL pool and query plumbing | Shared infrastructure only |
| `internal/httpapi` | HTTP transport, middleware and handler adapters | Translate HTTP to domain operations; do not become a second domain layer |
| `internal/config` | Environment configuration | Configuration only |

## Dependency rules

1. `cmd/*` composes modules; domain packages must not import `cmd/*` or HTTP handlers.
2. HTTP handlers validate/translate transport input and call domain/repository operations. They must not become the owner of business invariants.
3. Domain packages may depend on shared infrastructure interfaces/types, but avoid importing other domains' private implementation details. Cross-domain orchestration should use narrow exported interfaces or application services.
4. External provider calls remain behind provider interfaces. Webhooks verify provider authenticity and independently verify payment state before domain fulfillment.
5. Shared PostgreSQL does not mean shared table ownership: each domain owns its invariants and migration/query review. Cross-domain read models belong in explicit query modules such as `internal/admin`.
6. Keep one repository and coordinated release/deployment. Extract a microservice only after independent scaling, team ownership, availability or data-isolation needs are demonstrated.

## Current-state qualification

The directory structure and executable composition follow the modular-monolith baseline in ADR-001. The implementation is not yet perfectly isolated: some HTTP handlers still issue SQL directly and several packages share the same `pgxpool`. Treat the package map as the target boundary contract; subsequent refactoring should move domain SQL and invariants out of handlers incrementally without changing external API contracts.

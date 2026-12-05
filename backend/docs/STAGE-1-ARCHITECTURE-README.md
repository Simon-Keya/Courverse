# Courverse Stage 1 — Architecture & Requirements

This package is the applied Stage 1 architecture baseline, derived from inspection of the supplied frontend and NestJS backend ZIPs and the product decisions established in the conversation.

## Scope

Architecture and requirements only. It does not claim to implement the Go API, execute database migrations, migrate production data, or complete the frontend integration.

## Repository evidence inspected

- Frontend: Next.js 15.5.3, React 19, TypeScript, Tailwind CSS 4, TanStack Query, Zustand, Axios API client; public, auth, learner, admin and publisher route groups; feature modules for courses, lessons, quizzes, payments, certificates, progress, users, analytics, etc.
- Frontend documentation: `README.md`, `CLAUDE.md`, `AGENTS.md`, `MIGRATION-NOTES.md`.
- Backend: NestJS 10, TypeORM, PostgreSQL, JWT/Passport, Swagger, Socket.IO; modules include users/auth, courses, publishers, categories, sections, lessons, quizzes, enrollments, progress, certificates, rewards, notifications, wishlist, challenges, admin and monitoring.
- Backend entities and controllers inspected for users, courses, publishers, sections, lessons, quizzes/attempts, enrollments, lesson progress, certificates and notifications.

## Key architecture decisions

1. Keep Next.js as the single web application; separate public, learner, staff and admin experiences by route group/layout.
2. Replace NestJS with a Go + Gin modular monolith. NestJS is a behaviour/data reference, not a target architecture.
3. Make courses free to enrol in and learn at launch. Monetise optional certificate collection per course; some certificates are free.
4. Persist course completion independently of certificate orders/payments.
5. Replace external publisher accounts with internal staff author/reviewer/admin permissions.
6. Use PostgreSQL as the system of record, pgx/v5 + sqlc, versioned migrations and a PostgreSQL-backed outbox/worker.
7. Use integer minor units for money, never float types.
8. Keep answer keys separate from learner-readable assessment content.
9. Published lesson/assessment versions are immutable snapshots; edits create new versions.
10. Defer paid course enrolment, microservices, Kubernetes, Redis and broker infrastructure.

## Documents

See `docs/architecture/` for the complete Stage 1 specification, `db/migrations/0001_core_schema.sql` for a proposed initial schema baseline, and `api/openapi.yaml` for the initial API contract skeleton.

## Status

Stage 1 architecture package prepared. Before Stage 2 implementation, confirm the explicit open decisions listed in `12-implementation-roadmap.md`, then review the schema and API contract as a single versioned baseline.

# 10 — Infrastructure and operations

## Initial topology

Deploy Next.js, Go API and Go worker as separate processes/services. Use managed PostgreSQL with automated backups and point-in-time recovery if available. Store assets/PDFs in S3-compatible object storage. Use a transactional email provider, Stripe for explicitly enabled markets, and Paystack for Kenya-specific M-Pesa/card checkout.

## Environments

- Local: Docker Compose for PostgreSQL and optional MinIO/mail catcher; API/web run locally.
- Staging: production-like isolated database, Paystack test mode, test email domain and non-production storage bucket.
- Production: restricted secrets, TLS, exact CORS origins, backups, monitoring and tested restore.

## Configuration

Backend env examples: `APP_ENV`, `HTTP_ADDR`, `DATABASE_URL`, `DATABASE_MAX_CONNS`, `JWT_ACCESS_TTL`, `SESSION_COOKIE_NAME`, `SESSION_COOKIE_DOMAIN`, `SESSION_COOKIE_SECURE`, `CORS_ALLOWED_ORIGINS`, `CSRF_TRUSTED_ORIGINS`, `STORAGE_ENDPOINT`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `EMAIL_PROVIDER_KEY`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_ENABLED_COUNTRIES`, `PAYSTACK_SECRET_KEY`, `PAYSTACK_WEBHOOK_SECRET`, `PAYSTACK_REDIRECT_URL`, `LOG_LEVEL`.

Never commit real values. Validate required config at startup and fail fast.

## Delivery pipeline

CI: formatting, static analysis, unit tests, sqlc generation check, migration lint, integration tests with PostgreSQL container, OpenAPI validation, frontend lint/typecheck/test/build. CD: build immutable images, deploy staging, run backward-compatible migrations, smoke tests, promote to production. Use expand/migrate/contract database changes to support rolling deploys.

## Observability

Structured `slog` logs with request ID, actor ID where safe, route, status, latency and error code. Do not log passwords, tokens, full payment credentials or sensitive learner content. Add metrics for request latency/errors, DB pool, worker backlog/retries, payment outcomes, certificate issuance and email delivery. OpenTelemetry tracing can be introduced without blocking MVP.

## Backup/recovery

Define RPO/RTO with the business. Back up PostgreSQL and object storage, test restores at least before launch and periodically thereafter. Document incident response for payment callback outages, credential leakage, data corruption and certificate-generation failures.

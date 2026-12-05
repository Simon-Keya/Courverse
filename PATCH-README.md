# Courverse cumulative source — Stages 1–6 with Stage 2 hardening continuation

This is the complete cumulative Courverse source bundle through the current Stage 1–6 implementation. It includes the previous Go backend, Next.js frontend, architecture/product documentation, migrations, certificate issuance/admin work, and this payment architecture revision. It is not a patch-only archive. The legacy NestJS backend is intentionally excluded.

## Payment model

- Stripe is the primary international card provider for countries explicitly allowlisted in `STRIPE_ENABLED_COUNTRIES`. Do not add Kenya (`KE`) until the configured Stripe merchant account is confirmed to support Kenyan onboarding, the required products and settlement.
- Paystack is the Kenya-specific alternative for M-Pesa and card checkout. It is offered only when the learner's saved billing country is `KE`, the certificate currency is KES, and Paystack is configured. Kenyan Paystack services require an eligible Kenyan business/account.
- Both adapters implement the shared Go `PaymentProvider` interface. Certificate orders, payments and events remain provider-neutral.
- Paystack checkout is hosted by Paystack and offers `card` and `mobile_money` channels. M-Pesa is not integrated directly with Daraja in this revision.
- Paystack webhooks are signature-verified on the raw body, then successful transactions are independently checked with Paystack Verify Transaction before a certificate is issued. A browser redirect is never payment proof.
- Free enrolment, course access and learning remain independent of payments. A certificate purchase is optional.

## What changed

- Added `PaymentProvider`, `CheckoutRequest` and `CheckoutSession`, implemented by Stripe and Paystack clients.
- Added Paystack transaction initialization, verification, timestamped and legacy webhook signature validation.
- Added authenticated country-based payment method discovery and billing-country persistence.
- Added migrations `000005_payment_country` and `000006_payment_checkout_url` (persisting billing country and reusable hosted checkout URL).
- Added Paystack webhook and owner-scoped payment status endpoints; status polling independently verifies pending transactions.
- Replaced the learner M-Pesa phone/STK Push form with country-aware eligible provider selection and hosted checkout.
- Removed the direct Daraja client, callback and environment configuration.
- Preserved certificate issuance, verification, PDF, revocation and reissue functionality from the prior cumulative archive.

## Environment configuration

Stripe:

- `STRIPE_SECRET_KEY`
- `STRIPE_WEBHOOK_SECRET`
- `STRIPE_SUCCESS_URL`
- `STRIPE_CANCEL_URL`
- `STRIPE_ENABLED_COUNTRIES` — explicit comma-separated ISO alpha-2 codes for markets where the actual Stripe account has been approved.
- `STRIPE_ENABLED_CURRENCIES` — explicit ISO-4217 currency allowlist for currencies the account can accept and settle.

Paystack:

- `PAYSTACK_SECRET_KEY`
- `PAYSTACK_WEBHOOK_SECRET` — signing secret from the Paystack dashboard (`whsec_...`).
- `PAYSTACK_REDIRECT_URL` — learner-facing URL such as `https://app.example.com/certificates`.
- Configure the separate Paystack dashboard webhook URL as `https://api.example.com/api/v1/payments/paystack/webhook`.

Keep test/live keys separate. Never commit secrets. Use HTTPS in production.

## Database

Apply migrations in order through `000006_payment_checkout_url.up.sql` on PostgreSQL 17. The new migration adds an optional two-letter billing country to `users`; it does not modify course access or enrollment rules.

## Verification performed

- `gofmt` was run on changed Go files.
- Paystack initialization, transaction verification, timestamped webhook signature and legacy webhook signature tests passed in an isolated standard-library-only Go 1.23 module.
- TypeScript syntax transpilation should be run with the frontend dependencies/compiler available; full project typecheck/build was not available in this environment.
- Archive integrity and cumulative source inventory are checked at delivery.

## Verification not performed / blockers

- Full Go suite/build: project requires Go 1.24.13; environment has Go 1.23.2.
- PostgreSQL migration/integration tests: PostgreSQL 17 is unavailable.
- Frontend typecheck, lint, Next.js build and browser acceptance: project dependencies are not installed.
- Paystack/Stripe sandbox transactions: no owner credentials or verified merchant account were supplied.

## Remaining acceptance

- Apply and test migrations and country-based eligibility in PostgreSQL 17.
- Execute Paystack M-Pesa and card sandbox transactions with a verified Kenyan account and public HTTPS webhook.
- Execute Stripe sandbox transactions for every configured country and verify account-specific capabilities/settlement.
- Add scheduled reconciliation for pending provider transactions and test duplicate/retried/delayed webhooks.
- Complete frontend and backend test suites with the pinned toolchains.
- Stage 2 source implementation is complete; its external CI/database execution, SMTP delivery, frontend cookie-auth browser acceptance and production infrastructure/security sign-off remain. Stage 3/4 integration acceptance, Stage 6 admin frontend breadth and Stage 7 hardening are tracked separately.


## Stage 2 continuation — 3 December 2026

- Added concurrent refresh-token replay and registration/verification/password-reset lifecycle PostgreSQL integration tests.
- Removed a concurrent first-use query initialization race and made unique-constraint mapping use PostgreSQL SQLSTATE.
- Logout now surfaces session revocation failures and cookie deletion uses the configured SameSite value.
- Activated backend CI at `.github/workflows/backend-ci.yml`; it provisions PostgreSQL 17, Go 1.24.13, SQLC generation/vet, migrations, race tests and build checks.
- Completed the source implementation with auth rate limits, production cookie/CORS and trusted-proxy validation, SMTP worker configuration validation, outbox concurrency protection and expanded identity/outbox integration tests.
- The workflow has not been executed from this environment. Only external Go/PostgreSQL/SQLC CI, SMTP, frontend browser and production infrastructure/security validation remain.


## Final internal engineering completion pass — 2026-12-05

See `docs/quality/FINAL-INTERNAL-ENGINEERING-REPORT.md` for the current seven-stage source review, applied fixes, Playwright framework, expanded payment/security tests, CI gates and exact verification status. The previous statements in this patch note describing absent browser tests are historical; the current frontend has 12 Playwright cases. Those cases were added but not executed in this offline workspace. Production remains uncleared pending the external validation list in the final report.

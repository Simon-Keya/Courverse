# Stage 5 — Certificates and optional payments

## Product rules

- Learning, enrolment and course completion remain free by default.
- A learner may buy an optional certificate after meeting the course completion requirements. A certificate purchase never unlocks a course or gates learning.
- Certificate modes remain `DISABLED`, `FREE`, and `PAID`.
- Payment providers are adapters behind a shared `PaymentProvider` checkout contract. Provider-specific APIs do not become dependencies of the certificate domain.

## Provider strategy

| Responsibility | Provider | Eligibility |
|---|---|---|
| Primary international card checkout | Stripe | Only countries explicitly configured in `STRIPE_ENABLED_COUNTRIES` and supported by the actual Stripe account |
| Kenyan M-Pesa | Paystack | Kenyan billing country (`KE`), KES-priced certificate, and configured Paystack account |
| Kenyan card fallback | Paystack | Same Kenyan eligibility; hosted checkout exposes card and mobile-money channels |
| Free certificate / free course access | None | No payment provider required |

Stripe remains the primary provider for the international platform. Kenya is deliberately not assumed to be Stripe-enabled: add `KE` to the Stripe country allowlist only after confirming the account's Kenyan onboarding, product and settlement capabilities. Paystack is the Kenya-specific payment integration; its hosted checkout offers M-Pesa and card channels. Paystack's Kenya services require an eligible Kenyan business/account. Do not infer merchant eligibility solely from a currency code.

## Implemented

- Shared Go `PaymentProvider`, `CheckoutRequest`, and `CheckoutSession` contract, implemented by Stripe and Paystack adapters.
- Stripe Checkout remains the international primary route, with signed webhook verification and provider/order/amount/currency/reference matching before transactional certificate fulfillment.
- Paystack server-side transaction initialization and transaction verification, with secret keys kept on the backend.
- Paystack webhook verification supports the timestamped `Paystack-Signature` HMAC-SHA512 format and legacy `X-Paystack-Signature` during migration. Raw request bytes are signed; the timestamped signature has a five-minute tolerance.
- Paystack `charge.success` events are independently verified through Paystack's Verify Transaction API before certificate issuance. The authenticated payment-status endpoint also performs server-side verification for a pending reference, so a delayed webhook does not leave the learner without a confirmation path.
- Payment-method eligibility is derived from a saved ISO-3166-1 alpha-2 billing country, the course certificate currency and provider configuration. The country field is used only for payment selection; it does not affect free enrolment or course access.
- Kenya (`KE`) can use Paystack checkout in KES, with card and mobile-money channels. Stripe may additionally be offered in Kenya only if `KE` is explicitly present in the configured Stripe allowlist.
- Provider-neutral payment rows and event records preserve the order, currency, amount, idempotency and fulfillment model.
- Certificate issuance remains transactionally idempotent. Browser redirects are not treated as proof of payment.
- Certificate revocation/reissue APIs and staff UI remain implemented from the prior batch.

## Runtime configuration

Stripe:

- `STRIPE_SECRET_KEY`
- `STRIPE_WEBHOOK_SECRET`
- `STRIPE_SUCCESS_URL`
- `STRIPE_CANCEL_URL`
- `STRIPE_ENABLED_COUNTRIES` — explicit comma-separated ISO country codes approved for the configured Stripe account. The example file uses `US,GB` as placeholders, not a claim about Courverse merchant eligibility. Add `KE` only after verifying the account's Kenyan capabilities.
- `STRIPE_ENABLED_CURRENCIES` — explicit comma-separated ISO-4217 currencies the configured Stripe account can accept and settle. The example file uses placeholders; configure the actual supported settlement currencies.

Paystack:

- `PAYSTACK_SECRET_KEY`
- `PAYSTACK_WEBHOOK_SECRET` — dashboard signing secret (`whsec_...`); legacy secret-key HMAC is supported while migrating.
- `PAYSTACK_REDIRECT_URL` — learner-facing return URL, e.g. `https://app.example.com/certificates`. The webhook destination is configured separately in the Paystack dashboard as `https://api.example.com/api/v1/payments/paystack/webhook`.

Never commit live/test secrets. Keep test and live credentials separate. Configure the webhook signing secret in Paystack before enabling production webhooks. Production redirect and webhook URLs must use HTTPS.

## Payment method API and account country

- `GET /api/v1/payments/methods` returns methods eligible for the authenticated learner's saved billing country and configured providers. Pass `?courseId=...` to additionally resolve that course's certificate mode and currency; the learner UI requests this per course so a method is not shown for an unsupported currency.
- `PATCH /api/v1/auth/payment-country` stores the learner's ISO alpha-2 billing country.
- `POST /api/v1/courses/:courseID/certificate` accepts `provider: "stripe"` or `provider: "paystack"`. The server re-checks country, currency, provider configuration and certificate eligibility; frontend selections are not trusted.
- `POST /api/v1/payments/stripe/webhook` processes signed Stripe events.
- `POST /api/v1/payments/paystack/webhook` verifies Paystack's signature and then calls Verify Transaction before fulfillment.
- `GET /api/v1/payments/paystack/:reference/status` is authenticated and owner-scoped. Pending status checks call Paystack Verify Transaction server-to-server.

## Outstanding acceptance work

1. Apply migrations `000005_payment_country` and `000006_payment_checkout_url` to a disposable PostgreSQL 17 database and test country update, provider eligibility, payment order creation, webhook idempotency, transaction rollback and concurrent fulfillment.
2. Run Paystack test-mode M-Pesa STK Push and card transactions using owner-provided test credentials, a public HTTPS webhook endpoint and a verified Kenyan Paystack business account.
3. Run Stripe test-mode checkout in each explicitly enabled market and confirm that the Stripe account can accept and settle the chosen currency/payment methods. Do not enable a country based on the platform's intended audience alone.
4. Verify webhook retries, duplicate events, delayed webhooks, abandoned checkout and provider API outages. Add a scheduled reconciliation worker for long-lived pending transactions before production rollout.
5. Complete frontend typecheck, lint, production build, responsive/browser tests and end-to-end checkout acceptance.
6. Run the complete backend suite with the pinned Go 1.24.13 toolchain. The available environment has Go 1.23.2, so the full suite cannot currently execute here.
7. Keep Stage 2 SQLC generation and Stage 3/4 integration acceptance tracked separately; this payment batch does not close them.

## Verification in this implementation environment

- `gofmt` was run on changed Go files.
- Paystack client initialization, transaction verification and timestamped/legacy webhook-signature tests passed in an isolated Go 1.23 standard-library harness.
- Full backend tests were blocked before compilation because the project requires Go 1.24.0+ (pinned toolchain 1.24.13) while only Go 1.23.2 is installed.
- PostgreSQL migrations/integration tests were not run because PostgreSQL 17 is unavailable in this environment.
- Frontend syntax transpilation and full Next.js build/typecheck remain to be verified; dependencies are not installed in this environment.
- No payment credentials or merchant onboarding status were supplied, so no live/test provider transaction was performed.

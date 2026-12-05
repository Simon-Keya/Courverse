# 01 — Product requirements

## Product definition

Courverse is a self-paced online learning platform. Learners access courses and assessments free of charge. A learner may purchase a certificate after satisfying a course's completion rules; selected courses may provide certificates free of charge.

## Product principles

- Learning access is not conditional on certificate purchase.
- Course completion is an educational record, not a commerce state.
- Certificate eligibility, payment and issuance are separate states.
- Courverse staff author, review and publish courses; there are no mandatory external publishers.
- Reading-first delivery is the launch default. Video can be an optional future content block, not a foundational dependency.
- Learner records and published content must be durable and auditable.
- The launch architecture must be affordable for a small team.

## Launch personas

| Persona | Purpose | Core capabilities |
|---|---|---|
| Visitor | Discover learning | Browse/search courses, view details, verify certificates |
| Learner | Study and achieve | Enrol free, learn, take assessments, track progress, complete, collect certificates |
| Course author | Create learning content | Create assigned courses, curriculum, lessons and assessments; submit for review |
| Reviewer | Quality assurance | Review submissions, request changes, approve |
| Administrator | Operate platform | Publish, manage users/courses/certificates, view reports and audit history |
| Super administrator | Platform governance | Manage staff, roles, security settings and exceptional overrides |
| Support staff | Resolve learner issues | Read learner/order/certificate context and perform explicitly permissioned support actions |

## Commercial rules

At launch, `course_access_mode` is `FREE` for all published courses. The schema reserves a future `PAID` value but the API/UI must not expose paid-course checkout until a separately approved product decision.

Each course independently configures:
- `certificate_enabled`;
- `certificate_price_minor` (zero for free certificate, positive for paid certificate);
- `certificate_currency` (ISO 4217 code).

A zero-price certificate is issued without a payment order after eligibility. A paid certificate requires a successful, provider-verified payment. Course completion is recorded before certificate collection and remains available indefinitely unless corrected through an audited administrative process.

## Functional scope

### Launch
- Public catalogue, categories, search and course details.
- Account registration, email verification, login, logout, password reset and session rotation.
- Free course enrolment and lifetime access.
- Structured reading lessons and downloadable resources.
- Assessments with server-side grading and attempt history.
- Progress and course completion.
- Free or optional paid certificate collection, provider-independent checkout (Stripe internationally; Paystack for Kenyan M-Pesa/card), PDF and public verification.
- Internal course authoring/review/publishing.
- User/staff administration, notifications, audit logs and essential learning/payment reports.

### Explicitly deferred
- Paid course access and course checkout.
- External publisher self-service and revenue share.
- Subscriptions, corporate learning, live classes, native mobile apps.
- Full video hosting/streaming, proctoring, AI tutoring and complex recommendation systems.
- Microservices, Kubernetes, Redis and a message broker.

## Non-functional requirements

- Secure by default; every private API authorises server-side.
- No monetary floating-point arithmetic.
- Idempotent enrolment, progress completion, payment callbacks and certificate issuance.
- Versioned content and stable learner history.
- Responsive, accessible web UI.
- Observable API and worker with structured logs and trace/correlation IDs.
- Database backups and a tested restore procedure before production launch.
- API compatibility governed by OpenAPI.

## Assumptions requiring confirmation

1. Initial supported learner language(s) and whether course content is multilingual.
2. Initial certificate currency: recommend KES for Kenya launch, while storing ISO currency per certificate price.
3. Whether a course can have more than one required assessment and whether final assessment is mandatory.
4. Minimum age/guardian policy and data-retention policy.
5. Whether certificate PDF requires a signature/seal and which legal entity is named as issuer.

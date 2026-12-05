# 02 — Product workflows

## Enrolment and learning

1. Learner authenticates and requests enrolment for a published course.
2. API checks course publication and eligibility, then inserts one enrolment under a unique `(learner_id, course_id)` constraint.
3. The enrolment grants a free course entitlement. No order or payment is created.
4. Learner opens course content. API checks active enrolment/entitlement and published content version.
5. Lesson completion and assessment attempts are persisted idempotently. Progress is recalculated from the course's required items, not trusted from a client percentage.
6. When all mandatory requirements pass, a durable `course_completion` is created once, with a snapshot of course/content/assessment versions and results.

## Certificate collection

1. Completion evaluator records completion and creates/updates certificate eligibility.
2. If certificates are disabled, no collection action is offered.
3. If certificate price is zero, certificate service issues the credential idempotently without an order.
4. If price is positive, learner creates a certificate order. The order snapshots price, currency, course and completion.
5. Learner selects an eligible payment provider: Stripe for enabled international markets, or Paystack hosted checkout for Kenyan M-Pesa/card. Payment starts as pending and is confirmed server-side before certificate issuance.
6. Callback handler validates provider authenticity/expected identifiers and amount, stores the provider event idempotently, and updates payment/order in a database transaction.
7. A successful payment event triggers certificate issuance through the outbox worker or an idempotent application service.
8. Learner downloads the PDF and shares the public verification URL. A later payment retry never creates a duplicate certificate.

## Course authoring and publication

Draft → In editing → Preview → Submitted → Under review → Approved OR Changes requested → Published → Archived.

- Authors edit only assigned courses and cannot publish by default.
- Reviewers can approve or request changes and must provide a reason for changes requested.
- A publisher/admin with `courses.publish` permission performs publication.
- Publishing creates an immutable published course/content snapshot and updates catalogue visibility.
- Changes to published content create a new draft version; learners' historical attempts retain the version they used.
- Every transition writes an audit event with actor, timestamp, old/new state and reason.

## Assessment

1. Learner API returns question prompt/options but never answer keys or internal grading metadata.
2. Attempt creation captures assessment version and attempt policy.
3. Submission validates ownership, deadline, attempt status and answer shape.
4. Grading executes server-side against protected answer keys.
5. Result and per-question response are persisted atomically; retries with the same idempotency key return the original result.
6. Correct-answer explanations are disclosed according to assessment policy, normally after submission/attempt closure.

## Refund, revocation and reissue

Refunds are explicit financial records linked to payment/order. Certificate revocation is a separate audited action with reason and actor. Reissue creates a replacement relationship and does not silently delete the original credential. Whether refunds automatically revoke credentials is a policy decision; default recommendation: do not automatically revoke after a credential has been issued, require an explicit admin policy/action.

## Failure cases

- Duplicate enrolment: return existing active enrolment.
- Duplicate callback: idempotent no-op after event deduplication.
- Payment callback mismatch: quarantine/reject and alert; never issue certificate.
- Payment succeeds but issuance fails: outbox retries; order remains paid and completion remains intact.
- Course archived after enrolment: existing learners retain access to their enrolled published snapshot unless an explicit sunset policy is applied.
- Content updated mid-course: learner follows the version pinned by enrolment or an explicitly defined migration policy; do not silently rewrite attempt context.

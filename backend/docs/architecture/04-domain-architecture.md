# 04 — Domain architecture

## Domain ownership

| Domain | Owns | Must not own |
|---|---|---|
| Identity | users, credentials, sessions, verification tokens | course or payment rules |
| Access | roles, permissions, staff/course assignments | identity credentials |
| Course Studio | course metadata, lifecycle, publication state | learner progress |
| Curriculum/Content | modules, lessons, content versions/resources | payment status |
| Assessment | assessment versions, questions, answer keys, attempts/results | course completion policy as a whole |
| Enrolment | enrolments and access grants | certificate issuance |
| Learning | lesson progress, module progress, completion records | certificate payment |
| Commerce | orders, payments, callbacks, refunds | direct progress mutation |
| Certificates | eligibility, credentials, PDFs, verification, revocation | course learning progress |
| Notifications | notification delivery and preferences | authoritative business state |
| Gamification | XP ledger, badges, streaks | client-supplied XP totals |
| Audit | immutable administrative/security actions | business workflow ownership |
| Analytics | reports/read models | operational writes |

## Internal staff roles

Use permission-based RBAC rather than treating `publisher` as a learner-facing global role.

Suggested roles:
- `SUPER_ADMIN`: all platform permissions, exceptional controls.
- `ADMIN`: operational administration and publication.
- `COURSE_AUTHOR`: create/edit assigned courses and submit for review.
- `COURSE_REVIEWER`: review assigned submissions, approve/request changes.
- `SUPPORT`: read support context and perform narrowly scoped support actions.
- `LEARNER`: learner operations only.

Roles are bundles of permissions. A user may have more than one staff role. Course assignment scopes author/reviewer actions to specific courses. Enforce permissions in the Go API; frontend route guards are UX only.

## Core invariants

1. One enrolment per learner/course pair.
2. Published course snapshots are immutable.
3. A learner can access course content only through a valid entitlement/enrolment or explicit preview policy.
4. Client-reported progress is never authoritative.
5. An attempt is graded against the exact assessment version it started with.
6. Completion is unique per learner/course/completion policy version unless an audited correction/recompletion policy is defined.
7. A paid certificate is issued only after verified payment for the matching order, learner, course, completion, amount and currency.
8. A free certificate requires eligibility but no payment order.
9. Certificate issuance is idempotent and credential IDs are globally unique.
10. XP is recorded in a ledger and cannot be arbitrarily set by clients.

## Transaction boundaries

- Enrolment: create enrolment + free entitlement + outbox event in one transaction.
- Lesson completion: upsert progress + event + progress summary update in one transaction.
- Assessment submission: lock attempt + grade + persist responses/result + event in one transaction.
- Course completion: evaluate requirements + insert immutable completion + certificate eligibility + outbox event in one transaction.
- Payment callback: persist provider event + update payment/order + outbox event in one transaction.
- Certificate issuance: lock eligibility/order, validate conditions, insert credential + outbox event in one transaction; PDF generation may run asynchronously.

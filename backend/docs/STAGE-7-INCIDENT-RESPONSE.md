# Courverse incident response and operational alert guide

This is a deployment-neutral runbook. It defines response steps and alert conditions; it does not mean a monitoring vendor, pager, or on-call rotation has been configured. The service owner must assign named responders and configure alerts in the selected hosting platform before launch.

## Severity and response ownership

| Severity | Examples | Initial action |
|---|---|---|
| SEV-1 | Confirmed credential compromise, unauthorized payment/certificate fulfillment, data exposure, database corruption | Restrict affected traffic/credentials, preserve evidence, notify the incident lead and follow legal/contractual notification obligations |
| SEV-2 | API or database unavailable, widespread login failure, payment confirmation stalled, storage/virus scanning unavailable | Stabilize service, stop unsafe fulfillment paths, engage backend and infrastructure owners |
| SEV-3 | Elevated error rate, growing outbox backlog, isolated provider failures, degraded admin reporting | Record incident, inspect metrics/logs, remediate before backlog or user impact grows |

The service owner must define a 24/7 contact path and escalation coverage. Do not publish personal contact details in this repository.

## Signals to alert on

Configure these at the ingress, database, worker host and payment-provider integration boundary:

- API readiness fails for more than two consecutive probes; distinguish process liveness from database readiness.
- HTTP 5xx rate, latency percentiles, request saturation, restart loops, CPU/memory pressure and container OOM kills.
- PostgreSQL connection exhaustion, storage growth, replication lag (if replicas exist), failed backups, backup age beyond the approved RPO, and restore-drill failures.
- Outbox oldest-pending-event age, pending/retry/dead-letter counts, repeated SMTP failures and worker restarts. Avoid alerting on email addresses or payload contents.
- S3-compatible storage failures, upload completion failures, ClamAV unavailable/timeout/rejection rates. Asset upload must fail closed when mandatory malware scanning cannot complete.
- Stripe/Paystack webhook signature failures, provider verification mismatch, event processing failures, delayed confirmation and reconciliation differences. Do not alert with full webhook bodies, secrets or payment instrument data.
- Authentication rate-limit spikes, repeated privilege failures, unexpected Super Admin changes, and suspicious session revocation patterns.

Set thresholds against observed baseline and business-approved SLO/RPO/RTO values. Do not invent availability guarantees before those values are approved.

## API or database unavailable

1. Check deployment health, `/health/live`, `/health/ready`, recent release, ingress TLS and database connectivity.
2. If liveness passes but readiness fails, inspect PostgreSQL reachability, connection pool saturation, database CPU/storage and recent migrations.
3. Do not repeatedly restart all services or run down migrations as a first response.
4. If a migration caused the outage, stop further deployments and follow the reviewed migration-specific rollback or forward-fix plan. Preserve logs and database snapshots first.
5. Restore from backup only under the disaster-recovery runbook and only after incident lead approval.

## Outbox and email delivery backlog

1. Confirm the worker is running and can connect to PostgreSQL; check SMTP host, TLS, credentials and provider status.
2. Inspect oldest pending event age and retry/dead-letter counts using approved database observability access. Never print encrypted token payloads.
3. Correct the underlying SMTP or worker issue before retrying events.
4. Do not bulk-reset attempts or delete outbox rows to clear a backlog. Use a reviewed, event-specific recovery procedure that preserves idempotency and audit evidence.
5. Send test verification/reset messages only to controlled test accounts after recovery.

## Storage or malware scanning failure

1. Confirm private bucket access, endpoint TLS, credentials, bucket policy and MinIO/S3 service health.
2. Confirm ClamAV daemon health and signature database freshness.
3. Keep upload completion blocked when malware scanning is unavailable or inconclusive; never bypass scanning to restore throughput.
4. Review failed upload metadata and quarantine state without exposing uploaded file contents to logs.
5. Reprocess only quarantined assets through the normal scan and attachment workflow.

## Stripe or Paystack disruption / reconciliation mismatch

1. Verify provider dashboard status and webhook delivery status using authorized provider accounts.
2. Inspect event identifiers, internal payment/order references, expected amount/currency and server-side provider verification results. Keep secrets and raw payloads out of tickets and logs.
3. Treat browser redirects as informational only. Do not manually mark a payment paid, issue a certificate, or grant an entitlement based on a screenshot, email, or unverified webhook body.
4. Retry only through idempotent provider verification/reconciliation mechanisms. Preserve provider event IDs and internal audit trails.
5. If state cannot be reconciled, pause the affected fulfillment path and escalate to the payment owner.

## Suspected credential compromise

1. Declare SEV-1, preserve relevant audit and ingress logs, and restrict affected accounts/tokens/keys.
2. Rotate compromised credentials at their source: database, object storage, SMTP, JWT signing, Stripe, Paystack, webhook signing, and backup encryption as applicable.
3. Revoke active sessions using the supported account/session controls. Revoke old provider webhook secrets only after the replacement endpoint configuration is ready.
4. Assess whether backup encryption identities or stored backups were exposed; preserve clean backups and verify integrity before use.
5. Review role changes, Super Admin activity, payment fulfillment, certificate issuance, asset access and data exports for the exposure window.
6. Coordinate customer, regulator and partner notifications with the organization’s designated legal/privacy owner. Do not make unsupported claims about scope or impact.

## Recovery and closure

- Record incident start/end, affected services, user impact, detection source, timeline, decisions, data integrity checks, and corrective actions.
- Verify database readiness, API health, worker processing, mail delivery, storage scanning, and payment reconciliation before declaring recovery.
- For payment-related incidents, reconcile with the provider before resuming optional certificate fulfillment.
- Create follow-up work with an owner and due date. Update alert thresholds/runbooks based on findings.

## Launch prerequisites

- Named incident commander, technical responders and escalation contacts.
- Hosting-platform alerts and log retention configured; access restricted and audited.
- Approved SLO, RPO, RTO, backup retention and notification policy.
- A successful restore drill and documented object-storage recovery drill.
- Payment provider escalation access and a documented reconciliation owner.

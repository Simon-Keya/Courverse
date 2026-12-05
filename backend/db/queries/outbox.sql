-- name: ExpireStaleOutboxLeases :exec
UPDATE outbox_events
SET status = 'PENDING',
    locked_at = NULL,
    available_at = now(),
    last_error = 'worker lease expired'
WHERE status = 'PROCESSING'
  AND locked_at < now() - interval '5 minutes';

-- name: ClaimOutboxEvent :one
WITH candidate AS (
  SELECT id
  FROM outbox_events
  WHERE status = 'PENDING'
    AND available_at <= now()
  ORDER BY available_at, created_at
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
UPDATE outbox_events e
SET status = 'PROCESSING',
    locked_at = now(),
    attempts = e.attempts + 1
FROM candidate c
WHERE e.id = c.id
RETURNING e.id, e.event_type, e.payload, e.attempts;

-- name: MarkOutboxDelivered :execrows
UPDATE outbox_events
SET status = 'DELIVERED',
    delivered_at = now(),
    locked_at = NULL,
    last_error = NULL,
    payload = '{}'::jsonb
WHERE id = sqlc.arg(id)
  AND status = 'PROCESSING';

-- name: MarkOutboxFailed :execrows
UPDATE outbox_events
SET status = CASE WHEN sqlc.arg(dead)::boolean THEN 'DEAD'::outbox_status ELSE 'PENDING'::outbox_status END,
    available_at = sqlc.arg(available_at),
    locked_at = NULL,
    last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id)
  AND status = 'PROCESSING';

-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events(event_type, aggregate_type, aggregate_id, payload)
VALUES (sqlc.arg(event_type), sqlc.arg(aggregate_type), sqlc.arg(aggregate_id), sqlc.arg(payload));

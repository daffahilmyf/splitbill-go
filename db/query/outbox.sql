-- name: CreateOutboxEvent :exec
INSERT INTO outbox (id, event_type, payload, status)
VALUES ($1, $2, $3, $4);

-- name: ListPendingOutbox :many
SELECT id, event_type, payload
FROM outbox
WHERE status = 'pending'
ORDER BY created_at ASC
LIMIT $1;

-- name: MarkOutboxSent :exec
UPDATE outbox SET status = 'sent', sent_at = now()
WHERE id = $1;

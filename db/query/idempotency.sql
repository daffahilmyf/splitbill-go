-- name: GetIdempotencyKey :one
SELECT key, user_id, method, path, request_hash, status, response_body, expires_at
FROM idempotency_keys
WHERE key = $1 AND user_id = $2 AND method = $3 AND path = $4 AND expires_at > now();

-- name: InsertIdempotencyKey :exec
INSERT INTO idempotency_keys (id, key, user_id, method, path, request_hash, status, response_body, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (key, user_id, method, path) DO NOTHING;

-- name: UpdateIdempotencyResponse :exec
UPDATE idempotency_keys
SET status = $2, response_body = $3
WHERE key = $1 AND user_id = $4 AND method = $5 AND path = $6;

-- name: DeleteIdempotencyKey :exec
DELETE FROM idempotency_keys
WHERE key = $1 AND user_id = $2 AND method = $3 AND path = $4;

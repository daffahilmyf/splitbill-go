-- name: SaveRefreshToken :exec
INSERT INTO refresh_tokens (token_hash, user_id)
VALUES ($1, $2);

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: GetUserIDByRefreshToken :one
SELECT user_id FROM refresh_tokens
WHERE token_hash = $1 AND revoked_at IS NULL;

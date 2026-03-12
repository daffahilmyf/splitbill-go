-- name: CreateInvite :exec
INSERT INTO invites (id, group_id, email, token_hash, status, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetInviteByID :one
SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at
FROM invites
WHERE id = $1;

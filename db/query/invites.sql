-- name: CreateInvite :exec
INSERT INTO invites (id, group_id, email, token_hash, status, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetInviteByID :one
SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at
FROM invites
WHERE id = $1;
-- name: GetInviteByTokenHash :one
SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at
FROM invites
WHERE token_hash = $1;

-- name: MarkInviteAccepted :one
UPDATE invites
SET status = 'accepted', accepted_at = $2
WHERE id = $1
RETURNING id, group_id, email, token_hash, status, expires_at, created_at, accepted_at;


-- name: UpdateInviteStatus :one
UPDATE invites
SET status = $2,
    expires_at = $3
WHERE id = $1
RETURNING id, group_id, email, token_hash, status, expires_at, created_at, accepted_at;

-- name: ResendInvite :one
UPDATE invites
SET token_hash = $2,
    status = 'pending',
    expires_at = $3,
    accepted_at = NULL
WHERE id = $1
RETURNING id, group_id, email, token_hash, status, expires_at, created_at, accepted_at;-- name: CountInvitesByGroup :one
SELECT COUNT(1)
FROM invites
WHERE group_id = $1;

-- name: ListInvitesByGroupPaginated :many
SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at
FROM invites
WHERE group_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPendingInvitesByEmailPaginated :many
SELECT id, group_id, email, token_hash, status, expires_at, created_at, accepted_at
FROM invites
WHERE lower(email) = lower($1)
  AND status = 'pending'
  AND expires_at > now()
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountPendingInvitesByEmail :one
SELECT COUNT(1)
FROM invites
WHERE lower(email) = lower($1)
  AND status = 'pending'
  AND expires_at > now();


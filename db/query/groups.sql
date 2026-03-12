-- name: CreateGroup :exec
INSERT INTO groups (id, name, owner_id)
VALUES ($1, $2, $3);

-- name: GetGroupByID :one
SELECT id, name, owner_id, created_at
FROM groups
WHERE id = $1;

-- name: CountGroupsByUser :one
SELECT COUNT(*)
FROM groups g
JOIN group_members gm ON gm.group_id = g.id
WHERE gm.user_id = $1;

-- name: ListGroupsByUser :many
SELECT g.id, g.name, g.owner_id, g.created_at
FROM groups g
JOIN group_members gm ON gm.group_id = g.id
WHERE gm.user_id = $1
ORDER BY g.created_at DESC;

-- name: ListGroupsByUserPaginated :many
SELECT g.id, g.name, g.owner_id, g.created_at
FROM groups g
JOIN group_members gm ON gm.group_id = g.id
WHERE gm.user_id = $1
ORDER BY g.created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateGroupName :exec
UPDATE groups
SET name = $2
WHERE id = $1;

-- name: UpdateGroupOwner :exec
UPDATE groups
SET owner_id = $2
WHERE id = $1;

-- name: GetGroupMemberRole :one
SELECT role
FROM group_members
WHERE group_id = $1 AND user_id = $2;

-- name: UpdateGroupMemberRole :exec
UPDATE group_members
SET role = $3
WHERE group_id = $1 AND user_id = $2;

-- name: DeleteGroupMember :exec
DELETE FROM group_members
WHERE group_id = $1 AND user_id = $2;
-- name: AddGroupMember :exec
INSERT INTO group_members (id, group_id, user_id, role)
VALUES ($1, $2, $3, $4)
ON CONFLICT (group_id, user_id) DO NOTHING;

-- name: CountGroupMembers :one
SELECT COUNT(*)
FROM group_members
WHERE group_id = $1;

-- name: ListGroupMembers :many
SELECT id, group_id, user_id, role, created_at
FROM group_members
WHERE group_id = $1
ORDER BY created_at ASC;

-- name: ListGroupMembersPaginated :many
SELECT id, group_id, user_id, role, created_at
FROM group_members
WHERE group_id = $1
ORDER BY created_at ASC
LIMIT $2 OFFSET $3;


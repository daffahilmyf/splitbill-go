-- name: CreateGroup :exec
INSERT INTO groups (id, name, owner_id)
VALUES ($1, $2, $3);

-- name: GetGroupByID :one
SELECT id, name, owner_id, created_at
FROM groups
WHERE id = $1;

-- name: ListGroupsByUser :many
SELECT g.id, g.name, g.owner_id, g.created_at
FROM groups g
JOIN group_members gm ON gm.group_id = g.id
WHERE gm.user_id = $1
ORDER BY g.created_at DESC;

-- name: AddGroupMember :exec
INSERT INTO group_members (id, group_id, user_id, role)
VALUES ($1, $2, $3, $4)
ON CONFLICT (group_id, user_id) DO NOTHING;

-- name: ListGroupMembers :many
SELECT id, group_id, user_id, role, created_at
FROM group_members
WHERE group_id = $1
ORDER BY created_at ASC;

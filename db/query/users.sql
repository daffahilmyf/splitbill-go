-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash, display_name)
VALUES ($1, $2, $3, $4);

-- name: GetUserByID :one
SELECT id, email, password_hash, display_name, created_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, display_name, created_at
FROM users
WHERE email = $1;

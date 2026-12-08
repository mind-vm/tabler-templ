-- name: CreateUser :one
INSERT INTO users (name, email, role, created_at) VALUES (?, ?, ?, ?) RETURNING id;

-- name: GetUserByEmail :one
SELECT id, name, email, role, auth_user_id, created_at FROM users WHERE email = ?;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: GetUserByAuthID :one
SELECT id, name, email, role, auth_user_id, created_at FROM users WHERE auth_user_id = ?;

-- name: ListUnboundUsers :many
SELECT id, name, email, role, auth_user_id, created_at FROM users WHERE auth_user_id IS NULL ORDER BY id;

-- name: BindAuthUser :exec
UPDATE users SET auth_user_id = ? WHERE id = ? AND auth_user_id IS NULL;

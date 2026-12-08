-- name: CreateUser :one
INSERT INTO users (name, email, role, created_at) VALUES (?, ?, ?, ?) RETURNING id;

-- name: GetUserByEmail :one
SELECT id, name, email, role, auth_user_id, created_at FROM users WHERE email = ?;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

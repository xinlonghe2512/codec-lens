
-- name: CreateUser :one
INSERT INTO users (
    id,
    email,
    username,
    password_hash
)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = ?;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = ?;

-- name: ListUsers :many
SELECT *
FROM users
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: UpdateUser :exec
UPDATE users
SET
    first_name = ?,
    last_name = ?,
    display_name = ?,
    avatar_url = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateUserStatus :exec
UPDATE users
SET
    status = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateLastLogin :exec
UPDATE users
SET
    last_login_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = ?;

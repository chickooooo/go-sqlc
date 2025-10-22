-- name: CreateUser :one
INSERT INTO users (username, password)
VALUES ($1, $2)
RETURNING id, username, password, created_at;

-- name: AllUsers :many
SELECT id, username, created_at
FROM users;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: UpdateUserPassword :execrows
UPDATE users
SET password = $2
WHERE id = $1;

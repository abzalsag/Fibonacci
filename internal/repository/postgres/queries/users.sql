-- name: CreateUser :one
INSERT INTO users (
    email,
    password_hash,
    full_name,
    phone
)
VALUES (
    sqlc.arg(email),
    sqlc.arg(password_hash),
    sqlc.arg(full_name),
    sqlc.narg(phone)
)
RETURNING *;

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE LOWER(email) = LOWER(sqlc.arg(email))
LIMIT 1;

-- name: UpdateUserStatus :one
UPDATE users
SET
    status = sqlc.arg(status),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

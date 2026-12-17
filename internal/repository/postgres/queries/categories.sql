-- name: ListCategories :many
SELECT id, parent_id, name, slug, created_at
FROM categories
ORDER BY name;

-- name: CreateCategory :one
INSERT INTO categories (parent_id, name, slug)
VALUES (sqlc.narg(parent_id), sqlc.arg(name), sqlc.arg(slug))
RETURNING *;

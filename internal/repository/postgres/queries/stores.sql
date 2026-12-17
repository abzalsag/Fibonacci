-- name: ListStores :many
SELECT *
FROM stores
WHERE is_active = TRUE
ORDER BY name;

-- name: CreateStore :one
INSERT INTO stores (name, slug, website_url, logo_url)
VALUES (sqlc.arg(name), sqlc.arg(slug), sqlc.narg(website_url), sqlc.narg(logo_url))
RETURNING *;

-- name: ListProducts :many
SELECT *
FROM products
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: SearchProducts :many
SELECT *
FROM products
WHERE to_tsvector('simple', title) @@ plainto_tsquery('simple', sqlc.arg(search_query))
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetProductByID :one
SELECT *
FROM products
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: CreateProduct :one
INSERT INTO products (category_id, title, brand, model, description, image_url, attributes)
VALUES (
    sqlc.narg(category_id),
    sqlc.arg(title),
    sqlc.narg(brand),
    sqlc.narg(model),
    sqlc.narg(description),
    sqlc.narg(image_url),
    sqlc.arg(attributes)
)
RETURNING *;

-- name: CountProducts :one
SELECT COUNT(*) FROM products;

-- name: CountProductsByCategory :one
SELECT COUNT(*) FROM products
WHERE category_id = sqlc.arg(category_id);

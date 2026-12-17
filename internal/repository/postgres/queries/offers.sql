-- name: ListOffersByProduct :many
SELECT
    offers.*,
    stores.name AS store_name,
    stores.website_url AS store_website
FROM offers
JOIN stores ON stores.id = offers.store_id
WHERE offers.product_id = sqlc.arg(product_id)
ORDER BY offers.price ASC;

-- name: UpsertOffer :one
INSERT INTO offers (
    product_id, store_id, price, currency, product_url, availability, last_checked_at
)
VALUES (
    sqlc.arg(product_id),
    sqlc.arg(store_id),
    sqlc.arg(price),
    sqlc.arg(currency),
    sqlc.arg(product_url),
    sqlc.arg(availability),
    NOW()
)
ON CONFLICT (product_id, store_id)
DO UPDATE SET
    price = EXCLUDED.price,
    currency = EXCLUDED.currency,
    product_url = EXCLUDED.product_url,
    availability = EXCLUDED.availability,
    last_checked_at = NOW(),
    updated_at = NOW()
RETURNING *;

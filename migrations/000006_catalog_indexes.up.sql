CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_products_category_id
    ON products(category_id);

CREATE INDEX IF NOT EXISTS idx_products_title_trgm
    ON products USING GIN (title gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_products_brand
    ON products(brand);

CREATE INDEX IF NOT EXISTS idx_offers_product_price
    ON offers(product_id, price ASC);

CREATE INDEX IF NOT EXISTS idx_offers_store_id
    ON offers(store_id);

CREATE INDEX IF NOT EXISTS idx_offers_availability
    ON offers(availability);

CREATE INDEX IF NOT EXISTS idx_price_history_offer_recorded
    ON price_history(offer_id, recorded_at DESC);

CREATE INDEX IF NOT EXISTS idx_favorites_user_id
    ON favorites(user_id);

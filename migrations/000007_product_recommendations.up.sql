CREATE OR REPLACE FUNCTION get_product_recommendations(
    p_user_id UUID,
    p_limit INT DEFAULT 10
)
RETURNS TABLE (
    id UUID,
    category_id UUID,
    title TEXT,
    brand TEXT,
    model TEXT,
    description TEXT,
    image_url TEXT,
    cheapest_price NUMERIC,
    offer_count BIGINT,
    relevance_score BIGINT
)
LANGUAGE SQL
STABLE
AS $$
    WITH preferred_categories AS (
        SELECT
            p.category_id,
            COUNT(*) AS score
        FROM favorites f
        JOIN products p ON p.id = f.product_id
        WHERE f.user_id = p_user_id
        GROUP BY p.category_id
    ),
    candidates AS (
        SELECT
            p.id,
            p.category_id,
            p.title,
            p.brand,
            p.model,
            p.description,
            p.image_url,
            MIN(o.price) AS cheapest_price,
            COUNT(o.id)::BIGINT AS offer_count,
            COALESCE(pc.score, 0)::BIGINT AS relevance_score,
            p.created_at
        FROM products p
        LEFT JOIN offers o ON o.product_id = p.id
        LEFT JOIN preferred_categories pc
            ON pc.category_id = p.category_id
        WHERE NOT EXISTS (
            SELECT 1
            FROM favorites f
            WHERE f.user_id = p_user_id
              AND f.product_id = p.id
        )
        GROUP BY
            p.id,
            p.category_id,
            p.title,
            p.brand,
            p.model,
            p.description,
            p.image_url,
            pc.score,
            p.created_at
    )
    SELECT
        c.id,
        c.category_id,
        c.title,
        c.brand,
        c.model,
        c.description,
        c.image_url,
        c.cheapest_price,
        c.offer_count,
        c.relevance_score
    FROM candidates c
    ORDER BY
        c.relevance_score DESC,
        c.offer_count DESC,
        c.cheapest_price ASC NULLS LAST,
        c.created_at DESC
    LIMIT GREATEST(1, LEAST(p_limit, 50));
$$;

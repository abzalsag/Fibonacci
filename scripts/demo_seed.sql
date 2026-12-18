BEGIN;

CREATE TEMP TABLE demo_products (
    slug TEXT,
    title TEXT,
    brand TEXT,
    model TEXT,
    category_slug TEXT,
    base_price NUMERIC
) ON COMMIT DROP;

INSERT INTO demo_products VALUES
('iphone-15-128','Apple iPhone 15 128GB','Apple','iPhone 15','smartphones',329990),
('iphone-16-128','Apple iPhone 16 128GB','Apple','iPhone 16','smartphones',399990),
('iphone-16-pro','Apple iPhone 16 Pro 256GB','Apple','iPhone 16 Pro','smartphones',599990),
('samsung-s24','Samsung Galaxy S24 256GB','Samsung','Galaxy S24','smartphones',349990),
('samsung-s25','Samsung Galaxy S25 256GB','Samsung','Galaxy S25','smartphones',429990),
('redmi-note-13','Xiaomi Redmi Note 13 256GB','Xiaomi','Redmi Note 13','smartphones',89990),
('macbook-air-m3','Apple MacBook Air M3 13','Apple','MacBook Air M3','computers',549990),
('macbook-pro-m3','Apple MacBook Pro M3 14','Apple','MacBook Pro M3','computers',999990),
('asus-vivobook','ASUS VivoBook 15','ASUS','VivoBook 15','computers',279990),
('lenovo-ideapad','Lenovo IdeaPad Slim 3','Lenovo','IdeaPad Slim 3','computers',239990),
('hp-pavilion','HP Pavilion 15','HP','Pavilion 15','computers',319990),
('lg-tv-55','LG UHD TV 55 inch','LG','55UQ75006','home-appliances',299990),
('samsung-tv-65','Samsung Smart TV 65 inch','Samsung','DU8000','home-appliances',429990),
('dyson-v8','Dyson V8 Vacuum Cleaner','Dyson','V8','home-appliances',249990),
('bosch-washer','Bosch Washing Machine 8kg','Bosch','WAN24200','home-appliances',329990),
('sony-headphones','Sony WH-1000XM5','Sony','WH-1000XM5','electronics',179990),
('airpods-pro-2','Apple AirPods Pro 2','Apple','AirPods Pro 2','electronics',119990),
('jbl-charge-5','JBL Charge 5','JBL','Charge 5','electronics',69990),
('ps5-slim','Sony PlayStation 5 Slim','Sony','PS5 Slim','electronics',269990),
('canon-eos-r50','Canon EOS R50 Camera','Canon','EOS R50','electronics',389990),
('nike-air-max','Nike Air Max 270','Nike','Air Max 270','shoes',69990),
('adidas-ultraboost','Adidas Ultraboost','Adidas','Ultraboost','shoes',89990),
('xiaomi-scooter','Xiaomi Electric Scooter 4','Xiaomi','Scooter 4','sports',199990),
('philips-airfryer','Philips Airfryer XL','Philips','HD9270','home-appliances',89990);

INSERT INTO products (
    category_id, title, brand, model, attributes
)
SELECT
    c.id,
    d.title,
    d.brand,
    d.model,
    jsonb_build_object(
        'data_source', 'demo',
        'is_demo', true,
        'demo_slug', d.slug
    )
FROM demo_products d
JOIN categories c ON c.slug = d.category_slug
WHERE NOT EXISTS (
    SELECT 1
    FROM products p
    WHERE lower(p.title) = lower(d.title)
      AND lower(COALESCE(p.brand, '')) = lower(d.brand)
);

CREATE TEMP TABLE demo_stores (
    slug TEXT,
    multiplier NUMERIC
) ON COMMIT DROP;

INSERT INTO demo_stores VALUES
('kaspi', 1.000),
('technodom', 1.035),
('sulpak', 0.985),
('mechta', 1.020);

INSERT INTO offers (
    product_id, store_id, price, currency,
    product_url, availability, last_checked_at
)
SELECT
    p.id,
    s.id,
    ROUND(d.base_price * ds.multiplier, 2),
    'KZT',
    'https://example.com/fibonacci-demo/' || ds.slug || '/' || d.slug,
    'in_stock',
    NOW()
FROM demo_products d
JOIN products p
    ON lower(p.title) = lower(d.title)
   AND lower(COALESCE(p.brand, '')) = lower(d.brand)
JOIN demo_stores ds ON NOT (d.category_slug IN ('shoes', 'clothing') AND ds.slug IN ('technodom', 'sulpak', 'mechta'))
JOIN stores s ON s.slug = ds.slug
ON CONFLICT (product_id, store_id)
DO UPDATE SET
    price = EXCLUDED.price,
    currency = EXCLUDED.currency,
    product_url = EXCLUDED.product_url,
    availability = EXCLUDED.availability,
    last_checked_at = NOW(),
    updated_at = NOW();

INSERT INTO price_history (offer_id, price)
SELECT o.id, o.price
FROM offers o
JOIN products p ON p.id = o.product_id
JOIN demo_products d
    ON lower(p.title) = lower(d.title)
   AND lower(COALESCE(p.brand, '')) = lower(d.brand)
JOIN stores s ON s.id = o.store_id
JOIN demo_stores ds ON ds.slug = s.slug AND NOT (d.category_slug IN ('shoes', 'clothing') AND ds.slug IN ('technodom', 'sulpak', 'mechta'))
WHERE NOT EXISTS (
    SELECT 1
    FROM price_history h
    WHERE h.offer_id = o.id
      AND h.price = o.price
);

COMMIT;

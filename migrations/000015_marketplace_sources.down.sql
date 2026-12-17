DELETE FROM stores
WHERE slug IN (
    'halyk-market',
    'freedom-market',
    'forte-market',
    'wildberries',
    'ozon',
    'satu',
    'flip',
    'teez',
    'olx'
)
AND NOT EXISTS (
    SELECT 1
    FROM offers
    WHERE offers.store_id = stores.id
);

INSERT INTO stores (name, slug, website_url, is_active)
VALUES
    ('Halyk Market', 'halyk-market', 'https://halykmarket.kz/', TRUE),
    ('Freedom Market', 'freedom-market', NULL, TRUE),
    ('Forte Market', 'forte-market', NULL, TRUE),
    ('Wildberries', 'wildberries', 'https://www.wildberries.kz/', TRUE),
    ('Ozon', 'ozon', 'https://www.ozon.kz/', TRUE),
    ('Satu.kz', 'satu', 'https://satu.kz/', TRUE),
    ('Flip.kz', 'flip', 'https://www.flip.kz/', TRUE),
    ('Teez', 'teez', NULL, TRUE),
    ('OLX Kazakhstan', 'olx', 'https://www.olx.kz/', TRUE)
ON CONFLICT (slug) DO UPDATE
SET
    name = EXCLUDED.name,
    is_active = TRUE,
    updated_at = NOW();

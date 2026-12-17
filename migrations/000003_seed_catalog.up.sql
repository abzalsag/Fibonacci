INSERT INTO categories (name, slug) VALUES
('Электроника', 'electronics'),
('Смартфоны', 'smartphones'),
('Компьютеры', 'computers'),
('Бытовая техника', 'home-appliances'),
('Одежда', 'clothing'),
('Обувь', 'shoes'),
('Спорт', 'sports'),
('Дом и интерьер', 'home')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO stores (name, slug, website_url) VALUES
('Kaspi Магазин', 'kaspi', 'https://kaspi.kz/shop/'),
('Technodom', 'technodom', 'https://www.technodom.kz/'),
('Sulpak', 'sulpak', 'https://www.sulpak.kz/'),
('Mechta', 'mechta', 'https://www.mechta.kz/')
ON CONFLICT (slug) DO NOTHING;

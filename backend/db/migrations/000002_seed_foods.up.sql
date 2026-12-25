-- Seed initial Indonesian food categories and popular foods for DateBite MVP

INSERT INTO food_categories (slug, name, icon) VALUES
    ('berkuah', 'Makanan Berkuah', '🍜'),
    ('bakar-goreng', 'Bakar & Goreng', '🍗'),
    ('nasi-mie', 'Nasi & Mie', '🍛'),
    ('japanese-korean', 'Jepang & Korea', '🍣'),
    ('western', 'Western & Steak', '🍔'),
    ('seafood', 'Seafood', '🦐'),
    ('cemilan-dessert', 'Cemilan & Dessert', '🍨')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO foods (category_id, slug, name, description, spice_level, budget_tier, estimated_min_price, estimated_max_price)
SELECT c.id, v.slug, v.name, v.description, v.spice_level, v.budget_tier, v.min_price, v.max_price
FROM (VALUES
    ('berkuah', 'bakso', 'Bakso', 'Bakso sapi hangat dengan kuah gurih dan mie', 1, 1, 20000, 45000),
    ('berkuah', 'soto-ayam', 'Soto Ayam', 'Soto ayam kuah kuning segar dengan koya', 0, 1, 20000, 40000),
    ('berkuah', 'seblak', 'Seblak', 'Seblak kerupuk pedas khas Bandung', 3, 1, 18000, 40000),
    ('berkuah', 'ramen', 'Ramen', 'Mie kuah kaldu gurih khas Jepang', 1, 2, 50000, 95000),
    ('nasi-mie', 'mie-ayam', 'Mie Ayam', 'Mie ayam klasik dengan pangsit atau bakso', 0, 1, 18000, 38000),
    ('nasi-mie', 'nasi-goreng', 'Nasi Goreng', 'Nasi goreng rempah dengan telur dan kerupuk', 1, 1, 22000, 48000),
    ('nasi-mie', 'nasi-padang', 'Nasi Padang', 'Nasi dengan rendang, ayam pop, dan gulai', 2, 2, 35000, 80000),
    ('bakar-goreng', 'sate-ayam', 'Sate Ayam', 'Sate ayam bumbu kacang dengan lontong', 1, 2, 35000, 70000),
    ('bakar-goreng', 'ayam-geprek', 'Ayam Geprek', 'Ayam goreng krispi dengan sambal bawang', 3, 1, 20000, 45000),
    ('bakar-goreng', 'pecel-lele', 'Pecel Lele & Ayam', 'Lalapan goreng hangat dengan sambal terasi', 2, 1, 22000, 48000),
    ('japanese-korean', 'sushi', 'Sushi', 'Aneka sushi roll dan nigiri segar', 0, 3, 90000, 180000),
    ('japanese-korean', 'korean-bbq', 'Korean BBQ', 'Daging panggang ala Korea untuk makan berdua', 1, 3, 120000, 220000),
    ('western', 'burger', 'Burger', 'Burger daging juicy dengan kentang goreng', 0, 2, 55000, 110000),
    ('western', 'steak', 'Steak', 'Steak daging panggang dengan saus pilihan', 0, 3, 100000, 220000),
    ('western', 'pasta', 'Pasta', 'Spaghetti carbonara, aglio olio, atau bolognese', 1, 2, 55000, 115000),
    ('seafood', 'seafood-bakar', 'Seafood Bakar', 'Ikan, udang, dan cumi bakar bumbu kecap', 1, 3, 100000, 200000),
    ('cemilan-dessert', 'dimsum', 'Dimsum', 'Aneka dimsum kukus dan goreng hangat', 0, 2, 40000, 85000),
    ('cemilan-dessert', 'martabak', 'Martabak Manis & Telur', 'Cemilan malam favorit untuk dinikmati bersama', 0, 2, 40000, 85000),
    ('cemilan-dessert', 'kopi-dessert', 'Kopi & Dessert Cafe', 'Nongkrong santai dengan kopi dan kue manis', 0, 2, 50000, 100000)
) AS v(cat_slug, slug, name, description, spice_level, budget_tier, min_price, max_price)
JOIN food_categories c ON c.slug = v.cat_slug
ON CONFLICT (slug) DO NOTHING;

DELETE FROM foods WHERE slug IN (
    'bakso', 'soto-ayam', 'seblak', 'ramen', 'mie-ayam', 'nasi-goreng', 'nasi-padang',
    'sate-ayam', 'ayam-geprek', 'pecel-lele', 'sushi', 'korean-bbq', 'burger',
    'steak', 'pasta', 'seafood-bakar', 'dimsum', 'martabak', 'kopi-dessert'
);

DELETE FROM food_categories WHERE slug IN (
    'berkuah', 'bakar-goreng', 'nasi-mie', 'japanese-korean', 'western', 'seafood', 'cemilan-dessert'
);

-- MAAGI Properties Seeding
-- This script creates demo properties for the system

-- Create sample properties
INSERT INTO properties (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                       title, description, property_type, address, neighborhood, city, region, country,
                       owner_id, managed_by, characteristics, purchase_price, current_value) VALUES

-- Villa Moderne à Almadies (Owned by Amadou Diop)
('550e8400-e29b-41d4-a716-446655440400', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'Villa Moderne à Almadies',
'Magnifique villa moderne avec vue sur mer, située dans le quartier résidentiel des Almadies. Comprend un jardin paysager, une piscine et un garage pour deux voitures.',
'house'::property.property_type,
'{"street": "Rue de la Corniche Ouest", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Almadies"}'::jsonb,
'Almadies', 'Dakar', 'Dakar', 'Senegal',
'550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440301',
'{"total_area": 350, "living_area": 280, "land_area": 800, "bedrooms": 4, "bathrooms": 3, "floors": 2, "condition": "excellent", "furnishing": "semi_furnished", "year_built": 2020, "features": {"has_garden": true, "has_pool": true, "has_balcony": false, "has_security": true, "has_air_con": true, "pet_friendly": true}, "utilities": {"electricity": true, "water": true, "gas": false, "internet": true, "waste_collection": true}}'::jsonb,
'{"amount": 18000000, "currency": "XOF"}'::jsonb,
'{"amount": 19800000, "currency": "XOF"}'::jsonb),

-- Appartement de Standing à Plateau (Owned by Fatou Sall)
('550e8400-e29b-41d4-a716-446655440401', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'Appartement de Standing à Plateau',
'Bel appartement de 3 pièces au cœur du Plateau, proche des bureaux et commerces. Ascenseur, balcon avec vue sur la ville.',
'apartment'::property.property_type,
'{"street": "Avenue Léopold Sédar Senghor", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Plateau"}'::jsonb,
'Plateau', 'Dakar', 'Dakar', 'Senegal',
'550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440301',
'{"total_area": 120, "living_area": 100, "land_area": 0, "bedrooms": 2, "bathrooms": 2, "floors": 1, "condition": "good", "furnishing": "unfurnished", "year_built": 2015, "features": {"has_garden": false, "has_pool": false, "has_balcony": true, "has_security": true, "has_air_con": true, "pet_friendly": false}, "utilities": {"electricity": true, "water": true, "gas": false, "internet": true, "waste_collection": true}}'::jsonb,
'{"amount": 4500000, "currency": "XOF"}'::jsonb,
'{"amount": 4950000, "currency": "XOF"}'::jsonb),

-- Maison Familiale à Sicap Liberté (Owned by Ousmane Ba)
('550e8400-e29b-41d4-a716-446655440402', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'Maison Familiale à Sicap Liberté',
'Maison familiale dans un quartier calme, idéale pour une famille. Jardin, terrasse, garage couvert.',
'house'::property.property_type,
'{"street": "Rue 6 x 27", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Sicap Liberté"}'::jsonb,
'Sicap Liberté', 'Dakar', 'Dakar', 'Senegal',
'550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440301',
'{"total_area": 180, "living_area": 150, "land_area": 300, "bedrooms": 3, "bathrooms": 2, "floors": 1, "condition": "good", "furnishing": "unfurnished", "year_built": 2010, "features": {"has_garden": true, "has_pool": false, "has_balcony": false, "has_security": false, "has_air_con": true, "pet_friendly": true}, "utilities": {"electricity": true, "water": true, "gas": false, "internet": true, "waste_collection": true}}'::jsonb,
'{"amount": 6500000, "currency": "XOF"}'::jsonb,
'{"amount": 7150000, "currency": "XOF"}'::jsonb),

-- Studio Meublé à Mermoz (Owned by Amadou Diop)
('550e8400-e29b-41d4-a716-446655440403', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'Studio Meublé à Mermoz',
'Studio moderne entièrement meublé, parfait pour jeune professionnel ou étudiant. Proche des transports en commun.',
'apartment'::property.property_type,
'{"street": "Rue Mermoz", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Mermoz"}'::jsonb,
'Mermoz', 'Dakar', 'Dakar', 'Senegal',
'550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440301',
'{"total_area": 35, "living_area": 30, "land_area": 0, "bedrooms": 1, "bathrooms": 1, "floors": 1, "condition": "good", "furnishing": "fully_furnished", "year_built": 2018, "features": {"has_garden": false, "has_pool": false, "has_balcony": true, "has_security": false, "has_air_con": true, "pet_friendly": false}, "utilities": {"electricity": true, "water": true, "gas": false, "internet": true, "waste_collection": true}}'::jsonb,
'{"amount": 1800000, "currency": "XOF"}'::jsonb,
'{"amount": 1980000, "currency": "XOF"}'::jsonb),

-- Terrain à Bâtir - Saly (Owned by Fatou Sall)
('550e8400-e29b-41d4-a716-446655440404', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'Terrain à Bâtir - Saly',
'Beau terrain à bâtir dans la station balnéaire de Saly. Proche de la plage et des commodités. Idéal pour projet résidentiel ou hôtelier.',
'land'::property.property_type,
'{"street": "Route de Saly", "city": "Mbour", "state": "", "postal_code": "", "country": "Senegal", "district": "Saly Station"}'::jsonb,
'Saly Station', 'Mbour', 'Thiès', 'Senegal',
'550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440301',
'{"total_area": 1200, "living_area": 0, "land_area": 1200, "bedrooms": 0, "bathrooms": 0, "floors": 0, "condition": "good", "furnishing": "unfurnished", "year_built": null, "features": {"has_garden": false, "has_pool": false, "has_balcony": false, "has_security": false, "has_air_con": false, "pet_friendly": false}, "utilities": {"electricity": false, "water": false, "gas": false, "internet": false, "waste_collection": false}}'::jsonb,
'{"amount": 3600000, "currency": "XOF"}'::jsonb,
'{"amount": 3960000, "currency": "XOF"}'::jsonb)

ON CONFLICT (id) DO NOTHING;

-- Create sample property sales listings
INSERT INTO sales_listings (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                           property_id, asking_price, agent_id, status, listing_date, description, features) VALUES

-- Villa Moderne à Almadies for sale
('550e8400-e29b-41d4-a716-446655440500', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440400',
'{"amount": 22000000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440305',
'active'::property.listing_status,
NOW() - INTERVAL '30 days',
'Magnifique villa avec vue mer, piscine, jardin paysager. Quartier résidentiel premium des Almadies.',
'["vue_mer", "piscine", "jardin", "garage_double", "securite_24h", "quartier_residentiel"]'::jsonb),

-- Terrain à Bâtir - Saly for sale
('550e8400-e29b-41d4-a716-446655440501', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440404',
'{"amount": 4500000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440306',
'active'::property.listing_status,
NOW() - INTERVAL '15 days',
'Terrain constructible à Saly, proche plage. Idéal pour résidence ou investissement hôtelier.',
'["proche_plage", "constructible", "investissement", "saly_station", "acces_facile"]'::jsonb)

ON CONFLICT (id) DO NOTHING;

-- Create sample rental listings
INSERT INTO rental_listings (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                            property_id, monthly_rent, security_deposit, agent_id, status, listing_date, 
                            description, lease_terms, utilities_included) VALUES

-- Appartement Plateau for rent
('550e8400-e29b-41d4-a716-446655440600', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440401',
'{"amount": 350000, "currency": "XOF"}'::jsonb,
'{"amount": 700000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440305',
'active'::property.listing_status,
NOW() - INTERVAL '20 days',
'Appartement de standing au Plateau, proche bureaux et commerces. Ascenseur, balcon vue ville.',
'{"min_lease_months": 12, "max_lease_months": 36, "renewable": true, "pets_allowed": false, "smoking_allowed": false}'::jsonb,
'["water", "electricity"]'::jsonb),

-- Studio Mermoz for rent
('550e8400-e29b-41d4-a716-446655440601', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440403',
'{"amount": 180000, "currency": "XOF"}'::jsonb,
'{"amount": 360000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440306',
'active'::property.listing_status,
NOW() - INTERVAL '10 days',
'Studio meublé moderne, parfait pour jeune professionnel. Proche transports.',
'{"min_lease_months": 6, "max_lease_months": 24, "renewable": true, "pets_allowed": false, "smoking_allowed": false}'::jsonb,
'["water", "electricity", "internet"]'::jsonb),

-- Maison Sicap Liberté for rent
('550e8400-e29b-41d4-a716-446655440602', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440402',
'{"amount": 450000, "currency": "XOF"}'::jsonb,
'{"amount": 900000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440305',
'active'::property.listing_status,
NOW() - INTERVAL '5 days',
'Maison familiale dans quartier calme, jardin, terrasse, garage. Idéale famille.',
'{"min_lease_months": 12, "max_lease_months": 60, "renewable": true, "pets_allowed": true, "smoking_allowed": false}'::jsonb,
'["water", "waste_collection"]'::jsonb)

ON CONFLICT (id) DO NOTHING;

-- Create indexes for better property lookup performance
CREATE INDEX IF NOT EXISTS idx_properties_owner ON properties(owner_id);
CREATE INDEX IF NOT EXISTS idx_properties_manager ON properties(managed_by);
CREATE INDEX IF NOT EXISTS idx_properties_tenant ON properties(tenant_id);
CREATE INDEX IF NOT EXISTS idx_properties_type ON properties(property_type);
CREATE INDEX IF NOT EXISTS idx_properties_city ON properties(city);
CREATE INDEX IF NOT EXISTS idx_properties_neighborhood ON properties(neighborhood);
CREATE INDEX IF NOT EXISTS idx_properties_characteristics ON properties USING gin(characteristics);

CREATE INDEX IF NOT EXISTS idx_sales_listings_property ON sales_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_agent ON sales_listings(agent_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_status ON sales_listings(status);
CREATE INDEX IF NOT EXISTS idx_sales_listings_price ON sales_listings USING gin(asking_price);

CREATE INDEX IF NOT EXISTS idx_rental_listings_property ON rental_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_rental_listings_agent ON rental_listings(agent_id);
CREATE INDEX IF NOT EXISTS idx_rental_listings_status ON rental_listings(status);
CREATE INDEX IF NOT EXISTS idx_rental_listings_rent ON rental_listings USING gin(monthly_rent);

-- Add comments for documentation
COMMENT ON TABLE properties IS 'Real estate properties managed in the system';
COMMENT ON TABLE sales_listings IS 'Properties listed for sale';
COMMENT ON TABLE rental_listings IS 'Properties listed for rent';
COMMENT ON COLUMN properties.characteristics IS 'JSONB field containing detailed property characteristics and features';
COMMENT ON COLUMN properties.address IS 'JSONB field containing structured address information';
COMMENT ON COLUMN sales_listings.asking_price IS 'JSONB Money object with amount and currency';
COMMENT ON COLUMN rental_listings.monthly_rent IS 'JSONB Money object with amount and currency for monthly rent';
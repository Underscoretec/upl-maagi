-- MAAGI Properties Seeding (Revised)
-- This script creates demo properties with proper foreign key references
-- Updated to work with the current database schema and existing users/tenants

\echo 'Seeding properties with sample data...';

-- Reference data:
-- Tenant ID: 550e8400-e29b-41d4-a716-446655440001 (MAAGI Demo Company)
-- Users:
--   Admin: 550e8400-e29b-41d4-a716-446655440300 (admin@maagi-demo.com)
--   Manager: 550e8400-e29b-41d4-a716-446655440301 (manager@maagi-demo.com)
--   Amadou Diop (Owner): 550e8400-e29b-41d4-a716-446655440302 (amadou.diop@example.com)
--   Fatou Sall (Owner): 550e8400-e29b-41d4-a716-446655440303 (fatou.sall@example.com)
--   Ousmane Ba (Owner): 550e8400-e29b-41d4-a716-446655440304 (ousmane.ba@example.com)
--   Ibrahima Ndiaye (Agent): 550e8400-e29b-41d4-a716-446655440305 (ibrahima.ndiaye@maagi-demo.com)
--   Awa Cisse (Agent): 550e8400-e29b-41d4-a716-446655440306 (awa.cisse@maagi-demo.com)

-- Insert sample properties with proper structure
INSERT INTO properties (
    id, created_by, updated_by, tenant_id, 
    title, description, property_type, property_status,
    address, neighborhood, city, region, country, 
    latitude, longitude,
    total_area, living_area, land_area, bedrooms, bathrooms, 
    floors, parking_spaces, year_built, condition, furnishing,
    features, utilities_electricity, utilities_water, utilities_gas,
    utilities_internet, utilities_cable_tv, utilities_waste_collection,
    owner_id, manager_id, purchase_price, current_value,
    created_at, updated_at
) VALUES 

-- Property 1: Villa Moderne Almadies (Owned by Amadou Diop)
('550e8400-e29b-41d4-a716-446655440400', 
 '550e8400-e29b-41d4-a716-446655440301', 
 '550e8400-e29b-41d4-a716-446655440301', 
 '550e8400-e29b-41d4-a716-446655440001',
 'Villa Moderne à Almadies', 
 'Magnifique villa moderne avec vue sur mer, située dans le quartier résidentiel des Almadies. Comprend un jardin paysager, une piscine et un garage pour deux voitures.',
 'house', 'available',
 '{"street": "Rue de la Corniche Ouest", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Almadies"}',
 'Almadies', 'Dakar', 'Dakar', 'Senegal',
 14.7392, -17.4856,
 350.00, 280.00, 800.00, 4, 3,
 2, 2, 2020, 'excellent', 'semi_furnished',
 '{"has_pool": true, "has_garden": true, "has_security": true, "has_balcony": false, "has_air_conditioning": true, "pet_friendly": true}',
 true, true, false, true, false, true,
 '550e8400-e29b-41d4-a716-446655440302', 
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 18000000000, "currency": "XOF"}', 
 '{"amount": 19800000000, "currency": "XOF"}',
 NOW() - INTERVAL '60 days', NOW() - INTERVAL '5 days'),

-- Property 2: Appartement Plateau (Owned by Fatou Sall)  
('550e8400-e29b-41d4-a716-446655440401',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 'Appartement de Standing à Plateau',
 'Bel appartement de 3 pièces au cœur du Plateau, proche des bureaux et commerces. Ascenseur, balcon avec vue sur la ville.',
 'apartment', 'rented',
 '{"street": "Avenue Léopold Sédar Senghor", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Plateau"}',
 'Plateau', 'Dakar', 'Dakar', 'Senegal',
 14.6928, -17.4467,
 120.00, 100.00, 0.00, 2, 2,
 1, 0, 2015, 'good', 'unfurnished',
 '{"has_pool": false, "has_garden": false, "has_security": true, "has_balcony": true, "has_air_conditioning": true, "pet_friendly": false}',
 true, true, false, true, false, true,
 '550e8400-e29b-41d4-a716-446655440303',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 4500000000, "currency": "XOF"}',
 '{"amount": 4950000000, "currency": "XOF"}',
 NOW() - INTERVAL '90 days', NOW() - INTERVAL '30 days'),

-- Property 3: Maison Familiale Sicap Liberté (Owned by Ousmane Ba)
('550e8400-e29b-41d4-a716-446655440402',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 'Maison Familiale à Sicap Liberté',
 'Maison familiale dans un quartier calme, idéale pour une famille. Jardin, terrasse, garage couvert.',
 'house', 'available',
 '{"street": "Rue 6 x 27", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Sicap Liberté"}',
 'Sicap Liberté', 'Dakar', 'Dakar', 'Senegal',
 14.7167, -17.4833,
 180.00, 150.00, 300.00, 3, 2,
 1, 1, 2010, 'good', 'unfurnished',
 '{"has_pool": false, "has_garden": true, "has_security": false, "has_balcony": false, "has_air_conditioning": true, "pet_friendly": true}',
 true, true, false, true, false, true,
 '550e8400-e29b-41d4-a716-446655440304',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 6500000000, "currency": "XOF"}',
 '{"amount": 7150000000, "currency": "XOF"}',
 NOW() - INTERVAL '75 days', NOW() - INTERVAL '20 days'),

-- Property 4: Studio Mermoz (Owned by Amadou Diop) 
('550e8400-e29b-41d4-a716-446655440403',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 'Studio Meublé à Mermoz',
 'Studio moderne entièrement meublé, parfait pour jeune professionnel ou étudiant. Proche des transports en commun.',
 'apartment', 'available',
 '{"street": "Rue Mermoz", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Mermoz"}',
 'Mermoz', 'Dakar', 'Dakar', 'Senegal',
 14.7167, -17.4833,
 35.00, 30.00, 0.00, 1, 1,
 1, 0, 2018, 'good', 'fully_furnished',
 '{"has_pool": false, "has_garden": false, "has_security": false, "has_balcony": true, "has_air_conditioning": true, "pet_friendly": false}',
 true, true, false, true, false, true,
 '550e8400-e29b-41d4-a716-446655440302',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 1800000000, "currency": "XOF"}',
 '{"amount": 1980000000, "currency": "XOF"}',
 NOW() - INTERVAL '45 days', NOW() - INTERVAL '10 days'),

-- Property 5: Terrain Saly (Owned by Fatou Sall)
('550e8400-e29b-41d4-a716-446655440404',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 'Terrain à Bâtir - Saly',
 'Beau terrain à bâtir dans la station balnéaire de Saly. Proche de la plage et des commodités. Idéal pour projet résidentiel ou hôtelier.',
 'land', 'available',
 '{"street": "Route de Saly", "city": "Mbour", "state": "", "postal_code": "", "country": "Senegal", "district": "Saly Station"}',
 'Saly Station', 'Mbour', 'Thiès', 'Senegal',
 14.2833, -17.1167,
 1200.00, 0.00, 1200.00, 0, 0,
 0, 0, NULL, 'excellent', 'unfurnished',
 '{"has_pool": false, "has_garden": false, "has_security": false, "has_balcony": false, "has_air_conditioning": false, "pet_friendly": false}',
 false, false, false, false, false, false,
 '550e8400-e29b-41d4-a716-446655440303',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 3600000000, "currency": "XOF"}',
 '{"amount": 3960000000, "currency": "XOF"}',
 NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days')

ON CONFLICT (id) DO NOTHING;

-- Add some sample property images
INSERT INTO property_images (
    id, created_by, updated_by, tenant_id,
    property_id, image_type, title, description,
    file_name, file_size, image_url, thumbnail_url,
    width, height, is_primary, sort_order, uploaded_by, uploaded_at
) VALUES

-- Images for Villa Almadies  
('550e8400-e29b-41d4-a716-446655440700',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 '550e8400-e29b-41d4-a716-446655440400',
 'exterior', 'Vue façade villa', 'Vue de la façade principale de la villa',
 'villa_almadies_facade.jpg', 2048576, 
 '/storage/properties/villa_almadies_facade.jpg',
 '/storage/properties/thumbs/villa_almadies_facade_thumb.jpg',
 1920, 1080, true, 1,
 '550e8400-e29b-41d4-a716-446655440301', NOW() - INTERVAL '50 days'),

('550e8400-e29b-41d4-a716-446655440701',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 '550e8400-e29b-41d4-a716-446655440400',
 'interior', 'Salon principal', 'Vue du salon avec vue mer',
 'villa_almadies_salon.jpg', 1536000,
 '/storage/properties/villa_almadies_salon.jpg',
 '/storage/properties/thumbs/villa_almadies_salon_thumb.jpg',
 1600, 1200, false, 2,
 '550e8400-e29b-41d4-a716-446655440301', NOW() - INTERVAL '50 days'),

-- Images for Appartement Plateau
('550e8400-e29b-41d4-a716-446655440702',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 '550e8400-e29b-41d4-a716-446655440401',
 'exterior', 'Vue immeuble', 'Vue de l''immeuble au Plateau',
 'appt_plateau_building.jpg', 1024000,
 '/storage/properties/appt_plateau_building.jpg',
 '/storage/properties/thumbs/appt_plateau_building_thumb.jpg',
 1400, 933, true, 1,
 '550e8400-e29b-41d4-a716-446655440301', NOW() - INTERVAL '80 days')

ON CONFLICT (id) DO NOTHING;

-- Add some sample property documents
INSERT INTO property_documents (
    id, created_by, updated_by, tenant_id,
    property_id, document_type, title, 
    file_name, file_size, mime_type, file_url,
    uploaded_by, uploaded_at, is_verified, verified_by, verified_at
) VALUES

-- Documents for Villa Almadies
('550e8400-e29b-41d4-a716-446655440800',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 '550e8400-e29b-41d4-a716-446655440400',
 'title_deed', 'Titre Foncier Villa Almadies',
 'titre_foncier_almadies.pdf', 512000, 'application/pdf',
 '/storage/documents/titre_foncier_almadies.pdf',
 '550e8400-e29b-41d4-a716-446655440302', NOW() - INTERVAL '55 days',
 true, '550e8400-e29b-41d4-a716-446655440301', NOW() - INTERVAL '54 days'),

('550e8400-e29b-41d4-a716-446655440801',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440001',
 '550e8400-e29b-41d4-a716-446655440400',
 'building_permit', 'Permis de Construire',
 'permis_construire_almadies.pdf', 256000, 'application/pdf',
 '/storage/documents/permis_construire_almadies.pdf',
 '550e8400-e29b-41d4-a716-446655440302', NOW() - INTERVAL '55 days',
 true, '550e8400-e29b-41d4-a716-446655440301', NOW() - INTERVAL '54 days')

ON CONFLICT (id) DO NOTHING;

-- Property listing statistics update
SELECT 
    COUNT(*) as total_properties,
    COUNT(CASE WHEN property_status = 'available' THEN 1 END) as available_properties,
    COUNT(CASE WHEN property_status = 'rented' THEN 1 END) as rented_properties,
    COUNT(CASE WHEN property_type = 'house' THEN 1 END) as houses,
    COUNT(CASE WHEN property_type = 'apartment' THEN 1 END) as apartments,
    COUNT(CASE WHEN property_type = 'land' THEN 1 END) as land_plots
FROM properties 
WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001';

\echo 'Properties seeding completed successfully!';
\echo 'Sample data includes:';
\echo '- 5 properties (2 houses, 2 apartments, 1 land)';
\echo '- 3 property images';  
\echo '- 2 property documents';
\echo '- Properties owned by Amadou Diop, Fatou Sall, and Ousmane Ba';
\echo '- All managed by Property Manager';
\echo '- Mixed availability status (available/rented)';
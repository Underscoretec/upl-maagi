-- +goose Up
-- +goose StatementBegin
-- Recreate property tables with correct field names matching original seed data

-- Drop existing property tables and recreate with correct structure
DROP TABLE IF EXISTS property.property_documents CASCADE;
DROP TABLE IF EXISTS property.property_images CASCADE;
DROP TABLE IF EXISTS property.properties CASCADE;

-- Recreate properties table with correct field names from original seed data
CREATE TABLE property.properties (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Basic Information
    title VARCHAR(255) NOT NULL,
    description TEXT,
    property_type property.property_type NOT NULL,
    property_status property.property_status DEFAULT 'available',
    
    -- Location
    address JSONB,
    neighborhood VARCHAR(255),
    city VARCHAR(255) NOT NULL,
    region VARCHAR(255),
    country VARCHAR(100) DEFAULT 'Senegal',
    
    -- GPS Coordinates (original field names from seed data)
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Physical Characteristics
    total_area DECIMAL(10, 2),
    living_area DECIMAL(10, 2),
    land_area DECIMAL(10, 2),
    bedrooms INTEGER DEFAULT 0,
    bathrooms INTEGER DEFAULT 0,
    floors INTEGER DEFAULT 1,
    parking_spaces INTEGER DEFAULT 0,
    year_built INTEGER,
    condition VARCHAR(50) DEFAULT 'good',
    furnishing VARCHAR(50) DEFAULT 'unfurnished',
    features JSONB DEFAULT '{}',
    
    -- Utilities (original field names from seed data)
    utilities_electricity BOOLEAN DEFAULT FALSE,
    utilities_water BOOLEAN DEFAULT FALSE,
    utilities_gas BOOLEAN DEFAULT FALSE,
    utilities_internet BOOLEAN DEFAULT FALSE,
    utilities_cable_tv BOOLEAN DEFAULT FALSE,
    utilities_waste_collection BOOLEAN DEFAULT FALSE,
    
    -- Ownership & Management
    owner_id UUID NOT NULL,
    manager_id UUID,
    
    -- Financial
    purchase_price JSONB,
    current_value JSONB,
    
    -- Status Management
    created_by UUID NOT NULL,
    updated_by UUID,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Property documents table
CREATE TABLE property.property_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES property.properties(id) ON DELETE CASCADE,
    document_type VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    uploaded_by UUID NOT NULL,
    is_public BOOLEAN DEFAULT FALSE,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Property images table
CREATE TABLE property.property_images (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL REFERENCES property.properties(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    thumbnail_url TEXT,
    title VARCHAR(255),
    description TEXT,
    is_primary BOOLEAN DEFAULT FALSE,
    display_order INTEGER DEFAULT 0,
    metadata JSONB DEFAULT '{}',
    uploaded_by UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX idx_properties_tenant_id ON property.properties(tenant_id);
CREATE INDEX idx_properties_property_type ON property.properties(property_type);
CREATE INDEX idx_properties_property_status ON property.properties(property_status);
CREATE INDEX idx_properties_city ON property.properties(city);
CREATE INDEX idx_properties_owner_id ON property.properties(owner_id);
CREATE INDEX idx_properties_manager_id ON property.properties(manager_id) WHERE manager_id IS NOT NULL;
CREATE INDEX idx_properties_created_at ON property.properties(created_at);
CREATE INDEX idx_properties_gps ON property.properties(latitude, longitude) WHERE latitude IS NOT NULL;

CREATE INDEX idx_property_documents_property ON property.property_documents(property_id);
CREATE INDEX idx_property_documents_type ON property.property_documents(document_type);
CREATE INDEX idx_property_documents_uploaded_by ON property.property_documents(uploaded_by);

CREATE INDEX idx_property_images_property ON property.property_images(property_id);
CREATE INDEX idx_property_images_primary ON property.property_images(property_id, is_primary) WHERE is_primary = TRUE;
CREATE INDEX idx_property_images_order ON property.property_images(property_id, display_order);

-- Seed property data
INSERT INTO property.properties (
    id, tenant_id, 
    title, description, property_type, property_status,
    address, neighborhood, city, region, country, 
    latitude, longitude,
    total_area, living_area, land_area, bedrooms, bathrooms, 
    floors, parking_spaces, year_built, condition, furnishing,
    features, utilities_electricity, utilities_water, utilities_gas,
    utilities_internet, utilities_cable_tv, utilities_waste_collection,
    owner_id, manager_id, purchase_price, current_value,
    created_by, updated_by,
    created_at, updated_at
) VALUES 

-- Property 1: Villa Moderne Almadies (Owned by Amadou Diop)
('550e8400-e29b-41d4-a716-446655440400', 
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
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '60 days', NOW() - INTERVAL '5 days'),

-- Property 2: Appartement Plateau (Owned by Fatou Sall)  
('550e8400-e29b-41d4-a716-446655440401',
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
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '90 days', NOW() - INTERVAL '30 days'),

-- Property 3: Maison Familiale Sicap Liberté (Owned by Ousmane Ba)
('550e8400-e29b-41d4-a716-446655440402',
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
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '75 days', NOW() - INTERVAL '20 days'),

-- Property 4: Studio Mermoz (Owned by Amadou Diop) 
('550e8400-e29b-41d4-a716-446655440403',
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
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '45 days', NOW() - INTERVAL '10 days'),

-- Property 5: Terrain Saly (Owned by Fatou Sall)
('550e8400-e29b-41d4-a716-446655440404',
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
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days'),

-- Property 6: Commercial Office Space
('550e8400-e29b-41d4-a716-446655440405',
 '550e8400-e29b-41d4-a716-446655440001',
 'Bureau Commercial Centre-Ville',
 'Espace de bureau moderne au centre-ville de Dakar, parfait pour entreprises et cabinets professionnels. Climatisé avec parking.',
 'office', 'available',
 '{"street": "Avenue Lamine Gueye", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Centre-Ville"}',
 'Centre-Ville', 'Dakar', 'Dakar', 'Senegal',
 14.6937, -17.4441,
 150.00, 150.00, 0.00, 0, 2,
 1, 5, 2019, 'excellent', 'unfurnished',
 '{"has_pool": false, "has_garden": false, "has_security": true, "has_balcony": false, "has_air_conditioning": true, "pet_friendly": false}',
 true, true, false, true, false, true,
 '550e8400-e29b-41d4-a716-446655440302',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 8500000000, "currency": "XOF"}',
 '{"amount": 9350000000, "currency": "XOF"}',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '25 days', NOW() - INTERVAL '8 days'),

-- Property 7: Retail Shop
('550e8400-e29b-41d4-a716-446655440406',
 '550e8400-e29b-41d4-a716-446655440001',
 'Boutique Commerciale Sandaga',
 'Boutique bien située au marché Sandaga, idéale pour commerce de détail. Grande vitrine, espace de stockage inclus.',
 'retail', 'available',
 '{"street": "Marché Sandaga", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Medina"}',
 'Medina', 'Dakar', 'Dakar', 'Senegal',
 14.6760, -17.4556,
 80.00, 60.00, 0.00, 0, 1,
 1, 0, 2012, 'good', 'unfurnished',
 '{"has_pool": false, "has_garden": false, "has_security": true, "has_balcony": false, "has_air_conditioning": false, "pet_friendly": false}',
 true, true, false, false, false, true,
 '550e8400-e29b-41d4-a716-446655440304',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 3200000000, "currency": "XOF"}',
 '{"amount": 3520000000, "currency": "XOF"}',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '40 days', NOW() - INTERVAL '12 days'),

-- Property 8: Warehouse
('550e8400-e29b-41d4-a716-446655440407',
 '550e8400-e29b-41d4-a716-446655440001',
 'Entrepôt Industriel Thiaroye',
 'Grand entrepôt industriel avec quai de chargement, idéal pour stockage et distribution. Sécurisé 24h/24.',
 'warehouse', 'available',
 '{"street": "Zone Industrielle", "city": "Pikine", "state": "", "postal_code": "", "country": "Senegal", "district": "Thiaroye"}',
 'Thiaroye', 'Pikine', 'Dakar', 'Senegal',
 14.7644, -17.3894,
 800.00, 750.00, 1000.00, 0, 2,
 1, 10, 2016, 'good', 'unfurnished',
 '{"has_pool": false, "has_garden": false, "has_security": true, "has_balcony": false, "has_air_conditioning": false, "pet_friendly": false}',
 true, true, false, false, false, true,
 '550e8400-e29b-41d4-a716-446655440303',
 '550e8400-e29b-41d4-a716-446655440301',
 '{"amount": 12000000000, "currency": "XOF"}',
 '{"amount": 13200000000, "currency": "XOF"}',
 '550e8400-e29b-41d4-a716-446655440301',
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '35 days', NOW() - INTERVAL '18 days')

ON CONFLICT (id) DO NOTHING;

-- Seed property images
INSERT INTO property.property_images (
    id, property_id, url, thumbnail_url, title, description,
    is_primary, display_order, uploaded_by,
    created_at, updated_at
) VALUES

-- Images for Villa Almadies  
('550e8400-e29b-41d4-a716-446655440700',
 '550e8400-e29b-41d4-a716-446655440400',
 '/storage/properties/villa_almadies_facade.jpg',
 '/storage/properties/thumbs/villa_almadies_facade_thumb.jpg',
 'Vue façade villa', 'Vue de la façade principale de la villa',
 true, 1,
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '50 days', NOW() - INTERVAL '50 days'),

('550e8400-e29b-41d4-a716-446655440701',
 '550e8400-e29b-41d4-a716-446655440400',
 '/storage/properties/villa_almadies_salon.jpg',
 '/storage/properties/thumbs/villa_almadies_salon_thumb.jpg',
 'Salon principal', 'Vue du salon avec vue mer',
 false, 2,
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '50 days', NOW() - INTERVAL '50 days'),

-- Images for Appartement Plateau
('550e8400-e29b-41d4-a716-446655440702',
 '550e8400-e29b-41d4-a716-446655440401',
 '/storage/properties/appt_plateau_building.jpg',
 '/storage/properties/thumbs/appt_plateau_building_thumb.jpg',
 'Vue immeuble', 'Vue de l''immeuble au Plateau',
 true, 1,
 '550e8400-e29b-41d4-a716-446655440301',
 NOW() - INTERVAL '80 days', NOW() - INTERVAL '80 days')

ON CONFLICT (id) DO NOTHING;

-- Seed property documents
INSERT INTO property.property_documents (
    id, property_id, document_type, title, 
    file_path, file_size, mime_type,
    uploaded_by, created_at, updated_at
) VALUES

-- Documents for Villa Almadies
('550e8400-e29b-41d4-a716-446655440800',
 '550e8400-e29b-41d4-a716-446655440400',
 'title_deed', 'Titre Foncier Villa Almadies',
 '/storage/documents/titre_foncier_almadies.pdf', 512000, 'application/pdf',
 '550e8400-e29b-41d4-a716-446655440302', 
 NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days'),

('550e8400-e29b-41d4-a716-446655440801',
 '550e8400-e29b-41d4-a716-446655440400',
 'building_permit', 'Permis de Construire',
 '/storage/documents/permis_construire_almadies.pdf', 256000, 'application/pdf',
 '550e8400-e29b-41d4-a716-446655440302', 
 NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days')

ON CONFLICT (id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS property.property_images;
DROP TABLE IF EXISTS property.property_documents;
DROP TABLE IF EXISTS property.properties;
-- +goose StatementEnd
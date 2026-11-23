-- MAAGI Property Data Seeding
-- This script creates property tables and sample data for API testing

\echo 'Creating property tables and seeding data...';

-- Create property tables first (since GORM migration isn't working)
CREATE TABLE IF NOT EXISTS property.properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Basic Information
    title VARCHAR(500) NOT NULL,
    description TEXT,
    property_type VARCHAR(50) NOT NULL,
    property_status VARCHAR(50) DEFAULT 'available',
    
    -- Location
    address JSONB,
    neighborhood VARCHAR(255),
    city VARCHAR(255) NOT NULL,
    region VARCHAR(255),
    country VARCHAR(255) DEFAULT 'Senegal',
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Physical Characteristics (embedded from PropertyCharacteristics)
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
    features JSONB,
    
    -- Utilities (embedded from PropertyUtilities)
    utilities_electricity BOOLEAN DEFAULT true,
    utilities_water BOOLEAN DEFAULT true,
    utilities_gas BOOLEAN DEFAULT false,
    utilities_internet BOOLEAN DEFAULT false,
    utilities_cable_tv BOOLEAN DEFAULT false,
    utilities_waste_collection BOOLEAN DEFAULT true,
    
    -- Ownership & Management
    owner_id UUID NOT NULL,
    manager_id UUID,
    
    -- Financial
    purchase_price JSONB,
    current_value JSONB,
    
    -- Legal Information (embedded from PropertyLegalInfo)
    title_deed_number VARCHAR(255),
    title_deed_date DATE,
    land_certificate VARCHAR(255),
    tax_id VARCHAR(255),
    zoning_type VARCHAR(255),
    building_permit VARCHAR(255),
    compliance_status VARCHAR(255),
    legal_restrictions JSONB,
    
    -- Status Management
    last_inspection_at TIMESTAMPTZ,
    
    FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id),
    FOREIGN KEY (owner_id) REFERENCES user_management.users(id)
);

-- Create property documents table
CREATE TABLE IF NOT EXISTS property.property_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    
    property_id UUID NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    file_url VARCHAR(500) NOT NULL,
    uploaded_by UUID NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    is_verified BOOLEAN DEFAULT false,
    verified_by UUID,
    verified_at TIMESTAMPTZ,
    
    FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE,
    FOREIGN KEY (uploaded_by) REFERENCES user_management.users(id)
);

-- Create property images table
CREATE TABLE IF NOT EXISTS property.property_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    
    property_id UUID NOT NULL,
    image_type VARCHAR(50) NOT NULL,
    title VARCHAR(255),
    description TEXT,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT,
    image_url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    width INTEGER,
    height INTEGER,
    is_primary BOOLEAN DEFAULT false,
    sort_order INTEGER DEFAULT 0,
    uploaded_by UUID NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    
    FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE,
    FOREIGN KEY (uploaded_by) REFERENCES user_management.users(id)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_properties_tenant ON properties(tenant_id);
CREATE INDEX IF NOT EXISTS idx_properties_owner ON properties(owner_id);
CREATE INDEX IF NOT EXISTS idx_properties_type ON properties(property_type);
CREATE INDEX IF NOT EXISTS idx_properties_status ON properties(property_status);
CREATE INDEX IF NOT EXISTS idx_properties_city ON properties(city);
CREATE INDEX IF NOT EXISTS idx_properties_location ON properties(latitude, longitude);

CREATE INDEX IF NOT EXISTS idx_property_documents_property ON property_documents(property_id);
CREATE INDEX IF NOT EXISTS idx_property_documents_type ON property_documents(document_type);

CREATE INDEX IF NOT EXISTS idx_property_images_property ON property_images(property_id);
CREATE INDEX IF NOT EXISTS idx_property_images_primary ON property_images(property_id, is_primary);

\echo 'Property tables created successfully...';

-- Now seed the property data

-- Insert sample properties
DO $$
BEGIN
    -- Check if property data already exists
    IF (SELECT COUNT(*) FROM properties) = 0 THEN
        -- Insert sample properties
        INSERT INTO property.properties (
            id, created_by, updated_by, tenant_id, 
            title, description, property_type, property_status,
            bedrooms, bathrooms, total_area, land_area,
            year_built, parking_spaces, condition, furnishing,
            city, region, country, latitude, longitude, 
            owner_id, manager_id, purchase_price, current_value,
            features, utilities_electricity, utilities_water, utilities_internet,
            created_at, updated_at
        ) VALUES 
        -- Property 1: Villa Moderne Almadies (for sale)
        ('550e8400-e29b-41d4-a716-446655440400', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'Villa Moderne Almadies', 'Magnifique villa moderne de 5 chambres avec piscine et jardin paysager située dans le quartier résidentiel des Almadies', 'house', 'available',
         5, 4, 450.00, 800.00,
         2020, 3, 'excellent', 'fully_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7392, -17.4856, 
         '550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440305', 
         '{"amount": 35000000000, "currency": "XOF"}', '{"amount": 38000000000, "currency": "XOF"}',
         '{"has_pool": true, "has_garden": true, "has_security": true}', true, true, true,
         NOW() - INTERVAL '60 days', NOW() - INTERVAL '5 days'),
        
        -- Property 2: Appartement Plateau (for rent)
        ('550e8400-e29b-41d4-a716-446655440401', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'Appartement Standing Plateau', 'Appartement moderne de 3 pièces au cœur du Plateau avec vue sur la mer', 'apartment', 'rented',
         3, 2, 120.00, 0.00,
         2018, 1, 'excellent', 'semi_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.6928, -17.4467, 
         '550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440305',
         NULL, '{"amount": 9500000000, "currency": "XOF"}',
         '{"has_balcony": true, "has_elevator": true}', true, true, true,
         NOW() - INTERVAL '90 days', NOW() - INTERVAL '30 days'),
         
        -- Property 3: Studio Mermoz (for rent)
        ('550e8400-e29b-41d4-a716-446655440403', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'Studio Moderne Mermoz', 'Studio équipé et meublé dans un quartier calme de Mermoz', 'apartment', 'available',
         1, 1, 45.00, 0.00,
         2019, 0, 'good', 'fully_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7167, -17.4833, 
         '550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440306',
         NULL, '{"amount": 3500000000, "currency": "XOF"}',
         '{"has_air_conditioning": true}', true, true, true,
         NOW() - INTERVAL '45 days', NOW() - INTERVAL '10 days'),
         
        -- Property 4: Villa Saly (for sale)
        ('550e8400-e29b-41d4-a716-446655440404', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'Villa Bord de Mer Saly', 'Villa de vacances avec accès direct à la plage à Saly Portudal', 'house', 'available',
         4, 3, 320.00, 600.00,
         2015, 2, 'good', 'semi_furnished',
         'Saly', 'Thiès', 'Senegal', 14.2833, -17.1167, 
         '550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440306',
         '{"amount": 18000000000, "currency": "XOF"}', '{"amount": 22000000000, "currency": "XOF"}',
         '{"has_garden": true, "beach_access": true}', true, true, false,
         NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days'),
         
        -- Property 5: Terrain Sangalkam (land for sale)
        ('550e8400-e29b-41d4-a716-446655440405', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'Terrain Titre Foncier Sangalkam', 'Terrain viabilisé de 500m² avec titre foncier dans la nouvelle ville de Sangalkam', 'land', 'available',
         0, 0, 500.00, 500.00,
         0, 0, 'excellent', 'unfurnished',
         'Sangalkam', 'Rufisque', 'Senegal', 14.7000, -17.2500, 
         '550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440305',
         NULL, '{"amount": 4500000000, "currency": "XOF"}',
         '{"title_deed": true, "utilities_ready": true}', true, true, false,
         NOW() - INTERVAL '20 days', NOW() - INTERVAL '5 days');

        RAISE NOTICE 'Sample properties created:';
        RAISE NOTICE '  - Villa Moderne Almadies (5 bed, for sale) - 380M XOF';
        RAISE NOTICE '  - Appartement Plateau (3 bed, rented) - 95M XOF'; 
        RAISE NOTICE '  - Studio Mermoz (1 bed, available) - 35M XOF';
        RAISE NOTICE '  - Villa Saly (4 bed, for sale) - 220M XOF';
        RAISE NOTICE '  - Terrain Sangalkam (500m², for sale) - 45M XOF';
    ELSE
        RAISE NOTICE 'Property data already exists, skipping seed...';
    END IF;
END $$;

\echo 'Property data seeding completed!';
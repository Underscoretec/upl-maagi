-- MAAGI Property Data Seeding with Property Codes
-- Updated version that includes property codes from the start
-- This script creates property tables and sample data with property codes for API testing

\echo 'Creating property tables and seeding data with property codes...';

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
    
    -- Property Code System (NEW)
    property_code VARCHAR(15) UNIQUE,
    property_code_version INTEGER DEFAULT 2,
    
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
    owner_id UUID,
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
    last_inspection_at TIMESTAMPTZ
);

-- Create indexes for property codes
CREATE UNIQUE INDEX IF NOT EXISTS idx_property_code_unique 
ON property.properties (property_code) 
WHERE property_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_property_code_prefix 
ON property.properties (LEFT(property_code, 5)) 
WHERE property_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_property_code_version 
ON property.properties (property_code_version);

-- Create other necessary indexes
CREATE INDEX IF NOT EXISTS idx_properties_tenant_id ON property.properties(tenant_id);
CREATE INDEX IF NOT EXISTS idx_properties_owner_id ON property.properties(owner_id);
CREATE INDEX IF NOT EXISTS idx_properties_manager_id ON property.properties(manager_id);
CREATE INDEX IF NOT EXISTS idx_properties_type ON property.properties(property_type);
CREATE INDEX IF NOT EXISTS idx_properties_status ON property.properties(property_status);
CREATE INDEX IF NOT EXISTS idx_properties_city ON property.properties(city);

-- Seed properties with property codes
DO $$ 
DECLARE
    tenant_id_demo UUID := '550e8400-e29b-41d4-a716-446655440001';
    demo_user_id UUID := '550e8400-e29b-41d4-a716-446655440300'; -- System Admin
    demo_owner1_id UUID := '550e8400-e29b-41d4-a716-446655440302'; -- John Doe
    demo_owner2_id UUID := '550e8400-e29b-41d4-a716-446655440303'; -- Jane Smith  
    demo_owner3_id UUID := '550e8400-e29b-41d4-a716-446655440304'; -- Bob Johnson
    demo_manager1_id UUID := '550e8400-e29b-41d4-a716-446655440305'; -- Property Manager
    demo_manager2_id UUID := '550e8400-e29b-41d4-a716-446655440306'; -- Assistant Manager
BEGIN
    -- Check if property data already exists
    IF (SELECT COUNT(*) FROM property.properties) = 0 THEN
        -- Insert sample properties WITH property codes
        INSERT INTO property.properties (
            id, created_by, updated_by, tenant_id, 
            title, description, property_type, property_status,
            bedrooms, bathrooms, total_area, land_area,
            year_built, parking_spaces, condition, furnishing,
            city, region, country, latitude, longitude, 
            owner_id, manager_id, purchase_price, current_value,
            features, utilities_electricity, utilities_water, utilities_internet,
            property_code, property_code_version,  -- NEW: Property codes included
            created_at, updated_at
        ) VALUES 
        
        -- Property 1: Villa Moderne Almadies (for sale)
        ('550e8400-e29b-41d4-a716-446655440400', demo_user_id, demo_user_id, tenant_id_demo,
         'Villa Moderne Almadies', 'Magnifique villa moderne de 5 chambres avec piscine et jardin paysager située dans le quartier résidentiel des Almadies', 'house', 'available',
         5, 4, 450.00, 800.00,
         2020, 3, 'excellent', 'fully_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7392, -17.4856, 
         demo_owner1_id, demo_manager1_id, 
         '{"amount": 35000000000, "currency": "XOF"}', '{"amount": 38000000000, "currency": "XOF"}',
         '{"has_pool": true, "has_garden": true, "has_security": true}', true, true, true,
         'MAG01-VIL45-A', 2,  -- V2 format property code
         NOW() - INTERVAL '60 days', NOW() - INTERVAL '5 days'),
        
        -- Property 2: Appartement Plateau (for rent) 
        ('550e8400-e29b-41d4-a716-446655440401', demo_user_id, demo_user_id, tenant_id_demo,
         'Appartement Standing Plateau', 'Appartement moderne de 3 pièces au cœur du Plateau avec vue sur la mer', 'apartment', 'rented',
         3, 2, 120.00, 0.00,
         2018, 1, 'excellent', 'semi_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.6928, -17.4467, 
         demo_owner2_id, demo_manager1_id,
         NULL, '{"amount": 9500000000, "currency": "XOF"}',
         '{"has_balcony": true, "has_elevator": true}', true, true, true,
         'MAG01-APT28-B', 2,  -- V2 format property code
         NOW() - INTERVAL '90 days', NOW() - INTERVAL '30 days'),
         
        -- Property 3: Studio Mermoz (for rent)
        ('550e8400-e29b-41d4-a716-446655440403', demo_user_id, demo_user_id, tenant_id_demo,
         'Studio Moderne Mermoz', 'Studio équipé et meublé dans un quartier calme de Mermoz', 'apartment', 'available',
         1, 1, 45.00, 0.00,
         2019, 0, 'good', 'fully_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7167, -17.4833, 
         demo_owner1_id, demo_manager2_id,
         NULL, '{"amount": 3500000000, "currency": "XOF"}',
         '{"has_air_conditioning": true}', true, true, true,
         'MAG01-STU67-C', 2,  -- V2 format property code
         NOW() - INTERVAL '45 days', NOW() - INTERVAL '10 days'),
         
        -- Property 4: Villa Saly (for sale)
        ('550e8400-e29b-41d4-a716-446655440404', demo_user_id, demo_user_id, tenant_id_demo,
         'Villa Bord de Mer Saly', 'Villa de vacances avec accès direct à la plage à Saly Portudal', 'house', 'available',
         4, 3, 320.00, 600.00,
         2015, 2, 'good', 'semi_furnished',
         'Saly', 'Thiès', 'Senegal', 14.2833, -17.1167, 
         demo_owner3_id, demo_manager2_id,
         '{"amount": 18000000000, "currency": "XOF"}', '{"amount": 22000000000, "currency": "XOF"}',
         '{"has_garden": true, "beach_access": true}', true, true, false,
         'MAG01-SAL89-D', 2,  -- V2 format property code
         NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days'),
         
        -- Property 5: Terrain Sangalkam (land for sale)
        ('550e8400-e29b-41d4-a716-446655440405', demo_user_id, demo_user_id, tenant_id_demo,
         'Terrain Titre Foncier Sangalkam', 'Terrain viabilisé de 500m² avec titre foncier dans la nouvelle ville de Sangalkam', 'land', 'available',
         0, 0, 500.00, 500.00,
         0, 0, 'excellent', 'unfurnished',
         'Sangalkam', 'Rufisque', 'Senegal', 14.7000, -17.2500, 
         demo_owner3_id, demo_manager1_id,
         NULL, '{"amount": 4500000000, "currency": "XOF"}',
         '{"title_deed": true, "utilities_ready": true}', true, true, false,
         'MAG01-LND12-E', 2,  -- V2 format property code
         NOW() - INTERVAL '20 days', NOW() - INTERVAL '5 days'),
         
        -- Property 6: Demo Property for Documentation (specific known code)
        ('550e8400-e29b-41d4-a716-446655440410', demo_user_id, demo_user_id, tenant_id_demo,
         'Demo Property - Documentation Example', 'Property used for API documentation and testing examples', 'apartment', 'available',
         2, 1, 85.00, 0.00,
         2021, 1, 'good', 'unfurnished',
         'Dakar', 'Dakar', 'Senegal', 14.7000, -17.4500, 
         demo_owner1_id, demo_manager1_id, 
         '{"amount": 5000000000, "currency": "XOF"}',
         '{"has_balcony": true}', true, true, true,
         'MAG01-DOC23-X', 2,  -- Known code for documentation
         NOW() - INTERVAL '10 days', NOW()),
         
        -- Property 7: API Testing Property
        ('550e8400-e29b-41d4-a716-446655440411', demo_user_id, demo_user_id, tenant_id_demo,
         'Demo Property - API Testing', 'Property specifically for API endpoint testing', 'house', 'available',
         3, 2, 150.00, 300.00,
         2020, 2, 'excellent', 'semi_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7100, -17.4600, 
         demo_owner2_id, demo_manager1_id,
         '{"amount": 12000000000, "currency": "XOF"}',
         '{"has_garden": true, "has_security": true}', true, true, true,
         'MAG01-TEST4-Y', 2,  -- Known code for API testing
         NOW() - INTERVAL '5 days', NOW()),
         
        -- Property 8: Legacy V1 Format (for backwards compatibility testing)
        ('550e8400-e29b-41d4-a716-446655440412', demo_user_id, demo_user_id, tenant_id_demo,
         'Legacy Property - V1 Format', 'Property with legacy V1 property code format for compatibility testing', 'apartment', 'available',
         1, 1, 60.00, 0.00,
         2019, 0, 'good', 'fully_furnished',
         'Dakar', 'Dakar', 'Senegal', 14.7200, -17.4700, 
         demo_owner1_id, demo_manager2_id,
         '{"amount": 3000000000, "currency": "XOF"}',
         '{"has_air_conditioning": true}', true, true, true,
         'MAG-LEG1', 1,  -- V1 format for compatibility testing
         NOW() - INTERVAL '3 days', NOW());

        RAISE NOTICE '';
        RAISE NOTICE '==================== PROPERTIES CREATED ====================';
        RAISE NOTICE 'Sample properties created with property codes:';
        RAISE NOTICE '  1. Villa Moderne Almadies - MAG01-VIL45-A (5 bed, for sale) - 380M XOF';
        RAISE NOTICE '  2. Appartement Plateau - MAG01-APT28-B (3 bed, rented) - 95M XOF'; 
        RAISE NOTICE '  3. Studio Mermoz - MAG01-STU67-C (1 bed, available) - 35M XOF';
        RAISE NOTICE '  4. Villa Saly - MAG01-SAL89-D (4 bed, for sale) - 220M XOF';
        RAISE NOTICE '  5. Terrain Sangalkam - MAG01-LND12-E (500m², for sale) - 45M XOF';
        RAISE NOTICE '  6. Demo Property - MAG01-DOC23-X (for documentation)';
        RAISE NOTICE '  7. API Testing Property - MAG01-TEST4-Y (for API tests)';
        RAISE NOTICE '  8. Legacy Property - MAG-LEG1 (V1 format compatibility)';
        RAISE NOTICE '';
        RAISE NOTICE 'Property Code Formats:';
        RAISE NOTICE '  - V2 Format (Current): ABC12-XY345-K (13 chars with checksum)';
        RAISE NOTICE '  - V1 Format (Legacy):  ABC-1X2Z (8 chars, backwards compatible)';
        RAISE NOTICE '  - Character Set: ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
        RAISE NOTICE '  - Excluded: 0, O, 1, I, L (prevents visual confusion)';
        RAISE NOTICE '=========================================================';
        
    ELSE
        RAISE NOTICE 'Property data already exists, skipping seed...';
    END IF;
END $$;

-- Create property code audit table if it doesn't exist
CREATE TABLE IF NOT EXISTS property.property_code_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID REFERENCES property.properties(id) ON DELETE CASCADE,
    property_code VARCHAR(15) NOT NULL,
    operation_type VARCHAR(20) NOT NULL,
    code_version INTEGER NOT NULL,
    is_valid BOOLEAN,
    collision_count INTEGER DEFAULT 0,
    user_agent TEXT,
    ip_address INET,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID
);

-- Create indexes for audit table
CREATE INDEX IF NOT EXISTS idx_audit_tenant_id ON property.property_code_audit (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_property_code ON property.property_code_audit (property_code);
CREATE INDEX IF NOT EXISTS idx_audit_operation ON property.property_code_audit (operation_type);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON property.property_code_audit (created_at);

-- Log the initial property codes in audit table
INSERT INTO property.property_code_audit (
    tenant_id, property_id, property_code, operation_type, 
    code_version, is_valid, collision_count, created_at, created_by
)
SELECT 
    tenant_id, id, property_code, 'initial_seed',
    property_code_version, true, 0, created_at, created_by
FROM property.properties 
WHERE property_code IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM property.property_code_audit a 
      WHERE a.property_code = property.properties.property_code 
        AND a.operation_type = 'initial_seed'
  );

-- Create property code statistics view
CREATE OR REPLACE VIEW property.property_code_stats AS
SELECT 
    property_code_version,
    COUNT(*) as total_codes,
    COUNT(DISTINCT LEFT(property_code, CASE WHEN property_code_version = 1 THEN 3 ELSE 5 END)) as unique_tenant_prefixes,
    AVG(LENGTH(property_code)) as avg_code_length,
    MIN(created_at) as first_generated,
    MAX(created_at) as last_generated
FROM property.properties 
WHERE property_code IS NOT NULL
GROUP BY property_code_version;

-- Validation function for property codes
CREATE OR REPLACE FUNCTION property.validate_property_code_format(
    code TEXT, 
    version INTEGER DEFAULT 2
)
RETURNS BOOLEAN AS $$
BEGIN
    IF code IS NULL THEN
        RETURN FALSE;
    END IF;
    
    CASE version
        WHEN 1 THEN
            -- V1 format: ABC-1X2Z
            RETURN code ~ '^[A-Z0-9]{3}-[A-Z0-9]{4}$';
        WHEN 2 THEN
            -- V2 format: ABC12-XY345-K
            RETURN code ~ '^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{1}$';
        ELSE
            RETURN FALSE;
    END CASE;
END;
$$ LANGUAGE plpgsql;

-- Function to extract tenant prefix from property code
CREATE OR REPLACE FUNCTION property.get_tenant_prefix(
    code TEXT, 
    version INTEGER DEFAULT 2
)
RETURNS TEXT AS $$
BEGIN
    IF NOT property.validate_property_code_format(code, version) THEN
        RETURN NULL;
    END IF;
    
    CASE version
        WHEN 1 THEN
            -- V1 format: return first 3 characters before hyphen
            RETURN LEFT(code, 3);
        WHEN 2 THEN
            -- V2 format: return first 5 characters before first hyphen
            RETURN LEFT(code, 5);
        ELSE
            RETURN NULL;
    END CASE;
END;
$$ LANGUAGE plpgsql;

-- Final validation and summary
DO $$
DECLARE
    total_properties INTEGER;
    properties_with_codes INTEGER;
    unique_codes INTEGER;
    v1_codes INTEGER;
    v2_codes INTEGER;
    invalid_formats INTEGER;
BEGIN
    SELECT COUNT(*) INTO total_properties FROM property.properties;
    SELECT COUNT(*) INTO properties_with_codes FROM property.properties WHERE property_code IS NOT NULL;
    SELECT COUNT(DISTINCT property_code) INTO unique_codes FROM property.properties WHERE property_code IS NOT NULL;
    SELECT COUNT(*) INTO v1_codes FROM property.properties WHERE property_code_version = 1;
    SELECT COUNT(*) INTO v2_codes FROM property.properties WHERE property_code_version = 2;
    
    -- Check for invalid formats
    SELECT COUNT(*) INTO invalid_formats 
    FROM property.properties 
    WHERE property_code IS NOT NULL 
      AND NOT property.validate_property_code_format(property_code, property_code_version);
    
    RAISE NOTICE '';
    RAISE NOTICE '================ PROPERTY CODE SUMMARY ================';
    RAISE NOTICE 'Total Properties: %', total_properties;
    RAISE NOTICE 'Properties with Codes: %', properties_with_codes;
    RAISE NOTICE 'Unique Codes: %', unique_codes;
    RAISE NOTICE 'V1 Format Codes: %', v1_codes;
    RAISE NOTICE 'V2 Format Codes: %', v2_codes;
    RAISE NOTICE 'Invalid Formats: %', invalid_formats;
    
    IF unique_codes = properties_with_codes AND invalid_formats = 0 THEN
        RAISE NOTICE 'STATUS: ✓ All property codes are unique and valid!';
    ELSE
        RAISE NOTICE 'STATUS: ✗ Issues found with property codes!';
    END IF;
    
    RAISE NOTICE '=====================================================';
END $$;

\echo 'Property data seeding with property codes completed!';
\echo '';
\echo 'Available Property Codes for Testing:';
\echo '  - MAG01-DOC23-X (Documentation Example)';
\echo '  - MAG01-TEST4-Y (API Testing)';  
\echo '  - MAG-LEG1 (V1 Legacy Format)';
\echo '';
\echo 'You can now test the Property Code API endpoints:';
\echo '  GET /api/properties/codes/MAG01-DOC23-X/validate';
\echo '  GET /api/properties/codes/MAG01-DOC23-X';
\echo '  GET /api/properties/codes/formats';
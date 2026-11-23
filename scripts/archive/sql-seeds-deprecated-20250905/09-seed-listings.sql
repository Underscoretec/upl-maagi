-- MAAGI Property Listings Data Seeding
-- This script creates listing tables and sample data for API testing

\echo 'Creating listing tables and seeding data...';

-- Create sales listings table
CREATE TABLE IF NOT EXISTS property.sales_listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    property_id UUID NOT NULL,
    listing_type VARCHAR(50) DEFAULT 'sale',
    status VARCHAR(50) DEFAULT 'draft',
    price JSONB NOT NULL,
    description TEXT,
    is_exclusive BOOLEAN DEFAULT false,
    
    -- Listing Management
    listed_by UUID NOT NULL,
    listed_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    
    -- Sales Information
    commission_rate DECIMAL(5,4) DEFAULT 0.0000,
    minimum_offer JSONB,
    
    -- Contact Info (embedded)
    contact_name VARCHAR(255),
    contact_phone VARCHAR(50),
    contact_email VARCHAR(255),
    contact_whatsapp VARCHAR(50),
    preferred_contact VARCHAR(50),
    
    -- Viewing Rules (embedded)
    viewing_days JSONB,
    viewing_start_time VARCHAR(10),
    viewing_end_time VARCHAR(10),
    notice_required INTEGER DEFAULT 24,
    max_group_size INTEGER DEFAULT 5,
    requires_approval BOOLEAN DEFAULT false,
    special_notes TEXT,
    
    -- Marketing
    marketing_channels JSONB,
    featured_until TIMESTAMPTZ,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    viewing_count INTEGER DEFAULT 0,
    
    FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id),
    FOREIGN KEY (listed_by) REFERENCES user_management.users(id)
);

-- Create rental listings table
CREATE TABLE IF NOT EXISTS property.rental_listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    property_id UUID NOT NULL,
    listing_type VARCHAR(50) DEFAULT 'rental',
    status VARCHAR(50) DEFAULT 'draft',
    monthly_rent JSONB NOT NULL,
    description TEXT,
    
    -- Rental Terms
    min_lease_term INTEGER DEFAULT 6,
    max_lease_term INTEGER DEFAULT 24,
    security_deposit JSONB,
    utilities_included JSONB,
    pets_allowed BOOLEAN DEFAULT false,
    smoking_allowed BOOLEAN DEFAULT false,
    
    -- Listing Management
    listed_by UUID NOT NULL,
    listed_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    
    -- Contact Info (embedded)
    contact_name VARCHAR(255),
    contact_phone VARCHAR(50),
    contact_email VARCHAR(255),
    contact_whatsapp VARCHAR(50),
    preferred_contact VARCHAR(50),
    
    -- Viewing Rules (embedded)
    viewing_days JSONB,
    viewing_start_time VARCHAR(10),
    viewing_end_time VARCHAR(10),
    notice_required INTEGER DEFAULT 24,
    max_group_size INTEGER DEFAULT 5,
    requires_approval BOOLEAN DEFAULT false,
    special_notes TEXT,
    
    -- Marketing
    marketing_channels JSONB,
    featured_until TIMESTAMPTZ,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    viewing_count INTEGER DEFAULT 0,
    
    FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id),
    FOREIGN KEY (listed_by) REFERENCES user_management.users(id)
);

-- Create property viewings table
CREATE TABLE IF NOT EXISTS property.property_viewings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    
    listing_id UUID NOT NULL,
    viewer_id UUID NOT NULL,
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration INTEGER DEFAULT 30,
    status VARCHAR(50) DEFAULT 'scheduled',
    viewing_type VARCHAR(50) DEFAULT 'in_person',
    
    -- Contact Information
    viewer_name VARCHAR(255) NOT NULL,
    viewer_phone VARCHAR(50),
    viewer_email VARCHAR(255),
    group_size INTEGER DEFAULT 1,
    
    -- Scheduling
    requested_at TIMESTAMPTZ DEFAULT NOW(),
    confirmed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    
    -- Notes
    special_requests TEXT,
    viewing_notes TEXT,
    rating INTEGER,
    feedback TEXT,
    
    FOREIGN KEY (viewer_id) REFERENCES user_management.users(id),
    FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_sales_listings_property ON sales_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_status ON sales_listings(status);
CREATE INDEX IF NOT EXISTS idx_sales_listings_listed_by ON sales_listings(listed_by);
CREATE INDEX IF NOT EXISTS idx_sales_listings_tenant ON sales_listings(tenant_id);

CREATE INDEX IF NOT EXISTS idx_rental_listings_property ON rental_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_rental_listings_status ON rental_listings(status);
CREATE INDEX IF NOT EXISTS idx_rental_listings_listed_by ON rental_listings(listed_by);
CREATE INDEX IF NOT EXISTS idx_rental_listings_tenant ON rental_listings(tenant_id);

CREATE INDEX IF NOT EXISTS idx_property_viewings_listing ON property_viewings(listing_id);
CREATE INDEX IF NOT EXISTS idx_property_viewings_viewer ON property_viewings(viewer_id);
CREATE INDEX IF NOT EXISTS idx_property_viewings_scheduled ON property_viewings(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_property_viewings_status ON property_viewings(status);

\echo 'Listing tables created successfully...';

-- Seed listing data
DO $$
BEGIN
    -- Check if listing data already exists
    IF (SELECT COUNT(*) FROM sales_listings) = 0 AND (SELECT COUNT(*) FROM rental_listings) = 0 THEN
        -- Insert sales listings
        INSERT INTO property.sales_listings (
            id, created_by, updated_by, tenant_id, property_id,
            status, price, description, commission_rate,
            listed_by, contact_name, contact_phone, contact_email,
            viewing_days, viewing_start_time, viewing_end_time,
            marketing_channels, view_count, inquiry_count
        ) VALUES 
        -- Villa Almadies for sale
        ('660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '550e8400-e29b-41d4-a716-446655440400', 'active', '{"amount": 38000000000, "currency": "XOF"}',
         'Villa moderne exceptionnelle de 5 chambres avec piscine et jardin dans le quartier résidentiel des Almadies. Finitions haut de gamme, sécurité 24h/24.',
         7.5000, '550e8400-e29b-41d4-a716-446655440305', 'Ibrahima Ndiaye', '+221771234568', 'ibrahima.ndiaye@maagi-demo.com',
         '["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]', '09:00', '18:00',
         '["website", "social_media", "print_ads"]', 45, 12),
        
        -- Villa Saly for sale
        ('660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '550e8400-e29b-41d4-a716-446655440404', 'active', '{"amount": 22000000000, "currency": "XOF"}',
         'Villa de vacances avec accès direct à la plage. Parfaite pour résidence secondaire ou investissement locatif saisonnier.',
         6.0000, '550e8400-e29b-41d4-a716-446655440306', 'Awa Cisse', '+221771234572', 'awa.cisse@maagi-demo.com',
         '["Friday", "Saturday", "Sunday"]', '10:00', '17:00',
         '["website", "tourism_boards"]', 28, 8),
         
        -- Terrain Sangalkam for sale
        ('660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '550e8400-e29b-41d4-a716-446655440405', 'active', '{"amount": 4500000000, "currency": "XOF"}',
         'Terrain viabilisé avec titre foncier. Idéal pour construction résidentielle dans la nouvelle ville de Sangalkam.',
         5.0000, '550e8400-e29b-41d4-a716-446655440305', 'Ibrahima Ndiaye', '+221771234568', 'ibrahima.ndiaye@maagi-demo.com',
         '["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]', '08:00', '17:00',
         '["website", "real_estate_portals"]', 15, 5);

        -- Insert rental listings
        INSERT INTO property.rental_listings (
            id, created_by, updated_by, tenant_id, property_id,
            status, monthly_rent, description, security_deposit,
            min_lease_term, max_lease_term, utilities_included,
            listed_by, contact_name, contact_phone, contact_email,
            viewing_days, viewing_start_time, viewing_end_time,
            marketing_channels, view_count, inquiry_count
        ) VALUES 
        -- Studio Mermoz for rent
        ('660e8400-e29b-41d4-a716-446655440101', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '550e8400-e29b-41d4-a716-446655440403', 'active', '{"amount": 18000000, "currency": "XOF"}',
         'Studio moderne entièrement meublé et équipé. Internet fibre inclus. Quartier calme et sécurisé.',
         '{"amount": 36000000, "currency": "XOF"}', 6, 12, '["internet", "water"]',
         '550e8400-e29b-41d4-a716-446655440306', 'Awa Cisse', '+221771234572', 'awa.cisse@maagi-demo.com',
         '["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]', '10:00', '18:00',
         '["website", "social_media"]', 32, 14);

        -- Insert sample viewings
        INSERT INTO property.property_viewings (
            id, created_by, updated_by, tenant_id, listing_id, viewer_id,
            scheduled_at, viewer_name, viewer_phone, viewer_email,
            status, viewing_type, group_size, special_requests
        ) VALUES 
        -- Viewing for Villa Almadies
        ('670e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440303',
         NOW() + INTERVAL '2 days' + INTERVAL '10 hours', 'Fatou Sall', '+221771234570', 'fatou.sall@example.com',
         'confirmed', 'in_person', 2, 'Interested in the pool and garden areas'),
         
        -- Viewing for Studio Mermoz
        ('670e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '660e8400-e29b-41d4-a716-446655440101', '550e8400-e29b-41d4-a716-446655440304',
         NOW() + INTERVAL '1 day' + INTERVAL '14 hours', 'Ousmane Ba', '+221771234571', 'ousmane.ba@example.com',
         'scheduled', 'in_person', 1, 'Need to see the internet connection setup'),
         
        -- Completed viewing for Villa Saly
        ('670e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         '660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440302',
         NOW() - INTERVAL '3 days' + INTERVAL '15 hours', 'Amadou Diop', '+221771234569', 'amadou.diop@example.com',
         'completed', 'in_person', 3, 'Family viewing for vacation home');

        UPDATE property_viewings SET 
            completed_at = NOW() - INTERVAL '3 days' + INTERVAL '15 hours 5 minutes',
            rating = 4,
            feedback = 'Beautiful property with great beach access. Very interested!'
        WHERE id = '670e8400-e29b-41d4-a716-446655440003';

        RAISE NOTICE 'Sample listings created:';
        RAISE NOTICE '  - 3 sales listings (Villa Almadies 380M, Villa Saly 220M, Terrain 45M XOF)';
        RAISE NOTICE '  - 1 rental listing (Studio Mermoz 180K/month XOF)';
        RAISE NOTICE '  - 3 property viewings (1 confirmed, 1 scheduled, 1 completed)';
    ELSE
        RAISE NOTICE 'Listing data already exists, skipping seed...';
    END IF;
END $$;

\echo 'Listing data seeding completed!';
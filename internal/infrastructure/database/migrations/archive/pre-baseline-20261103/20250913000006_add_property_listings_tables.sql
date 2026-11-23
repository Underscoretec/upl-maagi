-- Migration: Add property listings tables
-- Purpose: Create sales_listings and rental_listings tables for property listing management
-- Date: 2025-09-13

-- +goose Up
-- +goose StatementBegin

-- Sales listings table
CREATE TABLE IF NOT EXISTS property.sales_listings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    listing_type VARCHAR(20) NOT NULL DEFAULT 'sale',
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    price JSONB NOT NULL,
    description TEXT,
    is_exclusive BOOLEAN DEFAULT false,
    
    -- Listing Management
    listed_by UUID NOT NULL,
    listed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Sales Information
    commission_rate DECIMAL(5,2) DEFAULT 0.00,
    minimum_offer JSONB,
    
    -- Contact Information (embedded)
    contact_name VARCHAR(255),
    contact_phone VARCHAR(20),
    contact_phone_country_code VARCHAR(10),
    contact_phone_validated BOOLEAN DEFAULT false,
    contact_email VARCHAR(255),
    contact_email_validated BOOLEAN DEFAULT false,
    contact_whatsapp VARCHAR(20),
    preferred_contact VARCHAR(20),
    
    -- Viewing Rules (embedded)
    viewing_days VARCHAR(255),
    viewing_start_time VARCHAR(10),
    viewing_end_time VARCHAR(10),
    notice_required INTEGER DEFAULT 24,
    max_group_size INTEGER DEFAULT 5,
    requires_approval BOOLEAN DEFAULT false,
    special_notes TEXT,
    
    -- Marketing
    marketing_channels JSONB DEFAULT '[]',
    featured_until TIMESTAMP WITH TIME ZONE,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    viewing_count INTEGER DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- +goose StatementEnd

-- +goose StatementBegin

-- Rental listings table
CREATE TABLE IF NOT EXISTS property.rental_listings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    listing_type VARCHAR(20) NOT NULL DEFAULT 'rental',
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    monthly_rent JSONB NOT NULL,
    description TEXT,
    
    -- Rental Terms
    min_lease_term INTEGER DEFAULT 12,
    max_lease_term INTEGER DEFAULT 12,
    security_deposit JSONB NOT NULL,
    utilities_included JSONB DEFAULT '[]',
    pets_allowed BOOLEAN DEFAULT false,
    smoking_allowed BOOLEAN DEFAULT false,
    
    -- Listing Management
    listed_by UUID NOT NULL,
    listed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Contact Information (embedded)
    contact_name VARCHAR(255),
    contact_phone VARCHAR(20),
    contact_phone_country_code VARCHAR(10),
    contact_phone_validated BOOLEAN DEFAULT false,
    contact_email VARCHAR(255),
    contact_email_validated BOOLEAN DEFAULT false,
    contact_whatsapp VARCHAR(20),
    preferred_contact VARCHAR(20),
    
    -- Viewing Rules (embedded)
    viewing_days VARCHAR(255),
    viewing_start_time VARCHAR(10),
    viewing_end_time VARCHAR(10),
    notice_required INTEGER DEFAULT 24,
    max_group_size INTEGER DEFAULT 5,
    requires_approval BOOLEAN DEFAULT false,
    special_notes TEXT,
    
    -- Marketing
    marketing_channels JSONB DEFAULT '[]',
    featured_until TIMESTAMP WITH TIME ZONE,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    viewing_count INTEGER DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- +goose StatementEnd

-- +goose StatementBegin

-- Sales offers table
CREATE TABLE IF NOT EXISTS property.sales_offers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    listing_id UUID NOT NULL,
    buyer_id UUID NOT NULL,
    offer_amount JSONB NOT NULL,
    offer_date TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expiry_date TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    conditions JSONB DEFAULT '{}',
    message TEXT,
    
    -- Financing
    cash_offer BOOLEAN DEFAULT false,
    financing_type VARCHAR(50),
    down_payment JSONB,
    
    -- Response
    response_date TIMESTAMP WITH TIME ZONE,
    response_message TEXT,
    counter_offer JSONB,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- +goose StatementEnd

-- +goose StatementBegin

-- Rental applications table
CREATE TABLE IF NOT EXISTS property.rental_applications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    listing_id UUID NOT NULL,
    applicant_id UUID NOT NULL,
    application_date TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'pending',
    
    -- Personal Information (embedded)
    applicant_full_name VARCHAR(255) NOT NULL,
    applicant_dob DATE NOT NULL,
    applicant_id_number VARCHAR(50),
    applicant_phone VARCHAR(20),
    applicant_phone_country_code VARCHAR(10),
    applicant_phone_validated BOOLEAN DEFAULT false,
    applicant_email VARCHAR(255),
    applicant_email_validated BOOLEAN DEFAULT false,
    current_address JSONB,
    
    -- Emergency Contact (embedded)
    emergency_contact_name VARCHAR(255),
    emergency_contact_relationship VARCHAR(100),
    emergency_phone VARCHAR(20),
    emergency_phone_country_code VARCHAR(10),
    emergency_phone_validated BOOLEAN DEFAULT false,
    
    -- Financial Information
    monthly_income JSONB NOT NULL,
    
    -- Employment Information (embedded)
    is_employed BOOLEAN DEFAULT true,
    employer_name VARCHAR(255),
    job_title VARCHAR(255),
    employment_type VARCHAR(50),
    employment_start_date DATE,
    work_phone VARCHAR(20),
    work_address TEXT,
    
    -- References and History
    personal_references JSONB DEFAULT '[]',
    previous_rentals JSONB DEFAULT '[]',
    
    -- Application Details
    move_in_date DATE NOT NULL,
    lease_term INTEGER NOT NULL,
    additional_info TEXT,
    
    -- Processing
    processed_by UUID,
    processed_at TIMESTAMP WITH TIME ZONE,
    processing_notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- +goose StatementEnd

-- +goose StatementBegin

-- Property viewings table
CREATE TABLE IF NOT EXISTS property.property_viewings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    listing_id UUID NOT NULL,
    viewer_id UUID NOT NULL,
    scheduled_at TIMESTAMP WITH TIME ZONE NOT NULL,
    duration INTEGER DEFAULT 60, -- minutes
    status VARCHAR(20) DEFAULT 'scheduled',
    viewing_type VARCHAR(20) DEFAULT 'in_person',
    
    -- Contact Information
    viewer_name VARCHAR(255) NOT NULL,
    viewer_phone VARCHAR(20),
    viewer_phone_country_code VARCHAR(10),
    viewer_phone_validated BOOLEAN DEFAULT false,
    viewer_email VARCHAR(255),
    viewer_email_validated BOOLEAN DEFAULT false,
    group_size INTEGER DEFAULT 1,
    
    -- Scheduling
    requested_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    confirmed_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    cancellation_reason TEXT,
    
    -- Notes
    special_requests TEXT,
    viewing_notes TEXT,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    feedback TEXT,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- +goose StatementEnd

-- +goose StatementBegin

-- Add foreign key constraints with existence checks for sales_listings
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'tenant' AND table_name = 'tenants'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'sales_listings' 
        AND constraint_name = 'fk_sales_listings_tenant'
    ) THEN
        ALTER TABLE property.sales_listings
        ADD CONSTRAINT fk_sales_listings_tenant
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'property' AND table_name = 'properties'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'sales_listings' 
        AND constraint_name = 'fk_sales_listings_property'
    ) THEN
        ALTER TABLE property.sales_listings
        ADD CONSTRAINT fk_sales_listings_property
        FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'user_management' AND table_name = 'users'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'sales_listings' 
        AND constraint_name = 'fk_sales_listings_listed_by'
    ) THEN
        ALTER TABLE property.sales_listings
        ADD CONSTRAINT fk_sales_listings_listed_by
        FOREIGN KEY (listed_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'user_management' AND table_name = 'users'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'sales_listings' 
        AND constraint_name = 'fk_sales_listings_created_by'
    ) THEN
        ALTER TABLE property.sales_listings
        ADD CONSTRAINT fk_sales_listings_created_by
        FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

-- Create indexes for sales_listings
CREATE INDEX IF NOT EXISTS idx_sales_listings_tenant_id ON property.sales_listings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_property_id ON property.sales_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_sales_listings_status ON property.sales_listings(status);
CREATE INDEX IF NOT EXISTS idx_sales_listings_listed_by ON property.sales_listings(listed_by);
CREATE INDEX IF NOT EXISTS idx_sales_listings_created_at ON property.sales_listings(created_at);
CREATE INDEX IF NOT EXISTS idx_sales_listings_featured ON property.sales_listings(featured_until) WHERE featured_until IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_sales_listings_active ON property.sales_listings(tenant_id, status) WHERE status = 'active';

-- +goose StatementEnd

-- +goose StatementBegin

-- Add foreign key constraints for rental_listings  
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'tenant' AND table_name = 'tenants'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'rental_listings' 
        AND constraint_name = 'fk_rental_listings_tenant'
    ) THEN
        ALTER TABLE property.rental_listings
        ADD CONSTRAINT fk_rental_listings_tenant
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'property' AND table_name = 'properties'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'rental_listings' 
        AND constraint_name = 'fk_rental_listings_property'
    ) THEN
        ALTER TABLE property.rental_listings
        ADD CONSTRAINT fk_rental_listings_property
        FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE CASCADE;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'user_management' AND table_name = 'users'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'rental_listings' 
        AND constraint_name = 'fk_rental_listings_listed_by'
    ) THEN
        ALTER TABLE property.rental_listings
        ADD CONSTRAINT fk_rental_listings_listed_by
        FOREIGN KEY (listed_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'user_management' AND table_name = 'users'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints 
        WHERE constraint_schema = 'property' 
        AND table_name = 'rental_listings' 
        AND constraint_name = 'fk_rental_listings_created_by'
    ) THEN
        ALTER TABLE property.rental_listings
        ADD CONSTRAINT fk_rental_listings_created_by
        FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose StatementBegin

-- Create indexes for rental_listings
CREATE INDEX IF NOT EXISTS idx_rental_listings_tenant_id ON property.rental_listings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_rental_listings_property_id ON property.rental_listings(property_id);
CREATE INDEX IF NOT EXISTS idx_rental_listings_status ON property.rental_listings(status);
CREATE INDEX IF NOT EXISTS idx_rental_listings_listed_by ON property.rental_listings(listed_by);
CREATE INDEX IF NOT EXISTS idx_rental_listings_created_at ON property.rental_listings(created_at);
CREATE INDEX IF NOT EXISTS idx_rental_listings_featured ON property.rental_listings(featured_until) WHERE featured_until IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_rental_listings_active ON property.rental_listings(tenant_id, status) WHERE status = 'active';

-- +goose StatementEnd

-- +goose StatementBegin

-- Add comments
COMMENT ON TABLE property.sales_listings IS 'Property listings for sale with comprehensive management features';
COMMENT ON TABLE property.rental_listings IS 'Property listings for rent with comprehensive management features';
COMMENT ON TABLE property.sales_offers IS 'Offers made on properties listed for sale';
COMMENT ON TABLE property.rental_applications IS 'Applications for rental properties with complete applicant information';
COMMENT ON TABLE property.property_viewings IS 'Scheduled viewings for both sales and rental properties';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS property.property_viewings;
DROP TABLE IF EXISTS property.rental_applications;
DROP TABLE IF EXISTS property.sales_offers;
DROP TABLE IF EXISTS property.rental_listings;
DROP TABLE IF EXISTS property.sales_listings;
-- +goose StatementEnd
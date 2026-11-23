-- +goose Up
-- +goose StatementBegin
-- Create property schema tables

-- Properties main table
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
    
    -- GPS Coordinates (matches original seed data)
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Physical Characteristics (embedded)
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
    
    -- Utilities (matches original seed data)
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
    
    -- Legal Information (embedded)
    legal_title_deed_number VARCHAR(255),
    legal_cadastral_reference VARCHAR(255),
    legal_registration_date DATE,
    legal_tax_id VARCHAR(255),
    legal_encumbrances JSONB,
    
    -- Status Management
    created_by UUID NOT NULL,
    updated_by UUID,
    last_inspection_at TIMESTAMP WITH TIME ZONE,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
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

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS property.property_images;
DROP TABLE IF EXISTS property.property_documents;
DROP TABLE IF EXISTS property.properties;
-- +goose StatementEnd
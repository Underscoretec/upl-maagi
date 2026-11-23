-- +goose Up
-- +goose StatementBegin
-- Migration: Owner Portal Enhancements
-- Purpose: Add tables for tenant payment tracking, legal documents, communication, and activity timeline
-- Date: 2025-10-22

-- Tenant Payment Status View (Privacy-Protected)
-- This table provides owners with tenant payment information while protecting tenant privacy
CREATE TABLE owner.tenant_payment_status (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES property.properties(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES rental.renter_profiles(id) ON DELETE CASCADE,

    -- Limited Tenant Information (Display Only - Privacy Protected)
    tenant_display_name VARCHAR(100) NOT NULL,  -- "Tenant A" or "John D." (first name + initial)
    unit_number VARCHAR(20),

    -- Lease Information
    lease_start_date DATE NOT NULL,
    lease_end_date DATE NOT NULL,
    monthly_rent_amount NUMERIC(15,2) NOT NULL,
    monthly_rent_currency VARCHAR(3) DEFAULT 'XOF',

    -- Payment Status
    month_year DATE NOT NULL,
    payment_status VARCHAR(20) NOT NULL CHECK (payment_status IN ('paid', 'pending', 'overdue')),
    payment_date TIMESTAMP,
    days_overdue INT DEFAULT 0,

    -- Metadata
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraints
    UNIQUE(owner_id, tenant_id, month_year)
);

-- Legal Documents Repository
-- Stores legal and contractual documents accessible to property owners
CREATE TABLE owner.legal_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID REFERENCES property.properties(id) ON DELETE SET NULL,

    -- Document Information
    document_type VARCHAR(50) NOT NULL CHECK (document_type IN ('agreement', 'lease', 'court_deed', 'ruling', 'tax', 'inspection', 'other')),
    document_title VARCHAR(255) NOT NULL,
    document_description TEXT,

    -- File Information
    file_url TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    file_hash VARCHAR(64),  -- For integrity verification

    -- Metadata
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    uploaded_by UUID REFERENCES user_management.users(id) ON DELETE SET NULL,
    metadata JSONB DEFAULT '{}',
    tags JSONB DEFAULT '[]',

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Owner-Agency Communication
-- Tracks messages between property owners and agency managers
CREATE TABLE owner.owner_messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,

    -- Message Information
    sender_type VARCHAR(20) NOT NULL CHECK (sender_type IN ('owner', 'agency')),
    sender_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    recipient_type VARCHAR(20) NOT NULL CHECK (recipient_type IN ('owner', 'agency')),
    recipient_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,

    -- Message Content
    topic VARCHAR(100),
    message_text TEXT NOT NULL,

    -- Delivery Information
    delivery_method VARCHAR(20) CHECK (delivery_method IN ('email', 'whatsapp', 'sms', 'internal')),
    delivery_status VARCHAR(20) DEFAULT 'sent' CHECK (delivery_status IN ('sent', 'delivered', 'read', 'failed')),

    -- Attachments
    attachments JSONB DEFAULT '[]',

    -- References
    related_property_id UUID REFERENCES property.properties(id) ON DELETE SET NULL,
    related_tenant_id UUID REFERENCES rental.renter_profiles(id) ON DELETE SET NULL,
    parent_message_id UUID REFERENCES owner.owner_messages(id) ON DELETE SET NULL,  -- For threading

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    read_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE
);

-- Owner Activity Timeline
-- Tracks all significant events and activities for property owners
CREATE TABLE owner.owner_activities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,

    -- Activity Information
    activity_type VARCHAR(50) NOT NULL,
    activity_description TEXT NOT NULL,
    activity_title VARCHAR(255),

    -- Related Entities
    related_entity_type VARCHAR(50),  -- 'property', 'tenant', 'statement', 'tax', 'maintenance', 'document', 'message'
    related_entity_id UUID,
    related_property_id UUID REFERENCES property.properties(id) ON DELETE SET NULL,

    -- Activity Metadata
    metadata JSONB DEFAULT '{}',
    severity VARCHAR(20) DEFAULT 'info' CHECK (severity IN ('info', 'warning', 'error', 'success')),

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID REFERENCES user_management.users(id) ON DELETE SET NULL
);

-- Create Indexes for Performance

-- Tenant Payment Status Indexes
CREATE INDEX idx_tenant_payment_owner ON owner.tenant_payment_status(owner_id);
CREATE INDEX idx_tenant_payment_property ON owner.tenant_payment_status(property_id);
CREATE INDEX idx_tenant_payment_status_filter ON owner.tenant_payment_status(owner_id, payment_status);
CREATE INDEX idx_tenant_payment_month ON owner.tenant_payment_status(month_year DESC);

-- Legal Documents Indexes
CREATE INDEX idx_legal_docs_owner ON owner.legal_documents(owner_id);
CREATE INDEX idx_legal_docs_property ON owner.legal_documents(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_legal_docs_type ON owner.legal_documents(document_type);
CREATE INDEX idx_legal_docs_uploaded ON owner.legal_documents(uploaded_at DESC);
CREATE INDEX idx_legal_docs_search ON owner.legal_documents USING gin(to_tsvector('english', document_title || ' ' || COALESCE(document_description, '')));

-- Owner Messages Indexes
CREATE INDEX idx_messages_owner ON owner.owner_messages(owner_id);
CREATE INDEX idx_messages_sender ON owner.owner_messages(sender_id);
CREATE INDEX idx_messages_recipient ON owner.owner_messages(recipient_id);
CREATE INDEX idx_messages_created ON owner.owner_messages(created_at DESC);
CREATE INDEX idx_messages_thread ON owner.owner_messages(parent_message_id) WHERE parent_message_id IS NOT NULL;
CREATE INDEX idx_messages_unread ON owner.owner_messages(recipient_id, read_at) WHERE read_at IS NULL;

-- Owner Activities Indexes
CREATE INDEX idx_activities_owner ON owner.owner_activities(owner_id);
CREATE INDEX idx_activities_date ON owner.owner_activities(created_at DESC);
CREATE INDEX idx_activities_type ON owner.owner_activities(activity_type);
CREATE INDEX idx_activities_property ON owner.owner_activities(related_property_id) WHERE related_property_id IS NOT NULL;
CREATE INDEX idx_activities_severity ON owner.owner_activities(owner_id, severity) WHERE severity IN ('warning', 'error');

-- Add Comments for Documentation
COMMENT ON TABLE owner.tenant_payment_status IS 'Privacy-protected view of tenant payment status for property owners';
COMMENT ON COLUMN owner.tenant_payment_status.tenant_display_name IS 'Sanitized tenant name for privacy (e.g., "John D." or "Tenant A")';
COMMENT ON COLUMN owner.tenant_payment_status.days_overdue IS 'Number of days payment is overdue (0 if on time)';

COMMENT ON TABLE owner.legal_documents IS 'Repository of legal and contractual documents accessible to property owners';
COMMENT ON COLUMN owner.legal_documents.file_hash IS 'SHA-256 hash for file integrity verification';

COMMENT ON TABLE owner.owner_messages IS 'Communication thread between property owners and agency managers';
COMMENT ON COLUMN owner.owner_messages.parent_message_id IS 'References parent message for threading conversations';

COMMENT ON TABLE owner.owner_activities IS 'Activity timeline showing all significant events for property owners';
COMMENT ON COLUMN owner.owner_activities.severity IS 'Activity severity level for UI highlighting';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop tables in reverse order to handle dependencies
DROP TABLE IF EXISTS owner.owner_activities CASCADE;
DROP TABLE IF EXISTS owner.owner_messages CASCADE;
DROP TABLE IF EXISTS owner.legal_documents CASCADE;
DROP TABLE IF EXISTS owner.tenant_payment_status CASCADE;
-- +goose StatementEnd

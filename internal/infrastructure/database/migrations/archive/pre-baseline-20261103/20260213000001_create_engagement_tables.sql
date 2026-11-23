-- +goose Up
-- +goose StatementBegin

-- Migration: Create engagement schema and tables
-- Purpose: Introduce the Engagement aggregate - a first-class DDD entity that formally
--          represents the relationship between an agency, a property, and a specific
--          service type (rental, sales, tax).
-- Date: 2026-02-13

-- Create the engagement schema
CREATE SCHEMA IF NOT EXISTS engagement;

-- Engagements table
CREATE TABLE engagement.engagements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    engagement_type VARCHAR(20) NOT NULL CHECK (engagement_type IN ('rental', 'sales', 'tax')),
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'paused', 'closed')),
    start_date DATE,
    end_date DATE,
    commission_rate DECIMAL(5,2),
    metadata JSONB DEFAULT '{}',
    notes TEXT,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1
);

-- Indexes
CREATE INDEX idx_engagements_tenant_id ON engagement.engagements(tenant_id);
CREATE INDEX idx_engagements_property_id ON engagement.engagements(property_id);
CREATE INDEX idx_engagements_owner_id ON engagement.engagements(owner_id);
CREATE INDEX idx_engagements_type_status ON engagement.engagements(engagement_type, status);

-- Unique constraint: only one active engagement per type per property per tenant
CREATE UNIQUE INDEX idx_engagements_unique_active
    ON engagement.engagements(tenant_id, property_id, engagement_type)
    WHERE status = 'active';

-- Schema permissions (grant to CURRENT_USER and maagi_app role)
GRANT USAGE ON SCHEMA engagement TO CURRENT_USER;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA engagement TO CURRENT_USER;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA engagement TO maagi_app';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA engagement GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA engagement GRANT USAGE, SELECT ON SEQUENCES TO maagi_app';
    END IF;
END $$;

-- Foreign keys (conditional to avoid failures if referenced tables don't exist yet)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables
               WHERE table_schema = 'property'
               AND table_name = 'properties') THEN
        ALTER TABLE engagement.engagements
        ADD CONSTRAINT fk_engagements_property
        FOREIGN KEY (property_id)
        REFERENCES property.properties(id)
        ON DELETE RESTRICT;
    END IF;
END $$;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables
               WHERE table_schema = 'owner'
               AND table_name = 'owners') THEN
        ALTER TABLE engagement.engagements
        ADD CONSTRAINT fk_engagements_owner
        FOREIGN KEY (owner_id)
        REFERENCES owner.owners(id)
        ON DELETE RESTRICT;
    END IF;
END $$;

-- Row-level security
ALTER TABLE engagement.engagements ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON engagement.engagements
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Comments
COMMENT ON TABLE engagement.engagements IS 'Represents the formal relationship between an agency, property, and service type';
COMMENT ON COLUMN engagement.engagements.engagement_type IS 'Type of management: rental, sales, or tax';
COMMENT ON COLUMN engagement.engagements.status IS 'Lifecycle status: draft, active, paused, closed';
COMMENT ON COLUMN engagement.engagements.commission_rate IS 'Engagement-specific commission rate (percentage)';
COMMENT ON COLUMN engagement.engagements.metadata IS 'Type-specific configuration fields (JSONB)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS engagement.engagements CASCADE;
DROP SCHEMA IF EXISTS engagement CASCADE;
-- +goose StatementEnd

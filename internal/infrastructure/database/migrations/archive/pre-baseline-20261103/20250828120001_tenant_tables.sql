-- +goose Up
-- +goose StatementBegin
-- Create tenant schema tables
-- This demonstrates how GORM models are converted to SQL

-- Organizations table (tenant.organizations)
CREATE TABLE tenant.organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    settings JSONB DEFAULT '{}',
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID
);

-- Tenant settings table 
CREATE TABLE tenant.tenant_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    setting_key VARCHAR(255) NOT NULL,
    setting_value JSONB,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(tenant_id, setting_key)
);

-- Create indexes for performance
CREATE INDEX idx_organizations_tenant_id ON tenant.organizations(tenant_id);
CREATE INDEX idx_organizations_slug ON tenant.organizations(slug);
CREATE INDEX idx_organizations_status ON tenant.organizations(status);
CREATE INDEX idx_organizations_created_at ON tenant.organizations(created_at);

CREATE INDEX idx_tenant_settings_tenant_id ON tenant.tenant_settings(tenant_id);
CREATE INDEX idx_tenant_settings_key ON tenant.tenant_settings(setting_key);

-- Add row level security (optional, for multi-tenancy)
ALTER TABLE tenant.organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.tenant_settings ENABLE ROW LEVEL SECURITY;

-- Create policies (example - adjust based on your auth strategy)
CREATE POLICY tenant_isolation_organizations ON tenant.organizations
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_settings ON tenant.tenant_settings
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop policies first
DROP POLICY IF EXISTS tenant_isolation_settings ON tenant.tenant_settings;
DROP POLICY IF EXISTS tenant_isolation_organizations ON tenant.organizations;

-- Drop tables
DROP TABLE IF EXISTS tenant.tenant_settings;
DROP TABLE IF EXISTS tenant.organizations;
-- +goose StatementEnd
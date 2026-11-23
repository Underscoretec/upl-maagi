-- Create tenant schema if not exists
CREATE SCHEMA IF NOT EXISTS tenant;

-- Create tenant status enum type
DO $$ BEGIN
    CREATE TYPE tenant.tenant_status AS ENUM ('active', 'suspended', 'inactive', 'onboarding', 'trial');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create onboarding stage enum type
DO $$ BEGIN
    CREATE TYPE tenant.onboarding_stage AS ENUM ('company_info', 'admin_user', 'payment', 'configuration', 'completed');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create agency type enum
DO $$ BEGIN
    CREATE TYPE tenant.agency_type AS ENUM ('independent_agency', 'franchise', 'network', 'brokerage');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create tenants table in tenant schema
CREATE TABLE IF NOT EXISTS tenant.tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,  -- Self-reference for multi-tenant tracking
    version BIGINT DEFAULT 0,
    
    -- Core tenant fields
    name VARCHAR(255) NOT NULL,
    domain VARCHAR(100) UNIQUE NOT NULL,
    agency_type tenant.agency_type DEFAULT 'independent_agency',
    admin_user_id UUID,
    status tenant.tenant_status DEFAULT 'active',
    
    -- JSONB fields for complex data
    subscription JSONB,
    onboarding_state JSONB,
    settings JSONB,
    company_info JSONB,
    billing_info JSONB,
    payment_methods JSONB DEFAULT '[]'::jsonb,
    localization JSONB,
    branding JSONB,
    integrations JSONB DEFAULT '[]'::jsonb,
    
    -- Indexes
    CONSTRAINT uk_tenant_domain UNIQUE (domain)
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_name ON tenant.tenants(name);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_status ON tenant.tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_agency_type ON tenant.tenants(agency_type);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_admin_user ON tenant.tenants(admin_user_id);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_domain ON tenant.tenants(domain);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_created_at ON tenant.tenants(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_onboarding_stage ON tenant.tenants((onboarding_state->>'stage'));
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_subscription_status ON tenant.tenants((subscription->>'status'));
CREATE INDEX IF NOT EXISTS idx_tenant_tenants_subscription_plan ON tenant.tenants((subscription->>'plan_id'));

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION tenant.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS update_tenant_tenants_updated_at ON tenant.tenants;
CREATE TRIGGER update_tenant_tenants_updated_at 
    BEFORE UPDATE ON tenant.tenants 
    FOR EACH ROW 
    EXECUTE FUNCTION tenant.update_updated_at_column();

-- Grant permissions to the application user
GRANT USAGE ON SCHEMA tenant TO maggi_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA tenant TO maggi_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA tenant TO maggi_user;

-- Comment on table and important columns
COMMENT ON TABLE tenant.tenants IS 'Multi-tenant organizations (agencies) in the system';
COMMENT ON COLUMN tenant.tenants.domain IS 'Unique subdomain or custom domain for the tenant';
COMMENT ON COLUMN tenant.tenants.subscription IS 'Subscription plan and billing information';
COMMENT ON COLUMN tenant.tenants.onboarding_state IS 'Current state of the onboarding process';
COMMENT ON COLUMN tenant.tenants.settings IS 'Tenant-specific configuration and preferences';
COMMENT ON COLUMN tenant.tenants.company_info IS 'Company details including legal name, address, registration numbers';
COMMENT ON COLUMN tenant.tenants.billing_info IS 'Billing address and payment method information';
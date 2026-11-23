-- +goose Up
-- +goose StatementBegin
-- Migration: Add missing columns to organizations table for tenant management
-- Purpose: Align database schema with Go domain model for full tenant functionality
-- Date: 2025-09-28

-- Add agency_type column
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS agency_type VARCHAR(50) DEFAULT 'independent_agency';

-- Add admin_user_id column
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS admin_user_id UUID;

-- Add JSONB columns for complex data
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS subscription JSONB DEFAULT '{}'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS onboarding_state JSONB DEFAULT '{}'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS company_info JSONB DEFAULT '{}'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS billing_info JSONB DEFAULT '{}'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS payment_methods JSONB DEFAULT '[]'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS localization JSONB DEFAULT '{}'::jsonb;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS branding JSONB;

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS integrations JSONB DEFAULT '[]'::jsonb;

-- Add check constraint for agency_type
ALTER TABLE tenant.organizations
ADD CONSTRAINT organizations_agency_type_check
CHECK (agency_type IN ('independent_agency', 'franchise', 'network', 'brokerage'));

-- Add index for admin_user_id
CREATE INDEX IF NOT EXISTS idx_organizations_admin_user_id
ON tenant.organizations(admin_user_id);

-- Add comments for new columns
COMMENT ON COLUMN tenant.organizations.agency_type IS 'Type of real estate agency (independent_agency, franchise, network, brokerage)';
COMMENT ON COLUMN tenant.organizations.admin_user_id IS 'Reference to the primary admin user for this tenant';
COMMENT ON COLUMN tenant.organizations.subscription IS 'Tenant subscription plan and billing information';
COMMENT ON COLUMN tenant.organizations.onboarding_state IS 'Current onboarding progress and state';
COMMENT ON COLUMN tenant.organizations.company_info IS 'Legal company information and details';
COMMENT ON COLUMN tenant.organizations.billing_info IS 'Billing address and payment information';
COMMENT ON COLUMN tenant.organizations.payment_methods IS 'Available payment methods for the tenant';
COMMENT ON COLUMN tenant.organizations.localization IS 'Language, timezone, and localization preferences';
COMMENT ON COLUMN tenant.organizations.branding IS 'Custom branding configuration (optional)';
COMMENT ON COLUMN tenant.organizations.integrations IS 'External service integrations configuration';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop indexes first
DROP INDEX IF EXISTS tenant.idx_organizations_admin_user_id;

-- Drop constraints
ALTER TABLE tenant.organizations
DROP CONSTRAINT IF EXISTS organizations_agency_type_check;

-- Drop columns
ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS agency_type;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS admin_user_id;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS subscription;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS onboarding_state;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS company_info;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS billing_info;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS payment_methods;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS localization;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS branding;

ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS integrations;
-- +goose StatementEnd
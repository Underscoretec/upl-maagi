-- Migration: Insert System Tenant
-- Purpose: Create the system-level tenant for system administrators to manage all agency tenants
-- Date: 2025-09-30

-- +goose Up
-- Insert the system tenant with well-known UUID
INSERT INTO tenant.organizations (
    id,
    tenant_id,
    name,
    slug,
    description,
    status,
    tenant_type,
    is_system_tenant,
    cross_tenant_access_enabled,
    domain,
    agency_type,
    onboarding_state,
    settings,
    company_info,
    localization,
    created_at,
    updated_at
) VALUES (
    '00000000-0000-0000-0000-000000000001'::uuid,
    '00000000-0000-0000-0000-000000000001'::uuid,
    'MAAGI System Administration',
    'maagi-system',
    'System-level tenant for administrative operations and cross-tenant management',
    'active',
    'system',
    true,
    true,
    'system.maagi.com',
    'independent_agency',
    '{}'::jsonb,
    '{}'::jsonb,
    '{}'::jsonb,
    '{}'::jsonb,
    NOW(),
    NOW()
)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    tenant_type = EXCLUDED.tenant_type,
    is_system_tenant = EXCLUDED.is_system_tenant,
    cross_tenant_access_enabled = EXCLUDED.cross_tenant_access_enabled,
    updated_at = NOW();

-- Create a system admin department for the system tenant
INSERT INTO user_management.departments (
    id,
    tenant_id,
    name,
    slug,
    description,
    settings,
    created_at,
    updated_at
) VALUES (
    '00000000-0000-0000-0000-000000000001'::uuid,
    '00000000-0000-0000-0000-000000000001'::uuid,
    'System Administration',
    'system-admin',
    'Core system administration department',
    '{}'::jsonb,
    NOW(),
    NOW()
)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    updated_at = NOW();

-- Add comment for documentation
COMMENT ON TABLE tenant.organizations IS 'Stores tenant/organization data. ID 00000000-0000-0000-0000-000000000001 is reserved for system tenant';

-- Add audit and tenant columns to permissions table (required by system admin migration)
ALTER TABLE user_management.permissions
ADD COLUMN IF NOT EXISTS tenant_id UUID;

ALTER TABLE user_management.permissions
ADD COLUMN IF NOT EXISTS created_by UUID;

ALTER TABLE user_management.permissions
ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Add index for tenant_id
CREATE INDEX IF NOT EXISTS idx_permissions_tenant_id
ON user_management.permissions(tenant_id);

-- Add comments
COMMENT ON COLUMN user_management.permissions.tenant_id IS 'Tenant ID for multi-tenancy support';
COMMENT ON COLUMN user_management.permissions.created_by IS 'User ID who created this permission';
COMMENT ON COLUMN user_management.permissions.updated_by IS 'User ID who last updated this permission';

-- +goose Down
-- Remove system department
DELETE FROM user_management.departments WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;

-- Remove system tenant
DELETE FROM tenant.organizations WHERE id = '00000000-0000-0000-0000-000000000001'::uuid;


-- Migration: Add System Tenant Support
-- Purpose: Enable hierarchical tenant architecture with system tenant for cross-tenant operations
-- Date: 2025-09-30
-- Phase: 2.1 - System Tenant Architecture

-- +goose Up
-- Add tenant type classification to organizations table
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS tenant_type VARCHAR(20) DEFAULT 'agency'
    CHECK (tenant_type IN ('system', 'agency', 'service')),
ADD COLUMN IF NOT EXISTS is_system_tenant BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS cross_tenant_access_enabled BOOLEAN DEFAULT false;

-- Add comment for clarity
COMMENT ON COLUMN tenant.organizations.tenant_type IS
    'Type of tenant: system (MAAGI platform), agency (customer), service (internal)';
COMMENT ON COLUMN tenant.organizations.is_system_tenant IS
    'True if this is the system tenant that manages the platform';
COMMENT ON COLUMN tenant.organizations.cross_tenant_access_enabled IS
    'True if users from this tenant can access other tenants (system tenant only)';

-- Create index for efficient tenant type queries
CREATE INDEX IF NOT EXISTS idx_organizations_tenant_type
    ON tenant.organizations(tenant_type, is_system_tenant);

-- Create the system tenant (using well-known UUID)
-- Note: organizations table has tenant_id column but system tenant is self-referential
INSERT INTO tenant.organizations (
    id,
    tenant_id,
    name,
    slug,
    tenant_type,
    is_system_tenant,
    cross_tenant_access_enabled,
    status,
    created_at,
    updated_at
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000001', -- Self-referential tenant_id
    'MAAGI System Administration',
    'maagi-system',
    'system',
    true,
    true,
    'active',
    NOW(),
    NOW()
) ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    tenant_type = EXCLUDED.tenant_type,
    is_system_tenant = EXCLUDED.is_system_tenant,
    cross_tenant_access_enabled = EXCLUDED.cross_tenant_access_enabled,
    updated_at = NOW();

-- Create cross-tenant access control table
CREATE TABLE IF NOT EXISTS user_management.cross_tenant_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    source_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    target_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full_admin', 'read_only', 'support', 'audit')),
    permissions JSONB DEFAULT '[]'::jsonb,
    granted_by UUID NOT NULL REFERENCES user_management.users(id),
    granted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    revoked_at TIMESTAMP,
    revoked_by UUID REFERENCES user_management.users(id),
    is_active BOOLEAN DEFAULT true,
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- Prevent duplicate access grants
    UNIQUE(user_id, source_tenant_id, target_tenant_id, access_type),

    -- Prevent granting access from non-system tenants
    CONSTRAINT cross_tenant_source_must_be_system
        CHECK (source_tenant_id = '00000000-0000-0000-0000-000000000001'::uuid),

    -- Prevent self-access (system tenant accessing itself is implicit)
    CONSTRAINT cross_tenant_no_self_access
        CHECK (source_tenant_id != target_tenant_id)
);

-- Add indexes for efficient cross-tenant queries
CREATE INDEX IF NOT EXISTS idx_cross_tenant_user_source
    ON user_management.cross_tenant_access(user_id, source_tenant_id)
    WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_cross_tenant_user_target
    ON user_management.cross_tenant_access(user_id, target_tenant_id)
    WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_cross_tenant_active
    ON user_management.cross_tenant_access(is_active, expires_at)
    WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_cross_tenant_target_type
    ON user_management.cross_tenant_access(target_tenant_id, access_type)
    WHERE is_active = true;

-- Add comments for documentation
COMMENT ON TABLE user_management.cross_tenant_access IS
    'Cross-tenant access grants for system administrators to access agency tenants';
COMMENT ON COLUMN user_management.cross_tenant_access.access_type IS
    'Type of access: full_admin (all operations), read_only (view only), support (help desk), audit (compliance)';
COMMENT ON COLUMN user_management.cross_tenant_access.permissions IS
    'Optional fine-grained permissions as JSON array for granular access control';
COMMENT ON COLUMN user_management.cross_tenant_access.granted_by IS
    'System administrator who granted this access';

-- Create function to automatically revoke expired access
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION revoke_expired_cross_tenant_access()
RETURNS INTEGER AS $$
DECLARE
    revoked_count INTEGER;
BEGIN
    UPDATE user_management.cross_tenant_access
    SET
        is_active = false,
        revoked_at = NOW(),
        updated_at = NOW()
    WHERE
        is_active = true
        AND expires_at IS NOT NULL
        AND expires_at < NOW();

    GET DIAGNOSTICS revoked_count = ROW_COUNT;
    RETURN revoked_count;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

COMMENT ON FUNCTION revoke_expired_cross_tenant_access() IS
    'Automatically revokes cross-tenant access that has expired';

-- Create audit log table for cross-tenant operations
CREATE TABLE IF NOT EXISTS user_management.cross_tenant_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    access_id UUID NOT NULL REFERENCES user_management.cross_tenant_access(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    target_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(255),
    resource_id UUID,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    ip_address INET,
    user_agent TEXT,
    request_metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Index for audit log queries
CREATE INDEX IF NOT EXISTS idx_cross_tenant_audit_user_time
    ON user_management.cross_tenant_audit_log(user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_cross_tenant_audit_tenant_time
    ON user_management.cross_tenant_audit_log(target_tenant_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_cross_tenant_audit_access_time
    ON user_management.cross_tenant_audit_log(access_id, created_at DESC);

COMMENT ON TABLE user_management.cross_tenant_audit_log IS
    'Audit trail for all cross-tenant operations performed by system administrators';

-- +goose Down
-- Drop audit log table
DROP TABLE IF EXISTS user_management.cross_tenant_audit_log;

-- Drop function
DROP FUNCTION IF EXISTS revoke_expired_cross_tenant_access();

-- Drop cross-tenant access table
DROP TABLE IF EXISTS user_management.cross_tenant_access;

-- Drop index
DROP INDEX IF EXISTS tenant.idx_organizations_tenant_type;

-- Remove columns from organizations (if safe)
-- Note: We keep the system tenant record as it may be referenced
ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS cross_tenant_access_enabled,
DROP COLUMN IF EXISTS is_system_tenant,
DROP COLUMN IF EXISTS tenant_type;
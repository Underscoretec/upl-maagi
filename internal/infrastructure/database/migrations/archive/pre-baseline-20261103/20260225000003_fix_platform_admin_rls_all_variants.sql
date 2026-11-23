-- Migration: Support all platform admin role name variants in RLS policies
-- Purpose: The system uses platform_administrator, platform_admin, system_admin,
--          Platform Administrator, and System Admin interchangeably. RLS policies
--          must accept all variants for cross-tenant platform admin access.
--          Also grants platform admins UPDATE/DELETE on tenant.organizations
--          (previously only SELECT was allowed, blocking tenant deletion).
-- Date: 2026-02-21
-- Fixes: GET /api/v1/tenants/{id} returning 404 for system admin users
-- Fixes: DELETE /api/v1/tenants/{id} returning 500 "tenant not found"

-- +goose Up
-- +goose StatementBegin

-- Helper function to check if the current user role is a platform admin variant
-- This avoids repeating the IN (...) list in every policy definition
CREATE OR REPLACE FUNCTION tenant.is_platform_admin() RETURNS BOOLEAN AS $$
BEGIN
    RETURN LOWER(COALESCE(current_setting('app.current_user_role', true), '')) IN (
        'platform administrator',
        'platform_administrator',
        'platform_admin',
        'system admin',
        'system_admin',
        'system administrator',
        'system_administrator'
    );
END;
$$ LANGUAGE plpgsql STABLE;

-- ============================================================
-- tenant.organizations: platform admin needs full CRUD access
-- ============================================================

-- SELECT (replace existing)
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (tenant.is_platform_admin());

-- UPDATE (new: allows platform admin to update any tenant)
DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
CREATE POLICY platform_admin_update ON tenant.organizations
    FOR UPDATE USING (tenant.is_platform_admin())
    WITH CHECK (tenant.is_platform_admin());

-- DELETE (new: allows platform admin to delete any tenant)
DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;
CREATE POLICY platform_admin_delete ON tenant.organizations
    FOR DELETE USING (tenant.is_platform_admin());

-- ============================================================
-- tenant.tenant_settings: platform admin read access
-- ============================================================
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (tenant.is_platform_admin());

-- ============================================================
-- user_management.users: platform admin read access
-- ============================================================
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (tenant.is_platform_admin());

-- ============================================================
-- user_management.roles: platform admin read access
-- ============================================================
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (tenant.is_platform_admin());

-- ============================================================
-- audit_management.audit_events: platform admin read access
-- ============================================================
DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (tenant.is_platform_admin());

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove platform admin UPDATE/DELETE policies on tenant.organizations
DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;

-- Revert SELECT policies to single-value check (from migration 20260201200000)
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

DROP FUNCTION IF EXISTS tenant.is_platform_admin();

-- +goose StatementEnd

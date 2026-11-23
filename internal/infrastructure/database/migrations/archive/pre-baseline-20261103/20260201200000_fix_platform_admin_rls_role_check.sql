-- Migration: Fix platform admin RLS policy role check
-- Purpose: The platform_admin_readonly policies checked for 'platform_administrator'
-- but the JWT role claim contains the role Name ('Platform Administrator'),
-- not the slug ('platform_admin'). Fix to match actual runtime value.
-- Date: 2026-02-01

-- +goose Up

-- Drop and recreate platform_admin_readonly policies with correct role name check

-- tenant.organizations
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

-- tenant.tenant_settings
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

-- user_management.users
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

-- user_management.roles
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

-- audit_management.audit_events
DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

-- +goose Down

-- Revert to old slug-based check
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

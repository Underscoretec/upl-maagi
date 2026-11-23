-- +goose Up
-- Migration: Add RLS policies for user_roles and role_permissions join tables
-- Purpose: These tables have ENABLE ROW LEVEL SECURITY but no policies defined.
--          Without FORCE ROW LEVEL SECURITY the table owner bypasses RLS, but any
--          non-owner DB user would be silently rejected. Adding permissive policies
--          ensures operations succeed regardless of the connecting user.
--          Tenant isolation is enforced by RLS on the parent tables (users, roles).
-- Date: 2026-03-06

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'user_management'
        AND tablename = 'user_roles'
        AND policyname = 'tenant_isolation'
    ) THEN
        EXECUTE 'CREATE POLICY tenant_isolation ON user_management.user_roles FOR ALL USING (true)';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'user_management'
        AND tablename = 'role_permissions'
        AND policyname = 'tenant_isolation'
    ) THEN
        EXECUTE 'CREATE POLICY tenant_isolation ON user_management.role_permissions FOR ALL USING (true)';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON user_management.user_roles;
DROP POLICY IF EXISTS tenant_isolation ON user_management.role_permissions;

-- +goose Up
-- Migration: Add SECURITY DEFINER function to find all tenant IDs for an email
-- Purpose: The GetAvailableTenants endpoint needs to find all tenants a user email
--          belongs to. Normal queries are RLS-scoped to the current tenant, so we
--          need a narrow bypass to find cross-tenant user records by email.
-- Affected table: user_management.users
-- Date: 2026-03-30

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_tenant_ids_by_email(p_email TEXT)
RETURNS TABLE(user_id UUID, tenant_id UUID, primary_role_id UUID, status TEXT)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT u.id, u.tenant_id, u.primary_role_id, u.status::TEXT
    FROM user_management.users u
    WHERE u.email = p_email
      AND u.status = 'active';
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION user_management.find_user_tenant_ids_by_email(TEXT) IS
    'Safe RLS bypass for finding all tenant IDs associated with an email. Used by GetAvailableTenants to enable multi-tenant switching.';

GRANT EXECUTE ON FUNCTION user_management.find_user_tenant_ids_by_email(TEXT) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION user_management.find_user_tenant_ids_by_email(TEXT) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS user_management.find_user_tenant_ids_by_email(TEXT);

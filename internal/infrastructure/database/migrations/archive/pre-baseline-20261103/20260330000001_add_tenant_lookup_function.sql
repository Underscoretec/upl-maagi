-- +goose Up
-- Migration: Add SECURITY DEFINER function for tenant lookup by ID
-- Purpose: The tenant switching service needs to resolve tenant details (id, name, agency_type)
--          before any RLS context is established (e.g., during login / available-tenants).
--          This function safely bypasses RLS for a narrow lookup.
-- Affected table: tenant.organizations
-- Pattern: Follows tenant.lookup_tenant_name from 20260328000002
-- Date: 2026-03-30

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tenant.lookup_tenant_by_id(p_tenant_id UUID)
RETURNS TABLE(id UUID, name TEXT, agency_type TEXT, status TEXT)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tenant
AS $$
    SELECT o.id, o.name::TEXT, o.agency_type::TEXT, o.status::TEXT
    FROM tenant.organizations o
    WHERE o.id = p_tenant_id
    LIMIT 1;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION tenant.lookup_tenant_by_id(UUID) IS
    'Safe RLS bypass for looking up tenant details by ID. Used during multi-tenant login/switch flow where no RLS context is established yet.';

GRANT EXECUTE ON FUNCTION tenant.lookup_tenant_by_id(UUID) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION tenant.lookup_tenant_by_id(UUID) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS tenant.lookup_tenant_by_id(UUID);

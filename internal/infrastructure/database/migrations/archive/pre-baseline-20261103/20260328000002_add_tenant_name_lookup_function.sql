-- +goose Up
-- Migration: Add SECURITY DEFINER function for public tenant name lookup
-- Purpose: During multi-tenant login, the system needs to resolve tenant names
--          before any RLS context is established. This function safely bypasses
--          RLS for a narrow lookup returning only the tenant name.
-- Affected table: tenant.organizations
-- Pattern: Follows rental.lookup_invitation_tenant from 20260328000001
-- Date: 2026-03-28

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tenant.lookup_tenant_name(p_tenant_id UUID)
RETURNS TEXT
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tenant
AS $$
    SELECT o.name
    FROM tenant.organizations o
    WHERE o.id = p_tenant_id
      AND o.status NOT IN ('inactive', 'suspended')
    LIMIT 1;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION tenant.lookup_tenant_name(UUID) IS
    'Safe RLS bypass for looking up tenant name by ID. Used during multi-tenant login flow where no RLS context is established yet.';

GRANT EXECUTE ON FUNCTION tenant.lookup_tenant_name(UUID) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION tenant.lookup_tenant_name(UUID) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS tenant.lookup_tenant_name(UUID);

-- +goose Up
-- Migration: SECURITY DEFINER function for cross-tenant tenant.organizations read
--            used by the Temporal workflow Schedule reconciler.
-- Purpose: The bootstrap reconciler needs to list all tenants (id, status,
--          temporal_enabled, statement_day_of_month) once per API startup to
--          create / update / delete per-tenant statement Schedules.
--          Bare Vault dynamic users (NOINHERIT) cannot SELECT from
--          tenant.organizations without an explicit SET ROLE + RLS bypass.
--          A narrow SECURITY DEFINER function is the codebase's pattern for
--          this (see tenant.lookup_tenant_by_id, tenant.lookup_tenant_name).
-- Affected table: tenant.organizations (read-only)
-- Date: 2026-06-14

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tenant.list_tenants_for_workflow_reconciler()
RETURNS TABLE(
    id                      UUID,
    status                  TEXT,
    temporal_enabled        BOOLEAN,
    statement_day_of_month  INT
)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tenant
AS $$
    SELECT o.id,
           o.status::TEXT,
           COALESCE((o.settings->>'temporal_enabled')::bool, true) AS temporal_enabled,
           COALESCE(NULLIF(o.settings->'lease_defaults'->>'statement_day_of_month', '')::int, 0) AS statement_day_of_month
    FROM tenant.organizations o;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION tenant.list_tenants_for_workflow_reconciler() IS
    'Cross-tenant read of tenant.organizations for the Temporal statement Schedule reconciler. Returns only the columns needed for Schedule reconciliation. SECURITY DEFINER bypasses RLS at the function-call boundary so callers do not need direct table grants or set_config-based RLS bypass.';

GRANT EXECUTE ON FUNCTION tenant.list_tenants_for_workflow_reconciler() TO maagi_app;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION tenant.list_tenants_for_workflow_reconciler() TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS tenant.list_tenants_for_workflow_reconciler();

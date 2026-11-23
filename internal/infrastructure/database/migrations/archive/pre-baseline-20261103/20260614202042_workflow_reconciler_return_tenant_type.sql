-- +goose Up
-- Migration: Extend tenant.list_tenants_for_workflow_reconciler() to return
--            tenant_type so the Temporal reconciler can exclude non-agency
--            tenants (system, service) from Schedule creation.
-- Purpose: After the SECURITY DEFINER function landed (#545), the reconciler
--          created statement-cycle Schedules for ALL tenants whose status was
--          in (active, onboarding) — including the platform-admin system
--          tenant 00000000-0000-0000-0000-000000000001. The system tenant
--          doesn't operate as an agency; a monthly StatementWorkflow Schedule
--          for it is meaningless and will fire useless workflows once the
--          Phase-D activities ship.
--          Returning tenant_type lets the reconciler treat non-agency
--          tenants as ineligible. The reconciler's existing eligibility
--          path already handles "present but ineligible" by deleting the
--          stale Schedule, so on the next API restart after this lands the
--          system tenant's Schedule will be cleaned up automatically.
-- Affected: tenant.organizations (read-only, no schema change)
-- Date: 2026-06-14

-- CREATE OR REPLACE drops the existing function and recreates with the
-- new return signature. PostgreSQL won't let us simply ALTER the column
-- list — the function returns TABLE so a signature change is a recreate.
DROP FUNCTION IF EXISTS tenant.list_tenants_for_workflow_reconciler();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tenant.list_tenants_for_workflow_reconciler()
RETURNS TABLE(
    id                      UUID,
    status                  TEXT,
    tenant_type             TEXT,
    temporal_enabled        BOOLEAN,
    statement_day_of_month  INT
)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tenant
AS $$
    SELECT o.id,
           o.status::TEXT,
           o.tenant_type::TEXT,
           COALESCE((o.settings->>'temporal_enabled')::bool, true) AS temporal_enabled,
           COALESCE(NULLIF(o.settings->'lease_defaults'->>'statement_day_of_month', '')::int, 0) AS statement_day_of_month
    FROM tenant.organizations o;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION tenant.list_tenants_for_workflow_reconciler() IS
    'Cross-tenant read of tenant.organizations for the Temporal statement Schedule reconciler. Returns the minimum columns needed for Schedule reconciliation INCLUDING tenant_type so the reconciler can exclude non-agency tenants (system, service). SECURITY DEFINER bypasses RLS at the function-call boundary so callers do not need direct table grants or set_config-based RLS bypass.';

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

GRANT EXECUTE ON FUNCTION tenant.list_tenants_for_workflow_reconciler() TO maagi_app;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION tenant.list_tenants_for_workflow_reconciler() TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

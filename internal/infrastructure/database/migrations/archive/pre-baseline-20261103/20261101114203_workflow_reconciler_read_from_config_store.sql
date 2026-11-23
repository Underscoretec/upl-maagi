-- Migration: repoint tenant.list_tenants_for_workflow_reconciler() off the dropped
--            organizations.settings blob onto config.tenant_settings (CFG.5c+3c)
-- Purpose: The prior definition (20260614202042) read temporal_enabled and
--   statement_day_of_month from o.settings. The organizations.settings blob was dropped
--   (20261101094743_drop_tenant_settings_blob_and_version_tables), so the function now
--   errors (column o.settings does not exist) — breaking every caller, even the ones that
--   only need the tenant id. This keeps the SAME return signature (no Go change) and
--   sources the two settings-derived columns from the L2 store instead:
--     - temporal_enabled  ← config.tenant_settings "workflows.temporal.enabled" (default true)
--     - statement_day_of_month ← the owner generation schedule's absolute_day
--       ("statements.owner.generation_schedule".absolute_day); the legacy per-tenant
--       statement_day_of_month blob field was superseded by the generation schedule and
--       dropped with the blob, so the live per-tenant day is the schedule's absolute_day
--       (0 when unset — the Temporal statement reconciler is dormant / being retired for River).
-- Affected: tenant.list_tenants_for_workflow_reconciler (read-only; LEFT JOIN config.tenant_settings).
-- Date: 2026-11-01
--
-- migration_role-runnable (owns the function). The SECDEF owner (migration_role) is
-- BYPASSRLS, so the LEFT JOIN reads config.tenant_settings (FORCE RLS) cross-tenant, exactly
-- as it already reads the FORCE-RLS tenant.organizations.

-- +goose Up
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
SET search_path = pg_catalog, tenant, config
AS $$
    SELECT o.id,
           o.status::TEXT,
           o.tenant_type::TEXT,
           COALESCE((cts.overrides->>'workflows.temporal.enabled')::bool, true) AS temporal_enabled,
           COALESCE(NULLIF(cts.overrides->'statements.owner.generation_schedule'->>'absolute_day', '')::int, 0) AS statement_day_of_month
    FROM tenant.organizations o
    LEFT JOIN config.tenant_settings cts ON cts.tenant_id = o.id;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION tenant.list_tenants_for_workflow_reconciler() IS
    'Cross-tenant read of tenant.organizations (+ L2 config.tenant_settings overlay) for the Temporal statement Schedule reconciler. Returns id/status/tenant_type plus temporal_enabled and statement_day_of_month sourced from config.tenant_settings (CFG.5c+3c: the organizations.settings blob was dropped). SECURITY DEFINER (migration_role, BYPASSRLS) bypasses RLS at the function-call boundary.';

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
-- The organizations.settings blob no longer exists, so there is no valid o.settings
-- version to return to — recreate the config-sourced body (a working function).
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
SET search_path = pg_catalog, tenant, config
AS $$
    SELECT o.id,
           o.status::TEXT,
           o.tenant_type::TEXT,
           COALESCE((cts.overrides->>'workflows.temporal.enabled')::bool, true) AS temporal_enabled,
           COALESCE(NULLIF(cts.overrides->'statements.owner.generation_schedule'->>'absolute_day', '')::int, 0) AS statement_day_of_month
    FROM tenant.organizations o
    LEFT JOIN config.tenant_settings cts ON cts.tenant_id = o.id;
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

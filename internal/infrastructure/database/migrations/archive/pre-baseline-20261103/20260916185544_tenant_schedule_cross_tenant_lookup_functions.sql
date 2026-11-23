-- +goose Up
-- Migration: SECURITY DEFINER functions for the scheduler's cross-tenant reads
-- Purpose: messaging.tenant_schedules is ENABLE + FORCE ROW LEVEL SECURITY
--   (tenant_isolation USING tenant_id = app.current_tenant()). The cron scheduler
--   must read EVERY tenant's active/due schedules with no single tenant in scope
--   (startup registration + each tick). Under the runtime NOBYPASSRLS role
--   (app_user) with no app.current_tenant_id set, the policy resolves to NULL and
--   returns zero rows (see issue #914). These two narrow, audited SECURITY DEFINER
--   functions run as the (BYPASSRLS) owner so the specific cross-tenant read is
--   permitted, mirroring the existing cross-tenant lookup functions
--   (e.g. user_management.find_user_memberships_by_email). Per-tenant CRUD stays
--   under RLS via RunInTenantTx. SET search_path hardens against search_path
--   hijacking of a SECURITY DEFINER function.
-- Date: 2026-09-16

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION messaging.list_active_tenant_schedules()
RETURNS SETOF messaging.tenant_schedules
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, messaging
AS $$
    SELECT *
    FROM messaging.tenant_schedules
    WHERE is_active = true
      AND status = 'active'
      AND deleted_at IS NULL
    ORDER BY created_at ASC;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION messaging.list_due_tenant_schedules(p_before TIMESTAMPTZ)
RETURNS SETOF messaging.tenant_schedules
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, messaging
AS $$
    SELECT *
    FROM messaging.tenant_schedules
    WHERE is_active = true
      AND status = 'active'
      AND deleted_at IS NULL
      AND next_run_at IS NOT NULL
      AND next_run_at <= p_before
    ORDER BY next_run_at ASC;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
-- get_tenant_schedule_by_id: cross-tenant single-schedule load for the trusted
-- cron executor, which is triggered with only a schedule id (no tenant in
-- scope). The per-request path never uses this (it loads tenant-scoped under
-- RLS); only the background scheduler falls back to it.
CREATE OR REPLACE FUNCTION messaging.get_tenant_schedule_by_id(p_id UUID)
RETURNS SETOF messaging.tenant_schedules
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, messaging
AS $$
    SELECT * FROM messaging.tenant_schedules WHERE id = p_id;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION messaging.list_active_tenant_schedules() TO app_user;
GRANT EXECUTE ON FUNCTION messaging.list_due_tenant_schedules(TIMESTAMPTZ) TO app_user;
GRANT EXECUTE ON FUNCTION messaging.get_tenant_schedule_by_id(UUID) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS messaging.get_tenant_schedule_by_id(UUID);
DROP FUNCTION IF EXISTS messaging.list_due_tenant_schedules(TIMESTAMPTZ);
DROP FUNCTION IF EXISTS messaging.list_active_tenant_schedules();

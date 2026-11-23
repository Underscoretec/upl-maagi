-- +goose Up
-- Migration: Re-assert the scheduler's cross-tenant SECURITY DEFINER lookup functions
-- Purpose:
--   20260916185544 created three SECURITY DEFINER functions over
--   messaging.tenant_schedules for the cron scheduler's cross-tenant reads.
--   On some environments messaging.get_tenant_schedule_by_id(UUID) has gone
--   missing while its two siblings remain — the scheduler then fails every tick
--   with "function messaging.get_tenant_schedule_by_id(unknown) does not exist
--   (SQLSTATE 42883)". No migration drops it by name, so the loss is
--   environment drift, not a scripted change.
--
--   This migration re-asserts all three with CREATE OR REPLACE — idempotent where
--   they already exist (body replaced, ownership unchanged), self-healing where
--   any are missing. Runnable by migration_role, which owns the messaging schema.
--   Definitions mirror 20260916185544 exactly.
-- Date: 2026-10-05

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
-- No-op: these functions are a re-assertion of an earlier migration. Rolling this
-- back must not drop functions the baseline (20260916185544) is responsible for.
SELECT 1;

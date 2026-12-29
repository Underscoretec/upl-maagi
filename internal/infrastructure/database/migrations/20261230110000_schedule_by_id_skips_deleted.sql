-- +goose Up
-- +goose StatementBegin
-- Migration: the cron's by-id schedule load skips soft-deleted schedules
-- Purpose: a job queued before a schedule was deleted must not load and run it.
-- Date: 2026-12-30
CREATE OR REPLACE FUNCTION messaging.get_tenant_schedule_by_id(p_id uuid) RETURNS SETOF messaging.tenant_schedules
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'messaging'
    AS $$
    SELECT * FROM messaging.tenant_schedules WHERE id = p_id AND deleted_at IS NULL;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION messaging.get_tenant_schedule_by_id(p_id uuid) RETURNS SETOF messaging.tenant_schedules
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'messaging'
    AS $$
    SELECT * FROM messaging.tenant_schedules WHERE id = p_id;
$$;
-- +goose StatementEnd

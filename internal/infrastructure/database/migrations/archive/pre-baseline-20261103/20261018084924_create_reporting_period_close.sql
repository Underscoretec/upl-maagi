-- Migration: reporting.period_close — per-tenant, per-month close checklist
-- Purpose: Financial Control Center, Increment 3 (month-end close). Persists
--   MANUAL close-task toggles (done/done_by/done_at) keyed by task_key inside
--   task_states JSONB; AUTO tasks are never persisted — they are derived live
--   from the Control Center's own counts at read time (see
--   KPITrackerService.buildControlCenterMonthEndClose). One row per
--   (tenant_id, period_month). Reporting-owned (no cross-module coupling).
--   See docs/proposals/agency/finance-control-center-and-clearance.md §4.
-- Date: 2026-10-18

-- +goose Up

CREATE TABLE IF NOT EXISTS reporting.period_close (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    period_month  DATE NOT NULL, -- always the first of the month (see CHECK below)
    task_states   JSONB NOT NULL DEFAULT '{}'::jsonb, -- task_key -> {done, done_by, done_at}
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_period_close_tenant_period UNIQUE (tenant_id, period_month),
    CONSTRAINT chk_period_close_period_month_first_of_month
        CHECK (period_month = date_trunc('month', period_month)::date)
);

CREATE INDEX IF NOT EXISTS idx_period_close_tenant
    ON reporting.period_close (tenant_id, period_month DESC);

COMMENT ON TABLE reporting.period_close IS
    'Financial Control Center month-end close checklist, one row per tenant per month. task_states holds MANUAL task toggles only; AUTO tasks are derived live and never stored here.';
COMMENT ON COLUMN reporting.period_close.task_states IS
    'JSONB map of task_key -> {"done": bool, "done_by": uuid, "done_at": timestamptz}. Written only via the PATCH /api/v1/reporting/control-center/close endpoint.';

-- Tenant-isolated RLS (app.current_tenant() + FORCE, per convention). Rows
-- are created/updated at runtime in the tenant's RLS context, so no
-- migration-time backfill — FORCE is safe here.
ALTER TABLE reporting.period_close ENABLE ROW LEVEL SECURITY;
ALTER TABLE reporting.period_close FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON reporting.period_close;
CREATE POLICY tenant_isolation ON reporting.period_close
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE ON reporting.period_close TO app_user;

-- +goose Down
DROP TABLE IF EXISTS reporting.period_close;

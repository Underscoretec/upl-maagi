-- Migration: financial.reconciliation_runs — tracks import↔schedule reconciliation runs
-- Purpose: P0.3 invoice-first reconciliation. The agency-admin POST
--   /api/v1/invoices/reconcile enqueues a River job that backfills active-lease
--   recurring invoices + drains prepaid credit; this table records each run's
--   status + the ReconciliationReport so the status endpoint can report progress
--   and the agency has a run history. Financial-owned (no cross-module coupling).
--   See docs/proposals/agency/invoice-first/schedule-reconciliation-with-import.md.
-- Date: 2026-10-12

-- +goose Up

CREATE TABLE IF NOT EXISTS financial.reconciliation_runs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'running', -- running | completed | failed
    report       JSONB,                                  -- ReconciliationReport (counts)
    error        TEXT,                                   -- failure message when status='failed'
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_reconciliation_runs_status
        CHECK (status IN ('running', 'completed', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_tenant
    ON financial.reconciliation_runs (tenant_id, created_at DESC);

-- Tenant-isolated RLS (app.current_tenant() + FORCE, per convention). Rows are
-- created + updated at runtime in the tenant's RLS context, so no migration-time
-- backfill — FORCE is safe here (unlike the append-only version tables).
ALTER TABLE financial.reconciliation_runs ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.reconciliation_runs FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON financial.reconciliation_runs;
CREATE POLICY tenant_isolation ON financial.reconciliation_runs
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE ON financial.reconciliation_runs TO app_user;

-- +goose Down
DROP TABLE IF EXISTS financial.reconciliation_runs;

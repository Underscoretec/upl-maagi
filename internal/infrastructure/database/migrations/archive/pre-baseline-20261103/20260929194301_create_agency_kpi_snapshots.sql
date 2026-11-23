-- +goose Up
-- Migration: Create reporting.agency_kpi_snapshots
-- Purpose: Persist one daily snapshot of the agency Overview hero KPIs
--          (active owners, managed properties, occupancy rate, active leases)
--          per tenant, so the Overview can show period-over-period trend
--          markers. Rows are captured on-read (once/day, idempotent upsert) by
--          KPITrackerService.GetAgencyOverview; the baseline for a trend is the
--          most recent snapshot on or before ~30 days ago.
-- Date: 2026-09-29

CREATE SCHEMA IF NOT EXISTS reporting;

CREATE TABLE IF NOT EXISTS reporting.agency_kpi_snapshots (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID        NOT NULL,
    captured_on  DATE        NOT NULL,
    -- Metric name -> numeric value (e.g. {"active_owners": 93, "occupancy_rate": 82.9}).
    -- JSONB so new KPIs can be tracked without a schema change — the set of keys
    -- is owned by the reporting service, not this table.
    metrics      JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_agency_kpi_snapshots_tenant_day UNIQUE (tenant_id, captured_on)
);

COMMENT ON TABLE reporting.agency_kpi_snapshots IS
    'One row per tenant per calendar day (captured_on) holding a metric-name -> value map of the agency Overview KPIs, for period-over-period trend markers. Written on-read by GetAgencyOverview; extensible without migration.';
COMMENT ON COLUMN reporting.agency_kpi_snapshots.captured_on IS 'UTC calendar date the snapshot represents; unique per tenant so repeated reads the same day overwrite the row.';
COMMENT ON COLUMN reporting.agency_kpi_snapshots.metrics IS 'JSONB map of KPI key -> numeric value; keys are defined by the reporting service so new KPIs need no schema change.';

-- The UNIQUE (tenant_id, captured_on) index also serves the baseline lookup
-- (WHERE tenant_id = $ AND captured_on <= $ ORDER BY captured_on DESC LIMIT 1).

-- RLS: app_user (via SET ROLE on the pgx pilot pool) may only touch rows for its
-- current tenant. Uses app.current_tenant() (reads the app.current_tenant_id GUC
-- set by the pgx tenant tx). FORCE so the table owner is subject to RLS too.
ALTER TABLE reporting.agency_kpi_snapshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE reporting.agency_kpi_snapshots FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON reporting.agency_kpi_snapshots
    FOR ALL USING (tenant_id = app.current_tenant());

-- Explicit grant so the RLS-fenced app role can DML this table (bare maagi_app's
-- direct table access was revoked in 20260312000005) — target app_user, matching
-- the other pilot-pool tables.
GRANT SELECT, INSERT, UPDATE, DELETE ON reporting.agency_kpi_snapshots TO app_user;

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON reporting.agency_kpi_snapshots;
DROP TABLE IF EXISTS reporting.agency_kpi_snapshots;

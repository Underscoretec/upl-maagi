-- +goose Up
-- Migration: Create import_management.import_skipped_rows
-- Purpose: Persist per-row detail for rows that an import intentionally SKIPPED
--          (duplicates, policy-resolved collisions, validate-only), so the UI can
--          view and download them the same way it already can for failed rows.
--          Skipped != failed: skips are not errors, so they were previously only
--          counted (import_jobs.skipped_records) with their reasons discarded.
-- Date: 2026-09-13

CREATE TABLE IF NOT EXISTS import_management.import_skipped_rows (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    job_id      UUID        NOT NULL REFERENCES import_management.import_jobs(id) ON DELETE CASCADE,
    row_number  INTEGER     NOT NULL,
    identifier  TEXT        NOT NULL DEFAULT '',
    reason      TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE import_management.import_skipped_rows IS
    'One record per intentionally-skipped import row (duplicate/collision/validate-only), with its reason. Populated by the import orchestrator; surfaced by GET /api/v1/imports/jobs/:id/report.';
COMMENT ON COLUMN import_management.import_skipped_rows.row_number IS '1-indexed source row (including the header row), matching the error-detail row numbering.';
COMMENT ON COLUMN import_management.import_skipped_rows.identifier IS 'Best-effort business identifier for the row (e.g. reference/email), when available.';
COMMENT ON COLUMN import_management.import_skipped_rows.reason IS 'Why the row was skipped (e.g. "duplicate", "validate-only").';

CREATE INDEX IF NOT EXISTS idx_import_skipped_rows_job_id
    ON import_management.import_skipped_rows(job_id);
CREATE INDEX IF NOT EXISTS idx_import_skipped_rows_tenant_id
    ON import_management.import_skipped_rows(tenant_id);

-- RLS: app_user (maagi_app) may only see rows for its current tenant. Uses the
-- app.current_tenant() helper (reads app.current_tenant_id GUC set by the pgx
-- tenant tx) — NOT raw current_setting('app.current_tenant') which is the wrong
-- GUC name. FORCE so the table owner is subject to RLS too.
ALTER TABLE import_management.import_skipped_rows ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_management.import_skipped_rows FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON import_management.import_skipped_rows
    FOR ALL USING (tenant_id = app.current_tenant());

-- Explicit grant so the RLS-fenced app role can DML this table. The pgx pilot
-- pool writes AS app_user (SET ROLE), and bare maagi_app's direct table access
-- was revoked (20260312000005) — so the grant must target app_user, matching
-- financial.renter_accounts / engagement.engagements.
GRANT SELECT, INSERT, UPDATE, DELETE ON import_management.import_skipped_rows TO app_user;

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON import_management.import_skipped_rows;
DROP TABLE IF EXISTS import_management.import_skipped_rows;

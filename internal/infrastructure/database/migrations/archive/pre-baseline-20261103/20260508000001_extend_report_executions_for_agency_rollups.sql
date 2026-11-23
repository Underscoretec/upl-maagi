-- +goose Up
-- Migration: Bootstrap and extend reporting.report_executions for agency-wide
--            financial roll-up reports.
-- Purpose:   Phase 0 of the agency-rollup-reports feature. The table is defined
--            in Go (`internal/modules/reporting/domain/report.go`) but no prior
--            migration creates it and it is not in `migrator.go`'s AutoMigrate
--            model groups, so the table does not exist in fresh databases.
--            This migration creates it idempotently and adds the columns the
--            agency-rollup feature needs.
-- Date:      2026-05-08

CREATE SCHEMA IF NOT EXISTS reporting;

-- Base table — matches the GORM model in internal/modules/reporting/domain/report.go.
-- New agency-rollup columns are included here so a fresh DB lands at the final
-- shape in one step. Existing environments (tests etc.) that already created
-- the table via GORM AutoMigrate are unaffected (IF NOT EXISTS), and the ALTER
-- statements below pick up any columns the embedded model didn't include.
CREATE TABLE IF NOT EXISTS reporting.report_executions (
    id                    UUID PRIMARY KEY,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by            UUID NOT NULL,
    updated_by            UUID NOT NULL,
    tenant_id             UUID,
    report_id             UUID,
    executed_by           UUID NOT NULL,
    status                VARCHAR(50) DEFAULT 'pending',
    started_at            TIMESTAMPTZ DEFAULT NOW(),
    completed_at          TIMESTAMPTZ,
    duration              BIGINT,
    parameters            JSONB,
    filters               JSONB,
    result_data           JSONB,
    result_count          BIGINT,
    result_size           BIGINT,
    output_format         VARCHAR(20),
    output_path           TEXT,
    output_url            TEXT,
    error_message         TEXT,
    error_details         JSONB,
    query_time            BIGINT,
    process_time          BIGINT,
    export_time           BIGINT,
    report_type           VARCHAR(50),
    granularity           VARCHAR(20),
    format                VARCHAR(10),
    submitted_by_user_id  UUID,
    first_downloaded_at   TIMESTAMPTZ,
    download_count        INT NOT NULL DEFAULT 0,
    result_expires_at     TIMESTAMPTZ
);

-- Allow ad-hoc rollup executions that have no saved-report parent. Idempotent;
-- a no-op for environments where the table was just created above (column is
-- already nullable) and a real change for any environment where AutoMigrate had
-- declared the column NOT NULL.
ALTER TABLE reporting.report_executions
    ALTER COLUMN report_id DROP NOT NULL;

-- Discriminates the report shape: renter_balances | owner_disbursements | expenses_by_bearer
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS report_type VARCHAR(50);

-- Rollup vs detail granularity requested
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS granularity VARCHAR(20);

-- Output format: json | csv
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS format VARCHAR(10);

-- User who submitted the job (may differ from executed_by for system-initiated jobs)
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS submitted_by_user_id UUID;

-- Set when the result endpoint is first successfully fetched (once-only download enforcement)
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS first_downloaded_at TIMESTAMPTZ;

-- Tracks how many times the result has been fetched (audit / analytics)
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS download_count INT NOT NULL DEFAULT 0;

-- When the result blob in file storage expires (7 days after completed_at)
ALTER TABLE reporting.report_executions
    ADD COLUMN IF NOT EXISTS result_expires_at TIMESTAMPTZ;

-- Index: status queries scoped to tenant (concurrency cap check, list endpoint)
CREATE INDEX IF NOT EXISTS idx_report_executions_tenant_status
    ON reporting.report_executions(tenant_id, status);

-- Index: user-scoped listing ordered by submission time
CREATE INDEX IF NOT EXISTS idx_report_executions_tenant_user_created
    ON reporting.report_executions(tenant_id, submitted_by_user_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS reporting.idx_report_executions_tenant_user_created;
DROP INDEX IF EXISTS reporting.idx_report_executions_tenant_status;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS result_expires_at;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS download_count;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS first_downloaded_at;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS submitted_by_user_id;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS format;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS granularity;

ALTER TABLE reporting.report_executions
    DROP COLUMN IF EXISTS report_type;

-- Note: the Down block intentionally does NOT drop the table or restore NOT NULL
-- on report_id. The table existed (or was meant to exist) before this migration
-- was authored; rolling back to a state where it doesn't exist would require
-- knowing whether prior environments had it AutoMigrated. Restoring NOT NULL
-- on report_id is also unsafe if any ad-hoc rollup rows have been persisted.
-- For a true rollback, run this DOWN and then handle table-level cleanup manually.

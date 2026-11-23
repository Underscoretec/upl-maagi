-- Migration: Create import_management schema and tables
-- Purpose: Enable CSV import functionality for agency onboarding Phase 2
-- Date: 2025-10-05

-- +goose Up
-- Create import_management schema
CREATE SCHEMA IF NOT EXISTS import_management;

-- Create import_jobs table
CREATE TABLE IF NOT EXISTS import_management.import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    total_records INT NOT NULL DEFAULT 0,
    processed_records INT NOT NULL DEFAULT 0,
    successful_records INT NOT NULL DEFAULT 0,
    failed_records INT NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    validation_errors JSONB,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,

    -- Foreign key constraints
    CONSTRAINT fk_import_jobs_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_import_jobs_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE CASCADE,

    -- Check constraints
    CONSTRAINT chk_import_jobs_type
        CHECK (type IN ('owners', 'properties', 'leases')),

    CONSTRAINT chk_import_jobs_status
        CHECK (status IN ('pending', 'validating', 'processing', 'completed', 'failed')),

    CONSTRAINT chk_import_jobs_records
        CHECK (total_records >= 0 AND processed_records >= 0 AND
               successful_records >= 0 AND failed_records >= 0)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_import_jobs_tenant_id
    ON import_management.import_jobs(tenant_id);

CREATE INDEX IF NOT EXISTS idx_import_jobs_status
    ON import_management.import_jobs(status);

CREATE INDEX IF NOT EXISTS idx_import_jobs_type
    ON import_management.import_jobs(type);

CREATE INDEX IF NOT EXISTS idx_import_jobs_created_by
    ON import_management.import_jobs(created_by);

CREATE INDEX IF NOT EXISTS idx_import_jobs_created_at
    ON import_management.import_jobs(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_import_jobs_completed_at
    ON import_management.import_jobs(completed_at DESC);

CREATE INDEX IF NOT EXISTS idx_import_jobs_tenant_status
    ON import_management.import_jobs(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_import_jobs_tenant_type
    ON import_management.import_jobs(tenant_id, type);

-- Add comments for documentation
COMMENT ON SCHEMA import_management IS
    'Schema for CSV import functionality';

COMMENT ON TABLE import_management.import_jobs IS
    'CSV import jobs for bulk data import';

COMMENT ON COLUMN import_management.import_jobs.id IS
    'Unique identifier for the import job';

COMMENT ON COLUMN import_management.import_jobs.tenant_id IS
    'Reference to the tenant (agency) performing the import';

COMMENT ON COLUMN import_management.import_jobs.type IS
    'Type of data being imported (owners, properties, leases)';

COMMENT ON COLUMN import_management.import_jobs.file_name IS
    'Original filename of the CSV file';

COMMENT ON COLUMN import_management.import_jobs.total_records IS
    'Total number of records in the CSV file';

COMMENT ON COLUMN import_management.import_jobs.processed_records IS
    'Number of records processed so far';

COMMENT ON COLUMN import_management.import_jobs.successful_records IS
    'Number of records successfully imported';

COMMENT ON COLUMN import_management.import_jobs.failed_records IS
    'Number of records that failed to import';

COMMENT ON COLUMN import_management.import_jobs.status IS
    'Current status of the import job';

COMMENT ON COLUMN import_management.import_jobs.validation_errors IS
    'JSONB array of validation errors found during import';

COMMENT ON COLUMN import_management.import_jobs.started_at IS
    'Timestamp when the import job started processing';

COMMENT ON COLUMN import_management.import_jobs.completed_at IS
    'Timestamp when the import job completed (success or failure)';

-- +goose Down
-- Drop indexes
DROP INDEX IF EXISTS import_management.idx_import_jobs_tenant_type;
DROP INDEX IF EXISTS import_management.idx_import_jobs_tenant_status;
DROP INDEX IF EXISTS import_management.idx_import_jobs_completed_at;
DROP INDEX IF EXISTS import_management.idx_import_jobs_created_at;
DROP INDEX IF EXISTS import_management.idx_import_jobs_created_by;
DROP INDEX IF EXISTS import_management.idx_import_jobs_type;
DROP INDEX IF EXISTS import_management.idx_import_jobs_status;
DROP INDEX IF EXISTS import_management.idx_import_jobs_tenant_id;

-- Drop table
DROP TABLE IF EXISTS import_management.import_jobs;

-- Drop schema
DROP SCHEMA IF EXISTS import_management CASCADE;

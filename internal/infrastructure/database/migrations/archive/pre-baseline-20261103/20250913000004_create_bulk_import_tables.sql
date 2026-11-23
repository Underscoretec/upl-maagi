-- +goose Up
-- +goose StatementBegin
-- Migration: Create bulk import tables
-- Purpose: Support CSV imports and batch operations with progress tracking
-- Date: 2025-09-13

-- Step 1: Create bulk import status enum
CREATE TYPE rental.bulk_import_status AS ENUM (
    'pending',     -- Job created, not yet started
    'processing',  -- Currently processing records
    'paused',      -- Temporarily paused (can be resumed)
    'completed',   -- Successfully completed
    'failed',      -- Failed with errors
    'cancelled'    -- Manually cancelled
);

-- Step 2: Create bulk import job types enum
CREATE TYPE rental.bulk_import_job_type AS ENUM (
    'prospect_import',           -- Importing new prospects
    'existing_renter_import',    -- Importing existing renters  
    'prospect_status_update',    -- Bulk status updates
    'renter_data_migration',     -- Data migration operations
    'validation_report'          -- Data validation and reconciliation
);

-- Step 3: Create bulk import jobs table
CREATE TABLE rental.bulk_import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL, -- Organization/Agency ID
    
    -- Job details
    job_type rental.bulk_import_job_type NOT NULL,
    job_name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- File details
    original_filename VARCHAR(500),
    file_size_bytes BIGINT,
    file_path TEXT, -- Storage path for uploaded file
    file_hash VARCHAR(64), -- SHA256 hash for integrity
    
    -- Processing details
    total_records INTEGER NOT NULL DEFAULT 0,
    processed_records INTEGER DEFAULT 0,
    successful_records INTEGER DEFAULT 0, 
    failed_records INTEGER DEFAULT 0,
    skipped_records INTEGER DEFAULT 0,
    
    -- Status and timing
    status rental.bulk_import_status DEFAULT 'pending',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    started_at TIMESTAMP WITH TIME ZONE,
    paused_at TIMESTAMP WITH TIME ZONE,
    resumed_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Processing estimates
    estimated_completion TIMESTAMP WITH TIME ZONE,
    estimated_duration INTERVAL,
    average_record_time INTERVAL,
    
    -- Configuration
    batch_size INTEGER DEFAULT 100,
    max_failures INTEGER DEFAULT 10, -- Fail job after this many failures
    skip_duplicates BOOLEAN DEFAULT TRUE,
    validate_only BOOLEAN DEFAULT FALSE, -- Validation run without changes
    
    -- Results summary
    validation_errors JSONB DEFAULT '[]',
    processing_errors JSONB DEFAULT '[]',
    summary_stats JSONB DEFAULT '{}',
    
    -- Job output
    result_file_path TEXT, -- Path to results/report file
    error_report_path TEXT, -- Path to detailed error report
    
    -- Audit
    created_by UUID NOT NULL,
    cancelled_by UUID,
    cancellation_reason TEXT,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Constraints
    CHECK (processed_records <= total_records),
    CHECK (successful_records + failed_records + skipped_records <= processed_records),
    CHECK (batch_size > 0 AND batch_size <= 1000),
    CHECK (max_failures >= 0)
);

-- Step 4: Create bulk import records table (detailed per-record tracking)
CREATE TABLE rental.bulk_import_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES rental.bulk_import_jobs(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    
    -- Record identification
    record_index INTEGER NOT NULL, -- Position in original file
    source_data JSONB NOT NULL, -- Original record data from CSV
    
    -- Processing results
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'success', 'failed', 'skipped')),
    error_message TEXT,
    error_details JSONB DEFAULT '{}',
    
    -- Created entities (if successful)
    created_prospect_id UUID,
    created_renter_profile_id UUID,
    created_user_id UUID,
    
    -- Validation results
    validation_warnings JSONB DEFAULT '[]',
    data_transformations JSONB DEFAULT '{}', -- Record of any data changes made
    
    -- Processing metadata
    processed_at TIMESTAMP WITH TIME ZONE,
    processing_time_ms INTEGER,
    retry_count INTEGER DEFAULT 0,
    
    -- Duplicate handling
    is_duplicate BOOLEAN DEFAULT FALSE,
    duplicate_of_record_id UUID REFERENCES rental.bulk_import_records(id),
    duplicate_match_fields JSONB DEFAULT '[]', -- Fields that matched for duplicate detection
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- Step 5: Create validation reports table
CREATE TABLE rental.bulk_import_validation_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES rental.bulk_import_jobs(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    
    -- Report details
    report_type VARCHAR(100) NOT NULL, -- 'pre_import', 'post_import', 'consistency_check'
    report_name VARCHAR(255) NOT NULL,
    
    -- Validation results
    total_issues INTEGER DEFAULT 0,
    critical_issues INTEGER DEFAULT 0,
    warning_issues INTEGER DEFAULT 0,
    info_issues INTEGER DEFAULT 0,
    
    -- Issue categories
    issues_by_category JSONB DEFAULT '{}',
    issues_by_field JSONB DEFAULT '{}',
    
    -- Detailed findings
    validation_rules_applied JSONB DEFAULT '[]',
    detailed_results JSONB DEFAULT '{}',
    
    -- Recommendations
    recommended_actions JSONB DEFAULT '[]',
    auto_fix_suggestions JSONB DEFAULT '[]',
    
    -- Report generation
    generated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    generated_by UUID NOT NULL,
    generation_time_ms INTEGER,
    
    -- Report output
    report_file_path TEXT,
    report_format VARCHAR(50) DEFAULT 'json', -- 'json', 'csv', 'xlsx'
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- Step 6: Create indexes for performance

-- Bulk import jobs indexes
CREATE INDEX idx_bulk_import_jobs_tenant ON rental.bulk_import_jobs(tenant_id);
CREATE INDEX idx_bulk_import_jobs_status ON rental.bulk_import_jobs(status);
CREATE INDEX idx_bulk_import_jobs_type ON rental.bulk_import_jobs(job_type);
CREATE INDEX idx_bulk_import_jobs_created ON rental.bulk_import_jobs(created_at DESC);
CREATE INDEX idx_bulk_import_jobs_processing ON rental.bulk_import_jobs(status, started_at) WHERE status = 'processing';

-- Bulk import records indexes
CREATE INDEX idx_bulk_import_records_job ON rental.bulk_import_records(job_id);
CREATE INDEX idx_bulk_import_records_tenant ON rental.bulk_import_records(tenant_id);
CREATE INDEX idx_bulk_import_records_status ON rental.bulk_import_records(status);
CREATE INDEX idx_bulk_import_records_index ON rental.bulk_import_records(job_id, record_index);
CREATE INDEX idx_bulk_import_records_entities ON rental.bulk_import_records(created_prospect_id, created_renter_profile_id) WHERE status = 'success';
CREATE INDEX idx_bulk_import_records_duplicates ON rental.bulk_import_records(is_duplicate, duplicate_of_record_id) WHERE is_duplicate = TRUE;

-- Validation reports indexes
CREATE INDEX idx_validation_reports_job ON rental.bulk_import_validation_reports(job_id);
CREATE INDEX idx_validation_reports_tenant ON rental.bulk_import_validation_reports(tenant_id);
CREATE INDEX idx_validation_reports_type ON rental.bulk_import_validation_reports(report_type);
CREATE INDEX idx_validation_reports_generated ON rental.bulk_import_validation_reports(generated_at DESC);

-- Composite indexes for common queries
CREATE INDEX idx_bulk_import_jobs_tenant_status_type ON rental.bulk_import_jobs(tenant_id, status, job_type);
CREATE INDEX idx_bulk_import_records_job_status ON rental.bulk_import_records(job_id, status);

-- Step 7: Create functions for job management

-- Function to update job progress
CREATE OR REPLACE FUNCTION rental.update_bulk_import_progress(job_id_param UUID)
RETURNS void AS $$
DECLARE
    stats_record RECORD;
BEGIN
    -- Calculate current statistics
    SELECT 
        COUNT(*) as processed,
        COUNT(*) FILTER (WHERE status = 'success') as successful,
        COUNT(*) FILTER (WHERE status = 'failed') as failed,
        COUNT(*) FILTER (WHERE status = 'skipped') as skipped
    INTO stats_record
    FROM rental.bulk_import_records 
    WHERE job_id = job_id_param AND status != 'pending';
    
    -- Update job statistics
    UPDATE rental.bulk_import_jobs
    SET 
        processed_records = stats_record.processed,
        successful_records = stats_record.successful,
        failed_records = stats_record.failed,
        skipped_records = stats_record.skipped,
        
        -- Update estimated completion if still processing
        estimated_completion = CASE 
            WHEN status = 'processing' AND stats_record.processed > 0 
            THEN NOW() + (
                (total_records - stats_record.processed) * 
                (EXTRACT(EPOCH FROM (NOW() - started_at)) / stats_record.processed) * INTERVAL '1 second'
            )
            ELSE estimated_completion
        END,
        
        -- Mark as completed if all records processed
        status = CASE
            WHEN stats_record.processed = total_records AND status = 'processing' 
            THEN 'completed'
            ELSE status
        END,
        
        completed_at = CASE
            WHEN stats_record.processed = total_records AND status = 'processing' 
            THEN NOW()
            ELSE completed_at
        END
        
    WHERE id = job_id_param;
END;
$$ LANGUAGE plpgsql;

-- Function to cleanup old import jobs
CREATE OR REPLACE FUNCTION rental.cleanup_old_import_jobs(retention_days INTEGER DEFAULT 90)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete old completed/failed jobs and their related records
    WITH deleted_jobs AS (
        DELETE FROM rental.bulk_import_jobs
        WHERE status IN ('completed', 'failed', 'cancelled')
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL
        RETURNING id
    )
    SELECT COUNT(*) INTO deleted_count FROM deleted_jobs;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Step 8: Add table comments for documentation
COMMENT ON TABLE rental.bulk_import_jobs IS 'Master table for tracking bulk import operations with progress monitoring';
COMMENT ON TABLE rental.bulk_import_records IS 'Detailed per-record tracking for bulk import operations';
COMMENT ON TABLE rental.bulk_import_validation_reports IS 'Validation reports generated for import operations';

COMMENT ON COLUMN rental.bulk_import_jobs.job_type IS 'Type of bulk import operation being performed';
COMMENT ON COLUMN rental.bulk_import_jobs.validate_only IS 'If true, performs validation without making changes';
COMMENT ON COLUMN rental.bulk_import_jobs.file_hash IS 'SHA256 hash of uploaded file for integrity verification';

COMMENT ON COLUMN rental.bulk_import_records.source_data IS 'Original record data from CSV file preserved for audit';
COMMENT ON COLUMN rental.bulk_import_records.data_transformations IS 'Record of any data transformations applied';

COMMENT ON FUNCTION rental.update_bulk_import_progress IS 'Updates job progress statistics based on individual record status';
COMMENT ON FUNCTION rental.cleanup_old_import_jobs IS 'Cleanup function for removing old import jobs (call from cron/scheduler)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove bulk import tables and functions

-- Drop functions
DROP FUNCTION IF EXISTS rental.cleanup_old_import_jobs;
DROP FUNCTION IF EXISTS rental.update_bulk_import_progress;

-- Drop tables in reverse order
DROP TABLE IF EXISTS rental.bulk_import_validation_reports;
DROP TABLE IF EXISTS rental.bulk_import_records;
DROP TABLE IF EXISTS rental.bulk_import_jobs;

-- Drop enum types
DROP TYPE IF EXISTS rental.bulk_import_job_type;
DROP TYPE IF EXISTS rental.bulk_import_status;

-- +goose StatementEnd
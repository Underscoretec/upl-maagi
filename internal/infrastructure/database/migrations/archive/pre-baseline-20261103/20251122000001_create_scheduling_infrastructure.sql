-- Migration: Create universal scheduling infrastructure in messaging schema
-- Purpose: Enable reusable scheduling framework with event-driven execution
-- Date: 2025-11-22
-- Pattern: Reuses import module's job tracking patterns (status, progress, JSONB errors)
-- Reference: docs/implementation/agency/settings/SCHEDULING_AND_EVENTS_ARCHITECTURE.md

-- +goose Up

-- ============================================================================
-- 1. Schedule Definitions Table (Global Templates)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.schedule_definitions (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Schedule type (unique identifier)
    schedule_type VARCHAR(100) NOT NULL UNIQUE,

    -- Metadata
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL CHECK (category IN ('notification', 'financial', 'reporting', 'maintenance', 'system')),

    -- Event configuration
    event_type VARCHAR(255) NOT NULL,  -- e.g., 'schedule.rent_reminder.triggered'
    event_stream VARCHAR(100) NOT NULL DEFAULT 'schedule-events',

    -- Default configuration
    default_cron_expression VARCHAR(100),  -- Can be null if dynamic
    default_config JSONB DEFAULT '{}',

    -- Channels and features
    available_channels JSONB DEFAULT '[]',  -- ['email', 'sms', 'whatsapp']
    configurable_fields JSONB DEFAULT '{}',  -- Field definitions with validation rules

    -- System flags
    is_system_schedule BOOLEAN NOT NULL DEFAULT false,  -- true for predefined schedules
    is_active BOOLEAN NOT NULL DEFAULT true,  -- Can be disabled globally

    -- Metadata
    tags JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Constraints
    CONSTRAINT chk_schedule_definitions_category
        CHECK (category IN ('notification', 'financial', 'reporting', 'maintenance', 'system'))
);

-- Indexes for schedule definitions
CREATE INDEX IF NOT EXISTS idx_schedule_definitions_type
    ON messaging.schedule_definitions(schedule_type);

CREATE INDEX IF NOT EXISTS idx_schedule_definitions_category
    ON messaging.schedule_definitions(category);

CREATE INDEX IF NOT EXISTS idx_schedule_definitions_active
    ON messaging.schedule_definitions(is_active)
    WHERE is_active = true;

-- Table comment
COMMENT ON TABLE messaging.schedule_definitions IS
    'Global schedule type definitions that can be instantiated per tenant. Defines available schedule types like rent_reminder, lease_expiry_notice, etc.';

-- ============================================================================
-- 2. Tenant Schedules Table (Per-Agency Schedule Instances)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.tenant_schedules (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Tenant isolation
    tenant_id UUID NOT NULL,

    -- Schedule definition reference
    schedule_definition_id UUID NOT NULL,

    -- Instance metadata
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Scheduling configuration
    timezone VARCHAR(50) NOT NULL DEFAULT 'America/New_York',
    cron_expression VARCHAR(100) NOT NULL,

    -- Schedule-specific configuration (JSONB for flexibility)
    config JSONB NOT NULL DEFAULT '{}',

    -- Status tracking (pattern from import_jobs)
    is_active BOOLEAN NOT NULL DEFAULT true,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'completed', 'cancelled')),

    -- Execution tracking
    next_run_at TIMESTAMP WITH TIME ZONE,
    last_run_at TIMESTAMP WITH TIME ZONE,

    -- Statistics (pattern from import_jobs)
    total_runs INTEGER NOT NULL DEFAULT 0,
    successful_runs INTEGER NOT NULL DEFAULT 0,
    failed_runs INTEGER NOT NULL DEFAULT 0,

    -- Error tracking (pattern from import_jobs)
    last_error TEXT,
    consecutive_failures INTEGER NOT NULL DEFAULT 0,

    -- Limits
    max_runs INTEGER,  -- Null = unlimited
    start_date DATE,
    end_date DATE,

    -- Metadata
    tags JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER NOT NULL DEFAULT 1,

    -- Foreign key constraints
    CONSTRAINT fk_tenant_schedules_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_tenant_schedules_definition
        FOREIGN KEY (schedule_definition_id)
        REFERENCES messaging.schedule_definitions(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_tenant_schedules_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_tenant_schedules_updated_by
        FOREIGN KEY (updated_by)
        REFERENCES user_management.users(id)
        ON DELETE RESTRICT,

    -- Business rules
    CONSTRAINT chk_tenant_schedules_status
        CHECK (status IN ('active', 'paused', 'completed', 'cancelled')),

    CONSTRAINT chk_tenant_schedules_runs
        CHECK (total_runs >= 0 AND successful_runs >= 0 AND failed_runs >= 0),

    CONSTRAINT chk_tenant_schedules_runs_sum
        CHECK (total_runs >= (successful_runs + failed_runs)),

    CONSTRAINT chk_tenant_schedules_dates
        CHECK (start_date IS NULL OR end_date IS NULL OR end_date >= start_date)
);

-- Indexes for tenant schedules
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_tenant_id
    ON messaging.tenant_schedules(tenant_id);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_definition_id
    ON messaging.tenant_schedules(schedule_definition_id);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_status
    ON messaging.tenant_schedules(status);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_active
    ON messaging.tenant_schedules(is_active)
    WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_next_run
    ON messaging.tenant_schedules(next_run_at)
    WHERE is_active = true AND status = 'active';

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_tenant_status
    ON messaging.tenant_schedules(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_created_at
    ON messaging.tenant_schedules(created_at);

CREATE INDEX IF NOT EXISTS idx_tenant_schedules_deleted_at
    ON messaging.tenant_schedules(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- Table comment
COMMENT ON TABLE messaging.tenant_schedules IS
    'Per-tenant schedule instances. Each tenant can create multiple schedules based on schedule definitions. Includes full execution tracking and error handling.';

-- ============================================================================
-- 3. Schedule Execution History Table (Audit Trail)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.schedule_execution_history (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Schedule reference
    tenant_schedule_id UUID NOT NULL,

    -- Execution metadata
    executed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    duration_ms INTEGER,

    -- Status (pattern from import_jobs)
    status VARCHAR(20) NOT NULL DEFAULT 'triggered' CHECK (status IN ('triggered', 'processing', 'completed', 'failed')),

    -- Progress tracking (pattern from import_jobs)
    items_processed INTEGER NOT NULL DEFAULT 0,
    items_successful INTEGER NOT NULL DEFAULT 0,
    items_failed INTEGER NOT NULL DEFAULT 0,

    -- Error tracking (pattern from import_jobs validation_errors)
    error_message TEXT,
    execution_errors JSONB DEFAULT '[]',

    -- Event reference
    event_id UUID,
    event_type VARCHAR(255),

    -- Metadata
    metadata JSONB DEFAULT '{}',

    -- Foreign key constraints
    CONSTRAINT fk_schedule_execution_tenant_schedule
        FOREIGN KEY (tenant_schedule_id)
        REFERENCES messaging.tenant_schedules(id)
        ON DELETE CASCADE,

    -- Business rules
    CONSTRAINT chk_schedule_execution_status
        CHECK (status IN ('triggered', 'processing', 'completed', 'failed')),

    CONSTRAINT chk_schedule_execution_items
        CHECK (items_processed >= 0 AND items_successful >= 0 AND items_failed >= 0),

    CONSTRAINT chk_schedule_execution_items_sum
        CHECK (items_processed >= (items_successful + items_failed)),

    CONSTRAINT chk_schedule_execution_duration
        CHECK (completed_at IS NULL OR completed_at >= executed_at)
);

-- Indexes for execution history
CREATE INDEX IF NOT EXISTS idx_schedule_execution_tenant_schedule_id
    ON messaging.schedule_execution_history(tenant_schedule_id);

CREATE INDEX IF NOT EXISTS idx_schedule_execution_status
    ON messaging.schedule_execution_history(status);

CREATE INDEX IF NOT EXISTS idx_schedule_execution_executed_at
    ON messaging.schedule_execution_history(executed_at DESC);

CREATE INDEX IF NOT EXISTS idx_schedule_execution_event_id
    ON messaging.schedule_execution_history(event_id)
    WHERE event_id IS NOT NULL;

-- Composite index for common queries
CREATE INDEX IF NOT EXISTS idx_schedule_execution_tenant_schedule_executed
    ON messaging.schedule_execution_history(tenant_schedule_id, executed_at DESC);

-- Table comment
COMMENT ON TABLE messaging.schedule_execution_history IS
    'Audit trail of all schedule executions. Records execution time, status, progress, and errors for troubleshooting and analytics.';

-- ============================================================================
-- 4. Updated At Trigger Function (if not exists)
-- ============================================================================

-- Create updated_at trigger function if it doesn't exist
-- +goose StatementBegin
DO $outer$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_proc p
        JOIN pg_namespace n ON p.pronamespace = n.oid
        WHERE n.nspname = 'messaging' AND p.proname = 'update_updated_at_column'
    ) THEN
        CREATE FUNCTION messaging.update_updated_at_column()
        RETURNS TRIGGER AS $func$
        BEGIN
            NEW.updated_at = NOW();
            RETURN NEW;
        END;
        $func$ LANGUAGE plpgsql;
    END IF;
END
$outer$;
-- +goose StatementEnd

-- ============================================================================
-- 5. Triggers for Updated At
-- ============================================================================

-- Trigger for schedule_definitions
DROP TRIGGER IF EXISTS trigger_schedule_definitions_updated_at ON messaging.schedule_definitions;
CREATE TRIGGER trigger_schedule_definitions_updated_at
    BEFORE UPDATE ON messaging.schedule_definitions
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- Trigger for tenant_schedules
DROP TRIGGER IF EXISTS trigger_tenant_schedules_updated_at ON messaging.tenant_schedules;
CREATE TRIGGER trigger_tenant_schedules_updated_at
    BEFORE UPDATE ON messaging.tenant_schedules
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- +goose Down

-- ============================================================================
-- Rollback: Drop in reverse order
-- ============================================================================

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_tenant_schedules_updated_at ON messaging.tenant_schedules;
DROP TRIGGER IF EXISTS trigger_schedule_definitions_updated_at ON messaging.schedule_definitions;

-- Drop trigger function (only if no other tables use it)
-- Note: We don't drop the function as other tables might use it

-- Drop indexes for schedule_execution_history
DROP INDEX IF EXISTS messaging.idx_schedule_execution_tenant_schedule_executed;
DROP INDEX IF EXISTS messaging.idx_schedule_execution_event_id;
DROP INDEX IF EXISTS messaging.idx_schedule_execution_executed_at;
DROP INDEX IF EXISTS messaging.idx_schedule_execution_status;
DROP INDEX IF EXISTS messaging.idx_schedule_execution_tenant_schedule_id;

-- Drop schedule_execution_history table
DROP TABLE IF EXISTS messaging.schedule_execution_history;

-- Drop indexes for tenant_schedules
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_deleted_at;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_created_at;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_tenant_status;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_next_run;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_active;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_status;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_definition_id;
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_tenant_id;

-- Drop tenant_schedules table
DROP TABLE IF EXISTS messaging.tenant_schedules;

-- Drop indexes for schedule_definitions
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_active;
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_category;
DROP INDEX IF EXISTS messaging.idx_schedule_definitions_type;

-- Drop schedule_definitions table
DROP TABLE IF EXISTS messaging.schedule_definitions;

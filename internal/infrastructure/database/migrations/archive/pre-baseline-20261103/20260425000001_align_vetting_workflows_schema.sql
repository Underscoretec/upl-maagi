-- +goose Up
-- Migration: Align vetting_workflows table with expanded VettingWorkflow domain model
-- Purpose: The Go domain model was upgraded with workflow orchestration fields
--          but the table was never updated. This adds all missing columns.
-- Date: 2026-04-25

-- Core workflow fields
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS workflow_name VARCHAR(255) NOT NULL DEFAULT '',
ADD COLUMN IF NOT EXISTS workflow_type VARCHAR(30) NOT NULL DEFAULT 'standard',
ADD COLUMN IF NOT EXISTS status VARCHAR(30) NOT NULL DEFAULT 'pending',
ADD COLUMN IF NOT EXISTS auto_approve BOOLEAN NOT NULL DEFAULT false,
ADD COLUMN IF NOT EXISTS requires_manual_review BOOLEAN NOT NULL DEFAULT true;

-- Verification steps (JSONB array of step objects)
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS verification_steps JSONB DEFAULT '[]',
ADD COLUMN IF NOT EXISTS completed_steps INTEGER NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS total_steps INTEGER NOT NULL DEFAULT 0;

-- Scoring
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS overall_score DOUBLE PRECISION NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS score_breakdown JSONB DEFAULT '{}',
ADD COLUMN IF NOT EXISTS pass_threshold DOUBLE PRECISION NOT NULL DEFAULT 70;

-- Results (JSONB object with nested verification results)
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS results JSONB DEFAULT '{}';

-- Failure tracking
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS failure_reasons JSONB DEFAULT '[]',
ADD COLUMN IF NOT EXISTS warnings JSONB DEFAULT '[]',
ADD COLUMN IF NOT EXISTS critical_issues JSONB DEFAULT '[]';

-- External integration
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS external_providers JSONB DEFAULT '[]',
ADD COLUMN IF NOT EXISTS api_calls_log JSONB DEFAULT '[]';

-- Manual review
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS manual_review_required BOOLEAN NOT NULL DEFAULT false,
ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS reviewed_by UUID,
ADD COLUMN IF NOT EXISTS review_notes TEXT,
ADD COLUMN IF NOT EXISTS review_decision VARCHAR(20);

-- Retry and error handling
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS retry_count INTEGER NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS max_retries INTEGER NOT NULL DEFAULT 3,
ADD COLUMN IF NOT EXISTS last_error TEXT,
ADD COLUMN IF NOT EXISTS error_details JSONB;

-- Duration tracking (stored as bigint nanoseconds, matching Go time.Duration)
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS estimated_duration BIGINT,
ADD COLUMN IF NOT EXISTS actual_duration BIGINT;

-- Missing audit fields from Entity/AggregateRoot
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
ADD COLUMN IF NOT EXISTS updated_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000001';

COMMENT ON TABLE rental.vetting_workflows IS 'Expanded vetting workflow with orchestration, scoring, and verification step tracking';

-- Ensure INSERT, UPDATE, DELETE RLS policies exist.
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'rental'
          AND tablename  = 'vetting_workflows'
          AND policyname = 'tenant_insert'
    ) THEN
        CREATE POLICY tenant_insert ON rental.vetting_workflows
            FOR INSERT WITH CHECK (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'rental'
          AND tablename  = 'vetting_workflows'
          AND policyname = 'tenant_update'
    ) THEN
        CREATE POLICY tenant_update ON rental.vetting_workflows
            FOR UPDATE USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'rental'
          AND tablename  = 'vetting_workflows'
          AND policyname = 'tenant_delete'
    ) THEN
        CREATE POLICY tenant_delete ON rental.vetting_workflows
            FOR DELETE USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP POLICY IF EXISTS tenant_delete ON rental.vetting_workflows;
DROP POLICY IF EXISTS tenant_update ON rental.vetting_workflows;
DROP POLICY IF EXISTS tenant_insert ON rental.vetting_workflows;

ALTER TABLE rental.vetting_workflows
DROP COLUMN IF EXISTS workflow_name,
DROP COLUMN IF EXISTS workflow_type,
DROP COLUMN IF EXISTS status,
DROP COLUMN IF EXISTS auto_approve,
DROP COLUMN IF EXISTS requires_manual_review,
DROP COLUMN IF EXISTS verification_steps,
DROP COLUMN IF EXISTS completed_steps,
DROP COLUMN IF EXISTS total_steps,
DROP COLUMN IF EXISTS overall_score,
DROP COLUMN IF EXISTS score_breakdown,
DROP COLUMN IF EXISTS pass_threshold,
DROP COLUMN IF EXISTS results,
DROP COLUMN IF EXISTS failure_reasons,
DROP COLUMN IF EXISTS warnings,
DROP COLUMN IF EXISTS critical_issues,
DROP COLUMN IF EXISTS external_providers,
DROP COLUMN IF EXISTS api_calls_log,
DROP COLUMN IF EXISTS manual_review_required,
DROP COLUMN IF EXISTS reviewed_at,
DROP COLUMN IF EXISTS reviewed_by,
DROP COLUMN IF EXISTS review_notes,
DROP COLUMN IF EXISTS review_decision,
DROP COLUMN IF EXISTS retry_count,
DROP COLUMN IF EXISTS max_retries,
DROP COLUMN IF EXISTS last_error,
DROP COLUMN IF EXISTS error_details,
DROP COLUMN IF EXISTS estimated_duration,
DROP COLUMN IF EXISTS actual_duration,
DROP COLUMN IF EXISTS created_at,
DROP COLUMN IF EXISTS updated_by;

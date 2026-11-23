-- +goose Up
-- +goose StatementBegin
-- Migration: Add version column for optimistic locking
-- Purpose: Enable optimistic locking on all AggregateRoot entities in rental module
-- Date: 2025-10-31

-- Add version column to prospects table
ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0;

-- Add version column to vetting_workflows table
ALTER TABLE rental.vetting_workflows
ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0;

-- Add version column to renter_activations table
ALTER TABLE rental.renter_activations
ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0;

-- Add version column to bulk_import_jobs table
ALTER TABLE rental.bulk_import_jobs
ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0;

-- Add descriptive comments
COMMENT ON COLUMN rental.prospects.version IS 'Optimistic locking version counter';
COMMENT ON COLUMN rental.vetting_workflows.version IS 'Optimistic locking version counter';
COMMENT ON COLUMN rental.renter_activations.version IS 'Optimistic locking version counter';
COMMENT ON COLUMN rental.bulk_import_jobs.version IS 'Optimistic locking version counter';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove version columns
ALTER TABLE rental.bulk_import_jobs DROP COLUMN IF EXISTS version;
ALTER TABLE rental.renter_activations DROP COLUMN IF EXISTS version;
ALTER TABLE rental.vetting_workflows DROP COLUMN IF EXISTS version;
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS version;

-- +goose StatementEnd

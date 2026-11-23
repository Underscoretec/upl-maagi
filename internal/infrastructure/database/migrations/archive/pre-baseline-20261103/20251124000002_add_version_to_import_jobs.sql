-- +goose Up
-- +goose StatementBegin
-- Migration: Add version column to import_jobs for optimistic locking
-- Purpose: Enable optimistic locking on ImportJob aggregate root
-- Date: 2025-11-24

-- Add version column to import_jobs table
ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 0;

-- Add descriptive comment
COMMENT ON COLUMN import_management.import_jobs.version IS 'Optimistic locking version counter';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove version column
ALTER TABLE import_management.import_jobs DROP COLUMN IF EXISTS version;

-- +goose StatementEnd

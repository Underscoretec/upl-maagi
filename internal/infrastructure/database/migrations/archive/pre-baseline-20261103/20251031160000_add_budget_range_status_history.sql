-- +goose Up
-- +goose StatementBegin
-- Migration: Add budget_range and status_history columns to prospects
-- Purpose: Match domain model expectations for JSONB columns
-- Date: 2025-10-31

-- Add budget_range column as JSONB
ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS budget_range JSONB NOT NULL DEFAULT '{}';

-- Add status_history column as JSONB
ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS status_history JSONB NOT NULL DEFAULT '[]';

-- Migrate existing budget data to budget_range JSONB
UPDATE rental.prospects
SET budget_range = jsonb_build_object(
    'min_amount', COALESCE(budget_min, 0),
    'max_amount', COALESCE(budget_max, 0),
    'currency', COALESCE(currency, 'XOF')
)
WHERE budget_range = '{}' AND (budget_min IS NOT NULL OR budget_max IS NOT NULL);

-- Add descriptive comments
COMMENT ON COLUMN rental.prospects.budget_range IS 'Budget range as JSONB with min_amount, max_amount, and currency';
COMMENT ON COLUMN rental.prospects.status_history IS 'Array of status transitions with timestamps and metadata';

-- Add GIN indexes for JSONB columns
CREATE INDEX IF NOT EXISTS idx_prospects_budget_range
ON rental.prospects USING GIN (budget_range);

CREATE INDEX IF NOT EXISTS idx_prospects_status_history
ON rental.prospects USING GIN (status_history);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes and columns
DROP INDEX IF EXISTS rental.idx_prospects_status_history;
DROP INDEX IF EXISTS rental.idx_prospects_budget_range;
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS status_history;
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS budget_range;

-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin

-- Add missing version column to invoices table for aggregate root versioning
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Add missing external_id column for external system integration
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS external_id VARCHAR(255);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_invoices_version ON financial.invoices(version);
CREATE INDEX IF NOT EXISTS idx_invoices_external_id ON financial.invoices(external_id) WHERE external_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes and columns
DROP INDEX IF EXISTS financial.idx_invoices_external_id;
DROP INDEX IF EXISTS financial.idx_invoices_version;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS external_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS version;

-- +goose StatementEnd
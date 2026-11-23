-- +goose Up
-- +goose StatementBegin
-- Add missing version column to owners table for optimistic locking
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Create index for version column (useful for optimistic locking queries)
CREATE INDEX IF NOT EXISTS idx_owners_version ON owner.owners(version);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove version column and index
DROP INDEX IF EXISTS owner.idx_owners_version;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS version;
-- +goose StatementEnd
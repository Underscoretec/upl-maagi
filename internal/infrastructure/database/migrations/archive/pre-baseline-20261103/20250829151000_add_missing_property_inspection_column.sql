-- +goose Up
-- +goose StatementBegin
-- Add missing inspection column to properties table

ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS last_inspection_at TIMESTAMP;

-- Create index for commonly queried column
CREATE INDEX IF NOT EXISTS idx_properties_last_inspection_at ON property.properties(last_inspection_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove inspection column

DROP INDEX IF EXISTS property.idx_properties_last_inspection_at;
ALTER TABLE property.properties DROP COLUMN IF EXISTS last_inspection_at;
-- +goose StatementEnd
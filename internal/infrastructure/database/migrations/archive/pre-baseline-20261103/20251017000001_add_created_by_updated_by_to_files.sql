-- +goose Up
-- +goose StatementBegin

-- Add missing created_by and updated_by columns to files.files table
-- These are required by the AggregateRoot.Entity structure

ALTER TABLE files.files 
ADD COLUMN created_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
ADD COLUMN updated_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

-- Update the default values to use uploaded_by for existing records
UPDATE files.files 
SET created_by = uploaded_by, 
    updated_by = uploaded_by 
WHERE created_by = '00000000-0000-0000-0000-000000000000';

-- Remove the default values after updating existing records
ALTER TABLE files.files 
ALTER COLUMN created_by DROP DEFAULT,
ALTER COLUMN updated_by DROP DEFAULT;

-- Add indexes for the new columns for performance
CREATE INDEX IF NOT EXISTS idx_files_created_by ON files.files(created_by);
CREATE INDEX IF NOT EXISTS idx_files_updated_by ON files.files(updated_by);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the created_by and updated_by columns
DROP INDEX IF EXISTS idx_files_created_by;
DROP INDEX IF EXISTS idx_files_updated_by;

ALTER TABLE files.files 
DROP COLUMN IF EXISTS created_by,
DROP COLUMN IF EXISTS updated_by;

-- +goose StatementEnd
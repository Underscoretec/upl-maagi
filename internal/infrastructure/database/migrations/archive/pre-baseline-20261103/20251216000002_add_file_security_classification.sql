-- +goose Up
-- Migration: Add security classification column to files table
-- Purpose: Enable explicit user-defined security classification with override capability
-- Date: 2024-12-16
--
-- This migration adds a security_classification column that allows users to explicitly
-- set the security level of a file, overriding the automatic category-based classification.

-- +goose StatementBegin
-- Add security classification column to files table
-- Values: 'auto' (use category-based), 'standard', 'sensitive', 'highly_sensitive'
ALTER TABLE files.files
    ADD COLUMN IF NOT EXISTS security_classification VARCHAR(20) DEFAULT 'auto',
    ADD COLUMN IF NOT EXISTS classification_reason TEXT,
    ADD COLUMN IF NOT EXISTS classification_set_by UUID,
    ADD COLUMN IF NOT EXISTS classification_set_at TIMESTAMP WITH TIME ZONE;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add comments for documentation
COMMENT ON COLUMN files.files.security_classification
    IS 'Security classification: auto (category-based), standard, sensitive, highly_sensitive. User can override auto.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN files.files.classification_reason
    IS 'Reason for manual classification override, if applicable.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN files.files.classification_set_by
    IS 'UUID of the user who set the classification (NULL for auto classification).';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN files.files.classification_set_at
    IS 'Timestamp when the classification was set/overridden.';
-- +goose StatementEnd

-- +goose StatementBegin
-- Add check constraint for valid classification values
ALTER TABLE files.files
    ADD CONSTRAINT chk_files_security_classification
    CHECK (security_classification IS NULL OR security_classification IN ('auto', 'standard', 'sensitive', 'highly_sensitive'));
-- +goose StatementEnd

-- +goose StatementBegin
-- Create index for finding files by security classification
CREATE INDEX IF NOT EXISTS idx_files_security_classification
    ON files.files(security_classification)
    WHERE security_classification IS NOT NULL AND security_classification != 'auto';
-- +goose StatementEnd

-- +goose StatementBegin
-- Create index for finding highly sensitive files that need encryption
CREATE INDEX IF NOT EXISTS idx_files_highly_sensitive_unencrypted
    ON files.files(security_classification)
    WHERE security_classification = 'highly_sensitive' AND (is_encrypted = false OR is_encrypted IS NULL);
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DROP INDEX IF EXISTS files.idx_files_highly_sensitive_unencrypted;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS files.idx_files_security_classification;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE files.files
    DROP CONSTRAINT IF EXISTS chk_files_security_classification;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE files.files
    DROP COLUMN IF EXISTS classification_set_at,
    DROP COLUMN IF EXISTS classification_set_by,
    DROP COLUMN IF EXISTS classification_reason,
    DROP COLUMN IF EXISTS security_classification;
-- +goose StatementEnd

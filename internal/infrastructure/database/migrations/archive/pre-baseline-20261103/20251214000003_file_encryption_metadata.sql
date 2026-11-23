-- +goose Up
-- +goose StatementBegin
-- Migration: Add file encryption metadata columns
-- Purpose: Support encrypted document storage for sensitive files
-- Date: 2024-12-14

-- Add encryption metadata columns to files table
ALTER TABLE files.files
ADD COLUMN IF NOT EXISTS is_encrypted BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS encryption_iv TEXT,
ADD COLUMN IF NOT EXISTS encryption_key_version INTEGER,
ADD COLUMN IF NOT EXISTS encryption_algorithm TEXT,
ADD COLUMN IF NOT EXISTS original_file_size BIGINT;

-- Add comments for documentation
COMMENT ON COLUMN files.files.is_encrypted IS 'Whether the file content is encrypted at rest';
COMMENT ON COLUMN files.files.encryption_iv IS 'Base64-encoded initialization vector for AES encryption';
COMMENT ON COLUMN files.files.encryption_key_version IS 'Version of the encryption key used';
COMMENT ON COLUMN files.files.encryption_algorithm IS 'Encryption algorithm used (e.g., AES-256-CTR)';
COMMENT ON COLUMN files.files.original_file_size IS 'Original file size before encryption (bytes)';

-- Create index for finding unencrypted sensitive files (for migration)
CREATE INDEX IF NOT EXISTS idx_files_encryption_pending
ON files.files(file_category)
WHERE is_encrypted = false
AND file_category IN (
    'owner_document',
    'tenant_document',
    'financial_document',
    'contract_document',
    'legal_document',
    'user_document',
    'lease_document'
);

-- Create index for files by encryption status
CREATE INDEX IF NOT EXISTS idx_files_is_encrypted
ON files.files(is_encrypted)
WHERE is_encrypted = true;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove encryption metadata columns

DROP INDEX IF EXISTS files.idx_files_encryption_pending;
DROP INDEX IF EXISTS files.idx_files_is_encrypted;

ALTER TABLE files.files
DROP COLUMN IF EXISTS is_encrypted,
DROP COLUMN IF EXISTS encryption_iv,
DROP COLUMN IF EXISTS encryption_key_version,
DROP COLUMN IF EXISTS encryption_algorithm,
DROP COLUMN IF EXISTS original_file_size;

-- +goose StatementEnd

-- +goose Up
-- Migration: Add encrypted columns for sensitive owner data
-- Purpose: Support field-level encryption for PII and financial data
-- Date: 2024-12-14
--
-- This migration adds encrypted columns alongside existing plaintext columns.
-- The plaintext columns will be removed in a subsequent migration after data
-- has been successfully encrypted and verified.

-- +goose StatementBegin
-- Add encrypted columns to owner_financial_accounts
-- Keep original columns during migration period for data backfill
ALTER TABLE owner.owner_financial_accounts
    ADD COLUMN IF NOT EXISTS account_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS iban_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS swift_code_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS routing_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS encryption_key_version INTEGER;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for key version (used for key rotation queries)
CREATE INDEX IF NOT EXISTS idx_owner_financial_accounts_key_version
    ON owner.owner_financial_accounts (encryption_key_version)
    WHERE encryption_key_version IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add encrypted columns to owners table for identity documents
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS passport_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS national_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS tax_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS identity_key_version INTEGER;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for owner identity key version
CREATE INDEX IF NOT EXISTS idx_owners_identity_key_version
    ON owner.owners (identity_key_version)
    WHERE identity_key_version IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add column comments for documentation
COMMENT ON COLUMN owner.owner_financial_accounts.account_number_encrypted
    IS 'AES-256-GCM encrypted account number stored as JSON. See KeyProvider for decryption.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN owner.owner_financial_accounts.encryption_key_version
    IS 'Key version used for encryption (supports key rotation). NULL indicates plaintext.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN owner.owners.passport_number_encrypted
    IS 'AES-256-GCM encrypted passport number stored as JSON.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN owner.owners.national_id_encrypted
    IS 'AES-256-GCM encrypted national ID number stored as JSON.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN owner.owners.tax_id_encrypted
    IS 'AES-256-GCM encrypted tax ID stored as JSON.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN owner.owners.identity_key_version
    IS 'Key version used for identity field encryption (supports key rotation). NULL indicates plaintext.';
-- +goose StatementEnd

-- +goose StatementBegin
-- Add encryption_status enum type if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'encryption_status') THEN
        CREATE TYPE owner.encryption_status AS ENUM ('plaintext', 'encrypted', 'migrating');
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add data_encryption_status column to track encryption migration progress
ALTER TABLE owner.owner_financial_accounts
    ADD COLUMN IF NOT EXISTS data_encryption_status VARCHAR(20) DEFAULT 'plaintext';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS data_encryption_status VARCHAR(20) DEFAULT 'plaintext';
-- +goose StatementEnd

-- +goose StatementBegin
-- Create encryption audit table for tracking encryption operations
CREATE TABLE IF NOT EXISTS owner.encryption_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    operation VARCHAR(50) NOT NULL, -- 'encrypt', 'decrypt', 're-encrypt', 'key_rotation'
    key_version INTEGER,
    previous_key_version INTEGER,
    status VARCHAR(20) NOT NULL, -- 'success', 'failed'
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Add indexes for encryption audit queries
CREATE INDEX IF NOT EXISTS idx_encryption_audit_tenant_table
    ON owner.encryption_audit (tenant_id, table_name);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_encryption_audit_created_at
    ON owner.encryption_audit (created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_encryption_audit_status
    ON owner.encryption_audit (status)
    WHERE status = 'failed';
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_encryption_audit_status;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_encryption_audit_created_at;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_encryption_audit_tenant_table;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS owner.encryption_audit;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    DROP COLUMN IF EXISTS data_encryption_status;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owner_financial_accounts
    DROP COLUMN IF EXISTS data_encryption_status;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_owners_identity_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_owner_financial_accounts_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    DROP COLUMN IF EXISTS passport_number_encrypted,
    DROP COLUMN IF EXISTS national_id_encrypted,
    DROP COLUMN IF EXISTS tax_id_encrypted,
    DROP COLUMN IF EXISTS identity_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owner_financial_accounts
    DROP COLUMN IF EXISTS account_number_encrypted,
    DROP COLUMN IF EXISTS iban_encrypted,
    DROP COLUMN IF EXISTS swift_code_encrypted,
    DROP COLUMN IF EXISTS routing_number_encrypted,
    DROP COLUMN IF EXISTS encryption_key_version;
-- +goose StatementEnd

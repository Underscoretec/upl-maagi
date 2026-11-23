-- +goose Up
-- Migration: Add encrypted columns for sensitive renter identity data
-- Purpose: Support field-level encryption for renter PII (passport, national ID)
-- Date: 2024-12-16
--
-- This migration adds encrypted columns alongside existing plaintext columns.
-- The plaintext columns will be retained during the migration period for data backfill.
-- Following the same pattern as owner.owners identity encryption.

-- +goose StatementBegin
-- Add encrypted columns to renter_profiles table for identity documents
-- Keep original columns (id_type, id_number, id_expiry_date) during migration period
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS passport_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS national_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS identity_key_version INTEGER,
    ADD COLUMN IF NOT EXISTS data_encryption_status VARCHAR(20) DEFAULT 'plaintext';
-- +goose StatementEnd

-- +goose StatementBegin
-- Add ID issuing country (ISO 3166-1 alpha-3)
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS id_issuing_country VARCHAR(3);
-- +goose StatementEnd

-- +goose StatementBegin
-- Add ID issue date for complete document tracking
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS id_issue_date DATE;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add ID verification tracking columns
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS id_verification_status VARCHAR(20) DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS id_verified_by UUID,
    ADD COLUMN IF NOT EXISTS id_verified_at TIMESTAMP WITH TIME ZONE;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for identity key version (used for key rotation queries)
CREATE INDEX IF NOT EXISTS idx_renter_profiles_identity_key_version
    ON rental.renter_profiles (identity_key_version)
    WHERE identity_key_version IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for verification status queries
CREATE INDEX IF NOT EXISTS idx_renter_profiles_id_verification_status
    ON rental.renter_profiles (id_verification_status)
    WHERE id_verification_status IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add column comments for documentation
COMMENT ON COLUMN rental.renter_profiles.passport_number_encrypted
    IS 'AES-256-GCM encrypted passport number stored as JSON. See KeyProvider for decryption.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.national_id_encrypted
    IS 'AES-256-GCM encrypted national ID number stored as JSON.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.identity_key_version
    IS 'Key version used for identity field encryption (supports key rotation). NULL indicates plaintext.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.data_encryption_status
    IS 'Encryption status for identity fields: plaintext, migrating, encrypted.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.id_issuing_country
    IS 'ISO 3166-1 alpha-3 country code of the ID issuing authority (e.g., CIV, FRA, USA).';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.id_issue_date
    IS 'Date when the identity document was issued.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.id_verification_status
    IS 'Status of identity verification: pending, verified, rejected, expired.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.id_verified_by
    IS 'UUID of the user who verified the identity document.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.renter_profiles.id_verified_at
    IS 'Timestamp when the identity was verified.';
-- +goose StatementEnd

-- +goose StatementBegin
-- Add check constraint for verification status values
ALTER TABLE rental.renter_profiles
    ADD CONSTRAINT chk_renter_profiles_id_verification_status
    CHECK (id_verification_status IS NULL OR id_verification_status IN ('pending', 'verified', 'rejected', 'expired'));
-- +goose StatementEnd

-- +goose StatementBegin
-- Add check constraint for encryption status values
ALTER TABLE rental.renter_profiles
    ADD CONSTRAINT chk_renter_profiles_data_encryption_status
    CHECK (data_encryption_status IS NULL OR data_encryption_status IN ('plaintext', 'migrating', 'encrypted'));
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
-- Remove check constraints
ALTER TABLE rental.renter_profiles
    DROP CONSTRAINT IF EXISTS chk_renter_profiles_data_encryption_status;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renter_profiles
    DROP CONSTRAINT IF EXISTS chk_renter_profiles_id_verification_status;
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove indexes
DROP INDEX IF EXISTS rental.idx_renter_profiles_id_verification_status;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS rental.idx_renter_profiles_identity_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove added columns
ALTER TABLE rental.renter_profiles
    DROP COLUMN IF EXISTS id_verified_at,
    DROP COLUMN IF EXISTS id_verified_by,
    DROP COLUMN IF EXISTS id_verification_status,
    DROP COLUMN IF EXISTS id_issue_date,
    DROP COLUMN IF EXISTS id_issuing_country,
    DROP COLUMN IF EXISTS data_encryption_status,
    DROP COLUMN IF EXISTS identity_key_version,
    DROP COLUMN IF EXISTS national_id_encrypted,
    DROP COLUMN IF EXISTS passport_number_encrypted;
-- +goose StatementEnd

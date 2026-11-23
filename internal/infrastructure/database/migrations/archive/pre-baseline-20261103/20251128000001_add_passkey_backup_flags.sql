-- +goose Up
-- Migration: Add WebAuthn Level 2 backup flags to passkey_credentials
-- Purpose: Support Backup Eligible (BE) and Backup State (BS) flags for go-webauthn v0.15+
-- Date: 2025-11-28

-- Add backup_eligible column (BE flag - indicates if credential can be backed up)
ALTER TABLE auth.passkey_credentials
ADD COLUMN IF NOT EXISTS backup_eligible BOOLEAN NOT NULL DEFAULT false;

-- Add backup_state column (BS flag - indicates if credential is currently backed up)
ALTER TABLE auth.passkey_credentials
ADD COLUMN IF NOT EXISTS backup_state BOOLEAN NOT NULL DEFAULT false;

-- Add comments for documentation
COMMENT ON COLUMN auth.passkey_credentials.backup_eligible IS 'WebAuthn BE flag: indicates if authenticator supports credential backup (e.g., iCloud Keychain, 1Password)';
COMMENT ON COLUMN auth.passkey_credentials.backup_state IS 'WebAuthn BS flag: indicates if credential is currently backed up to cloud sync';

-- Update existing credentials to have backup_eligible=true to fix login for passkeys
-- created before this migration (iCloud/cloud-backed passkeys report BE=true during login)
UPDATE auth.passkey_credentials
SET backup_eligible = true, backup_state = true
WHERE backup_eligible = false;

-- +goose Down
ALTER TABLE auth.passkey_credentials DROP COLUMN IF EXISTS backup_eligible;
ALTER TABLE auth.passkey_credentials DROP COLUMN IF EXISTS backup_state;

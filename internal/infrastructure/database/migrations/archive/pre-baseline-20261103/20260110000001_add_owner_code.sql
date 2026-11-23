-- +goose Up
-- +goose StatementBegin

-- Add owner_code column for human-readable owner identification
-- Format: P-XXXXX (language-neutral prefix, 5 alphanumeric chars)
-- P = Proprietor (EN) / Propriétaire (FR) / Propietario (ES)

ALTER TABLE owner.owners
ADD COLUMN IF NOT EXISTS owner_code VARCHAR(20),
ADD COLUMN IF NOT EXISTS owner_code_version INT DEFAULT 1;

-- Unique constraint per tenant (excluding soft-deleted records)
CREATE UNIQUE INDEX IF NOT EXISTS idx_owners_code_tenant
ON owner.owners(tenant_id, owner_code)
WHERE owner_code IS NOT NULL AND deleted_at IS NULL;

-- Index for fast lookups by owner_code
CREATE INDEX IF NOT EXISTS idx_owners_code_lookup
ON owner.owners(owner_code)
WHERE owner_code IS NOT NULL;

-- Add comment for documentation
COMMENT ON COLUMN owner.owners.owner_code IS 'Human-readable owner code (format: P-XXXXX). Used for imports and external references.';
COMMENT ON COLUMN owner.owners.owner_code_version IS 'Version of the owner code format used (default: 1)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS owner.idx_owners_code_lookup;
DROP INDEX IF EXISTS owner.idx_owners_code_tenant;

ALTER TABLE owner.owners
DROP COLUMN IF EXISTS owner_code_version,
DROP COLUMN IF EXISTS owner_code;

-- +goose StatementEnd

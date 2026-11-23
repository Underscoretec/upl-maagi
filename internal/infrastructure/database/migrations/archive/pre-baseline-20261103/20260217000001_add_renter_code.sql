-- +goose Up
-- Migration: Add renter_code to rental.renters
-- Purpose: Add human-friendly renter identifier (format: R-XXXXX), similar to owner code
-- Date: 2026-02-17

ALTER TABLE rental.renters
ADD COLUMN IF NOT EXISTS renter_code VARCHAR(20),
ADD COLUMN IF NOT EXISTS renter_code_version INT DEFAULT 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_renters_renter_code
ON rental.renters(renter_code) WHERE renter_code IS NOT NULL;

COMMENT ON COLUMN rental.renters.renter_code IS 'Human-friendly renter identifier (format: R-XXXXX)';
COMMENT ON COLUMN rental.renters.renter_code_version IS 'Version counter for renter code generation';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_renters_renter_code;
ALTER TABLE rental.renters
DROP COLUMN IF EXISTS renter_code_version,
DROP COLUMN IF EXISTS renter_code;

-- +goose Up
-- Migration: Add id_verification_status to owners table
-- Purpose: Track government ID verification status separately from profile verification
-- Date: 2026-04-04

ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS id_verification_status VARCHAR(20) DEFAULT 'pending';

CREATE INDEX IF NOT EXISTS idx_owners_id_verification_status ON owner.owners(id_verification_status);

COMMENT ON COLUMN owner.owners.id_verification_status IS 'Government ID verification: pending, verified, rejected, expired';

-- +goose Down
DROP INDEX IF EXISTS owner.idx_owners_id_verification_status;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS id_verification_status;

-- +goose Up
-- Migration: Add lease_id column to rental.prospects
-- Purpose: When a prospect transitions to lease_created, a draft lease is auto-created
--          and linked via this column. Used by downstream steps (payment, conversion).
-- Date: 2026-04-26

ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS lease_id UUID;

CREATE INDEX IF NOT EXISTS idx_prospects_lease_id
ON rental.prospects (lease_id) WHERE lease_id IS NOT NULL;

COMMENT ON COLUMN rental.prospects.lease_id IS 'FK to rental.leases — set when a draft lease is auto-created at the lease_created stage';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_prospects_lease_id;

ALTER TABLE rental.prospects
DROP COLUMN IF EXISTS lease_id;

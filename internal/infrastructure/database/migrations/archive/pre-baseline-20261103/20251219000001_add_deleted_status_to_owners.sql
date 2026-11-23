-- Migration: Add 'deleted' status to owners table check constraint
-- Purpose: Allow soft delete functionality for owners
--
-- Status meanings:
--   active    - Owner is currently active and operational
--   inactive  - Owner is temporarily not active (may return, data retained for reference)
--   suspended - Owner account is temporarily suspended due to issues
--   deleted   - Soft-deleted (explicitly removed, excluded from queries)
--
-- Date: 2024-12-19

-- +goose Up

-- Drop the existing constraint
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_status_check;

-- Add the updated constraint with 'deleted' status
ALTER TABLE owner.owners ADD CONSTRAINT owners_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'deleted'));

COMMENT ON CONSTRAINT owners_status_check ON owner.owners IS
'Valid owner statuses: active (operational), inactive (temporarily not active), suspended (issues), deleted (soft-deleted).';

-- +goose Down

-- Revert to original constraint (note: this will fail if any rows have status='deleted')
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_status_check;

ALTER TABLE owner.owners ADD CONSTRAINT owners_status_check
CHECK (status IN ('active', 'inactive', 'suspended'));

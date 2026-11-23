-- +goose Up
-- +goose StatementBegin
-- Migration: Lease references Renter.ID instead of User.ID
-- Purpose: Fix architectural flaw - Lease should reference Renter entity
-- Part of: Renter terminology & architecture refactor
-- Date: 2025-12-17

-- Step 1: Add renter_id column
ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS renter_id UUID;

-- Step 2: Populate renter_id from existing renter_profile_id
-- The lease already has renter_profile_id from earlier migration
UPDATE rental.leases l
SET renter_id = l.renter_profile_id
WHERE l.renter_id IS NULL AND l.renter_profile_id IS NOT NULL;

-- Step 3: For any remaining leases without renter_id, try to find renter by matching tenant_id
-- This handles edge cases where renter_profile_id may be null
UPDATE rental.leases l
SET renter_id = r.id
FROM rental.renters r
WHERE l.renter_id IS NULL
  AND l.tenant_id = r.tenant_id
  AND r.id = (SELECT id FROM rental.renters WHERE tenant_id = l.tenant_id LIMIT 1);

-- Step 4: Add NOT NULL constraint after population (if there's data)
DO $$
BEGIN
    -- Only add NOT NULL if all existing rows have renter_id
    IF NOT EXISTS (SELECT 1 FROM rental.leases WHERE renter_id IS NULL) OR
       NOT EXISTS (SELECT 1 FROM rental.leases) THEN
        ALTER TABLE rental.leases ALTER COLUMN renter_id SET NOT NULL;
    ELSE
        RAISE NOTICE 'Some leases still have NULL renter_id - manual data fix required';
    END IF;
END $$;

-- Step 5: Add foreign key constraint
ALTER TABLE rental.leases
    ADD CONSTRAINT fk_leases_renter
    FOREIGN KEY (renter_id)
    REFERENCES rental.renters(id)
    ON DELETE RESTRICT;

-- Step 6: Create index for renter_id
CREATE INDEX IF NOT EXISTS idx_leases_renter ON rental.leases(renter_id);

-- Step 7: Drop old renter_profile_id column (now redundant)
DROP INDEX IF EXISTS rental.idx_leases_renter_profile;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS renter_profile_id;

-- Step 8: Add comment
COMMENT ON COLUMN rental.leases.renter_id IS 'Foreign key to rental.renters - the renter for this lease';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Restore renter_profile_id column

-- Add back renter_profile_id column
ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS renter_profile_id UUID;

-- Copy data from renter_id
UPDATE rental.leases SET renter_profile_id = renter_id WHERE renter_profile_id IS NULL;

-- Create index for restored column
CREATE INDEX IF NOT EXISTS idx_leases_renter_profile ON rental.leases(renter_profile_id);

-- Drop foreign key constraint
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_renter;

-- Drop renter_id index
DROP INDEX IF EXISTS rental.idx_leases_renter;

-- Drop renter_id column
ALTER TABLE rental.leases DROP COLUMN IF EXISTS renter_id;

-- +goose StatementEnd

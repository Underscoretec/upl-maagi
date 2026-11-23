-- +goose Up
-- Migration: Make renter_id nullable for draft leases
-- Purpose: Allow creating lease drafts without an assigned renter
-- Date: 2026-01-01

-- Step 1: Drop the existing foreign key constraint
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_renter;

-- Step 2: Make renter_id nullable
ALTER TABLE rental.leases ALTER COLUMN renter_id DROP NOT NULL;

-- Step 3: Re-add the foreign key constraint with ON DELETE SET NULL
ALTER TABLE rental.leases
    ADD CONSTRAINT fk_leases_renter
    FOREIGN KEY (renter_id)
    REFERENCES rental.renters(id)
    ON DELETE SET NULL;

-- Step 4: Update comment
COMMENT ON COLUMN rental.leases.renter_id IS 'Foreign key to rental.renters - nullable for draft leases without assigned renter';

-- +goose Down
-- Rollback: Make renter_id NOT NULL again (requires all leases to have renters)

-- Drop the constraint
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_renter;

-- Set a default renter for any NULL values (this would need manual intervention in production)
-- For safety, we don't auto-populate - this migration should not be rolled back if data exists

-- Make column NOT NULL
ALTER TABLE rental.leases ALTER COLUMN renter_id SET NOT NULL;

-- Re-add the original constraint
ALTER TABLE rental.leases
    ADD CONSTRAINT fk_leases_renter
    FOREIGN KEY (renter_id)
    REFERENCES rental.renters(id);

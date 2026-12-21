-- Migration: renter withholding at source on leases (property tax redesign §6.2).
-- Purpose: some renters keep an instalment of the owner's tax out of the rent and pay it to the tax
-- authority themselves. The lease records from which day the renter withholds, and optionally until
-- which day. Which renters may withhold is country pack data (withholding.rent_at_source).
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS withholding_from date,
    ADD COLUMN IF NOT EXISTS withholding_to date;

ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS leases_withholding_period_check;
ALTER TABLE rental.leases ADD CONSTRAINT leases_withholding_period_check
    CHECK (withholding_to IS NULL OR (withholding_from IS NOT NULL AND withholding_to >= withholding_from));

COMMENT ON COLUMN rental.leases.withholding_from IS 'First day the renter withholds the owner''s tax instalment from the rent; NULL = no withholding';
COMMENT ON COLUMN rental.leases.withholding_to IS 'Last day of withholding; NULL = open-ended';

-- +goose Down
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS leases_withholding_period_check;
ALTER TABLE rental.leases
    DROP COLUMN IF EXISTS withholding_to,
    DROP COLUMN IF EXISTS withholding_from;

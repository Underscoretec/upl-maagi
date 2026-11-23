-- +goose Up
-- +goose StatementBegin
-- Migration: Ensure emergency contact columns exist on rental.renters
-- Purpose: Make emergency_contact_name, emergency_contact_phone, and
--          emergency_contact_relationship available as persisted columns so the
--          renter creation flow can store them.  The columns were present in the
--          original rental.tenant_profiles table (20250828120007_rental_tables.sql)
--          and carried through all subsequent renames, but the Go domain entity
--          never mapped individual struct fields to them.  This migration uses
--          ADD COLUMN IF NOT EXISTS so it is safe to run against both fresh
--          databases (columns absent) and existing ones (columns already present).
-- Date: 2026-03-20

ALTER TABLE rental.renters
    ADD COLUMN IF NOT EXISTS emergency_contact_name         VARCHAR(255),
    ADD COLUMN IF NOT EXISTS emergency_contact_phone        VARCHAR(50),
    ADD COLUMN IF NOT EXISTS emergency_contact_relationship VARCHAR(100);

COMMENT ON COLUMN rental.renters.emergency_contact_name         IS 'Full name of the renter emergency contact person';
COMMENT ON COLUMN rental.renters.emergency_contact_phone        IS 'Phone number of the renter emergency contact person';
COMMENT ON COLUMN rental.renters.emergency_contact_relationship IS 'Relationship of the emergency contact to the renter (e.g. spouse, parent, sibling)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: remove emergency contact columns added by this migration.
-- NOTE: Only drop these columns if you are certain they were not present before
--       this migration ran (i.e. on a fresh DB created after 2026-03-20).
--       On databases migrated from the original schema these columns existed
--       before this migration and dropping them would be destructive.

-- This rollback is intentionally a no-op to protect pre-existing data.
-- If you need to remove the columns on a freshly created DB, execute:
--   ALTER TABLE rental.renters
--       DROP COLUMN IF EXISTS emergency_contact_name,
--       DROP COLUMN IF EXISTS emergency_contact_phone,
--       DROP COLUMN IF EXISTS emergency_contact_relationship;

-- +goose StatementEnd

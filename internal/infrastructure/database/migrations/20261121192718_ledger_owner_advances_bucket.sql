-- Migration: owner_advances agency bucket (advances held outside the owner's balance)
-- Purpose: an owner advance is a separate amount owed, not a negative owner
--   balance. A trust-funded advance moves trust cash into the agency's
--   owner_advances bucket; each recovery from rent debits the owner and
--   reduces that bucket (or, for advances paid from the agency's own funds,
--   repays the agency's commission bucket). The trust identity becomes
--   cash + owner_advances = owner payables + deposits + other + renter credit + commission.
--   Guard: advances posted before this change debited the owner's balance at
--   payout. Converting them needs a reviewed correction, so the migration
--   refuses to run where any exist rather than leave them double-counted.
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE n integer;
BEGIN
    SELECT count(*) INTO n
    FROM financial.ledger_entries
    WHERE category = 'owner_advance_disbursement' AND account_type = 'owner';
    IF n > 0 THEN
        RAISE EXCEPTION 'owner advances were posted against owner balances (% ledger entries); convert them to the owner_advances bucket before applying this migration', n;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD CONSTRAINT chk_ledger_entries_agency_bucket CHECK (
    agency_bucket IS NULL OR agency_bucket IN
        ('cash', 'commission', 'deposit_liability', 'other', 'renter_credit', 'owner_advances'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD CONSTRAINT chk_ledger_entries_agency_bucket CHECK (
    agency_bucket IS NULL OR agency_bucket IN
        ('cash', 'commission', 'deposit_liability', 'other', 'renter_credit'));
-- +goose StatementEnd

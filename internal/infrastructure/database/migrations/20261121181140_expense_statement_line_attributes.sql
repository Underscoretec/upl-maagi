-- Migration: statement-line attributes on expenses
-- Purpose: say what each expense line is for (purpose), who funded it (the
--   owner's own funds, an agency advance or an agency loan), how it was paid
--   (channel, from the agency's payment-method catalog) and to whom (recipient).
--   Existing rows are filled from bearer_type and the vendor fields, so the
--   change is invisible to current screens and statements.
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable (migration_role owns the table).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.expenses
    ADD COLUMN IF NOT EXISTS purpose           varchar(30),
    ADD COLUMN IF NOT EXISTS funded_by         varchar(20),
    ADD COLUMN IF NOT EXISTS channel           varchar(50),
    ADD COLUMN IF NOT EXISTS channel_detail    varchar(100),
    ADD COLUMN IF NOT EXISTS payment_reference varchar(255),
    ADD COLUMN IF NOT EXISTS recipient_type    varchar(20),
    ADD COLUMN IF NOT EXISTS recipient_name    varchar(255);
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE financial.expenses SET purpose = CASE bearer_type
        WHEN 'agency' THEN 'agency_cost'
        WHEN 'renter' THEN 'renter_charge'
        ELSE 'owner_cost'
    END
WHERE purpose IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE financial.expenses SET funded_by = 'owner_funds'
WHERE funded_by IS NULL AND bearer_type IN ('owner', 'passthrough');
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE financial.expenses
SET recipient_type = 'vendor', recipient_name = vendor_name
WHERE recipient_type IS NULL AND (vendor_id IS NOT NULL OR COALESCE(vendor_name, '') <> '');
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.expenses
    ALTER COLUMN purpose SET DEFAULT 'owner_cost',
    ALTER COLUMN purpose SET NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$ BEGIN
    ALTER TABLE financial.expenses ADD CONSTRAINT chk_expenses_purpose CHECK (purpose IN (
        'owner_cost', 'paid_on_owner_behalf', 'renter_refund', 'reserve_held',
        'rent_received_by_owner', 'agency_cost', 'renter_charge'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$ BEGIN
    ALTER TABLE financial.expenses ADD CONSTRAINT chk_expenses_funded_by CHECK (
        funded_by IS NULL OR funded_by IN ('owner_funds', 'agency_advance', 'agency_loan'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$ BEGIN
    ALTER TABLE financial.expenses ADD CONSTRAINT chk_expenses_recipient_type CHECK (
        recipient_type IS NULL OR recipient_type IN ('owner', 'third_party', 'vendor', 'renter'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN financial.expenses.purpose IS
    'What the line is for: owner_cost, paid_on_owner_behalf, renter_refund, reserve_held, rent_received_by_owner (owner share); agency_cost; renter_charge.';
COMMENT ON COLUMN financial.expenses.funded_by IS
    'Owner-share lines only: owner_funds, agency_advance or agency_loan. NULL for agency and renter lines.';
COMMENT ON COLUMN financial.expenses.channel IS
    'Payment method code from the agency payment-method catalog (bank_transfer, mobile_money, cash, ...).';
COMMENT ON COLUMN financial.expenses.recipient_name IS
    'Who was paid, as written. Never creates a vendor record by itself.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE financial.expenses
    DROP CONSTRAINT IF EXISTS chk_expenses_recipient_type,
    DROP CONSTRAINT IF EXISTS chk_expenses_funded_by,
    DROP CONSTRAINT IF EXISTS chk_expenses_purpose,
    DROP COLUMN IF EXISTS recipient_name,
    DROP COLUMN IF EXISTS recipient_type,
    DROP COLUMN IF EXISTS payment_reference,
    DROP COLUMN IF EXISTS channel_detail,
    DROP COLUMN IF EXISTS channel,
    DROP COLUMN IF EXISTS funded_by,
    DROP COLUMN IF EXISTS purpose;
-- +goose StatementEnd

-- Migration: the agency account that received a payment
-- Purpose: financial.payments.collection_account_id records which of the
--   agency's collection accounts (financial.party_accounts, holder agency,
--   purpose collection) a renter's transfer or Mobile Money payment arrived in.
--   Optional: cash and cheques, imports and older payments have none. Lets the
--   agency list what each account received and tick it off against the bank or
--   operator statement.
-- Date: 2026-11-30
-- Additive, nullable; migration_role-runnable. Party accounts are soft-deleted
-- (active=false), so the reference never dangles in practice.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payments
    ADD COLUMN IF NOT EXISTS collection_account_id uuid
        REFERENCES financial.party_accounts(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_payments_collection_account
    ON financial.payments (tenant_id, collection_account_id, payment_date)
    WHERE collection_account_id IS NOT NULL;

COMMENT ON COLUMN financial.payments.collection_account_id IS
    'The agency collection account (financial.party_accounts) the payment was received in; NULL when not recorded (cash, cheque, imports).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS financial.idx_payments_collection_account;
ALTER TABLE financial.payments DROP COLUMN IF EXISTS collection_account_id;
-- +goose StatementEnd

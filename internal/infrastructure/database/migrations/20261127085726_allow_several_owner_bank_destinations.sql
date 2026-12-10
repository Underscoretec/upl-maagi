-- +goose Up
-- uq_payment_destination_bank_account_origin made the one-time backfill from
-- owner.owner_financial_accounts idempotent (ON CONFLICT DO NOTHING). Nothing
-- uses it since, and it limits an owner to one bank-transfer destination for
-- good: a second bank account, or a new one after deleting the first, was
-- refused with a unique violation.
DROP INDEX IF EXISTS financial.uq_payment_destination_bank_account_origin;

-- +goose Down
-- Recreating the index fails while an owner has two bank-transfer destinations.
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_destination_bank_account_origin
    ON financial.payment_destination(tenant_id, payee_id, kind)
    WHERE payee_type = 'owner' AND kind = 'bank_transfer';

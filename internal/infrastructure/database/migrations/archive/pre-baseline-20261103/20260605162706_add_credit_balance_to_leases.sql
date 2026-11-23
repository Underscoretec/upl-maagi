-- +goose Up
-- Add credit_balance to rental.leases for the "hold-as-credit" overpayment
-- policy (proposal §4.4 Scenario 5).
--
-- NULL = no credit held (canonical "empty" state — cheaper to read than an
-- empty JSON object). Populated shape:
--   {"amount": <int>, "currency": "<iso4217>", "source_receipt_ids": [<uuid>, ...]}
--
-- Drained by the next scheduled-row billing when the recurring matcher sees
-- a positive credit balance for the lease and the matcher's overpayment
-- policy was hold-as-credit on the source receipt.

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS credit_balance JSONB;

COMMENT ON COLUMN rental.leases.credit_balance IS
    'Unallocated overpayment held against the lease. NULL when no credit; '
    'otherwise {amount, currency, source_receipt_ids[]}. Drained by the next '
    'scheduled-row billing when overpayment policy was hold-as-credit.';

-- +goose Down
ALTER TABLE rental.leases DROP COLUMN IF EXISTS credit_balance;

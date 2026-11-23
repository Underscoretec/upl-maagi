-- Migration: Add tax_rate column to financial.transactions
-- Purpose: TransactionService.CreateTransaction (the event-driven-ledger
--          writer path) sets Transaction.TaxRate from the request, but the
--          column was never added to the table. All P4.1 disbursement
--          imports through the new path fail with:
--            pq: column "tax_rate" of relation "transactions" does not exist
-- Date:    2026-05-19

-- +goose Up
ALTER TABLE financial.transactions
    ADD COLUMN IF NOT EXISTS tax_rate DECIMAL(5, 2) NOT NULL DEFAULT 0;

COMMENT ON COLUMN financial.transactions.tax_rate IS
    'Tax rate (percentage 0-100) applied to compute tax_amount. Set by TransactionService.CreateTransaction when the request includes a non-zero TaxRate.';

-- +goose Down
ALTER TABLE financial.transactions
    DROP COLUMN IF EXISTS tax_rate;

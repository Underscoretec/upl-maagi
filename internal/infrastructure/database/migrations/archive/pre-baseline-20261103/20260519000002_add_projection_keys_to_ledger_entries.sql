-- +goose Up
-- Migration: Add projection keys to financial.ledger_entries
-- Purpose: Enable the LedgerProjector (P3) to materialise paired LedgerEntry rows from
--          transaction.created events. The existing transaction_id column already groups
--          entries by business event. This migration adds leg_index (the position within
--          a paired set) and a unique partial index so that re-delivery of the same event
--          is a safe no-op (idempotent projection).
-- Date: 2026-05-19
--
-- Note: transaction_id already exists on ledger_entries (NOT NULL). The ADD COLUMN IF NOT
-- EXISTS is a no-op for that column. Only leg_index is newly added. Legacy rows will have
-- leg_index = NULL, which excludes them from the unique constraint.

ALTER TABLE financial.ledger_entries
    ADD COLUMN IF NOT EXISTS transaction_id UUID NULL,
    ADD COLUMN IF NOT EXISTS leg_index SMALLINT NULL;

-- Unique partial index — guards against double-projection of the same event.
-- The pair (transaction_id, leg_index) is the projector's idempotency key.
-- NULL rows (pre-projection legacy writes) are excluded from the constraint.
CREATE UNIQUE INDEX IF NOT EXISTS uq_ledger_entries_transaction_leg
    ON financial.ledger_entries(transaction_id, leg_index)
    WHERE transaction_id IS NOT NULL AND leg_index IS NOT NULL;

COMMENT ON COLUMN financial.ledger_entries.leg_index IS
    'Position within the paired entries of a single transaction (0=debit, 1=credit, 2+=additional legs like agency commission). Set by LedgerProjector. NULL for pre-Phase-P4 legacy entries written directly without the projector.';

-- +goose Down
DROP INDEX IF EXISTS financial.uq_ledger_entries_transaction_leg;
ALTER TABLE financial.ledger_entries
    DROP COLUMN IF EXISTS leg_index;

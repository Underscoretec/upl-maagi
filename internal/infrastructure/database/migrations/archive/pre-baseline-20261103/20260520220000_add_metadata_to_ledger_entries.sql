-- +goose Up
-- Migration: Add metadata to financial.ledger_entries
-- Purpose: Carry per-entry contextual fields (payment_method, period_start,
--          period_end, amount_due, amount_paid, ...) so the UI can surface
--          import-derived details without re-fetching the source row.
-- Date: 2026-05-20

ALTER TABLE financial.ledger_entries
    ADD COLUMN IF NOT EXISTS metadata JSONB NULL;

COMMENT ON COLUMN financial.ledger_entries.metadata IS
    'Free-form per-entry context populated by LedgerProjector from the source transaction event. Curated keys only (payment_method, period_start, period_end, amount_due, amount_paid).';

-- +goose Down
ALTER TABLE financial.ledger_entries
    DROP COLUMN IF EXISTS metadata;

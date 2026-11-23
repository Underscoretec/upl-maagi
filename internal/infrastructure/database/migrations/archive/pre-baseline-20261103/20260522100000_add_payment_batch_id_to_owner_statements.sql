-- Migration: Add payment_batch_id to owner.owner_statements
-- Purpose: P9 remittance block — links a statement to the batch payout that triggered it.
--          Populated by P7 auto-statement; nil for manually-generated statements.
-- Date: 2026-05-22

-- +goose Up
ALTER TABLE owner.owner_statements
ADD COLUMN IF NOT EXISTS payment_batch_id UUID DEFAULT NULL;

CREATE INDEX IF NOT EXISTS idx_owner_statements_payment_batch_id
ON owner.owner_statements(payment_batch_id)
WHERE payment_batch_id IS NOT NULL;

COMMENT ON COLUMN owner.owner_statements.payment_batch_id IS
'FK to the payment batch that auto-generated this statement (P7). NULL for manually-generated statements.';

-- +goose Down
DROP INDEX IF EXISTS owner.idx_owner_statements_payment_batch_id;

ALTER TABLE owner.owner_statements
DROP COLUMN IF EXISTS payment_batch_id;

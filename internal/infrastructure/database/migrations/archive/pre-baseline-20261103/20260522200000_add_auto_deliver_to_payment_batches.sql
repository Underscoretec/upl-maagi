-- Migration: Add auto_deliver_statements column to financial.payment_batches
-- Purpose: P7 auto-statement toggle — when true, generated statements are
--          automatically marked sent when a batch transitions to completed.
-- Date: 2026-05-22

-- +goose Up
ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS auto_deliver_statements BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ NULL;

ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS payment_method TEXT NULL;

ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS external_reference TEXT NULL;

ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS statements_generated INTEGER NOT NULL DEFAULT 0;

ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS statements_delivered INTEGER NOT NULL DEFAULT 0;

COMMENT ON COLUMN financial.payment_batches.auto_deliver_statements IS
    'P7: when true, owner statements generated on batch completion are automatically marked sent.';

COMMENT ON COLUMN financial.payment_batches.completed_at IS
    'P7: timestamp when the batch transitioned to completed. Used as remittance date in statements.';

COMMENT ON COLUMN financial.payment_batches.payment_method IS
    'P7: method used for this batch payout (e.g. bank_transfer, mobile_money). Threaded into statement remittance block.';

COMMENT ON COLUMN financial.payment_batches.external_reference IS
    'P7: external bank/transfer reference for the batch. Threaded into statement remittance block.';

COMMENT ON COLUMN financial.payment_batches.statements_generated IS
    'P7: count of owner statements auto-generated when batch completed.';

COMMENT ON COLUMN financial.payment_batches.statements_delivered IS
    'P7: count of auto-generated statements that were also marked sent (auto_deliver_statements=true).';

-- +goose Down
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS statements_delivered;
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS statements_generated;
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS external_reference;
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS payment_method;
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS completed_at;
ALTER TABLE financial.payment_batches DROP COLUMN IF EXISTS auto_deliver_statements;

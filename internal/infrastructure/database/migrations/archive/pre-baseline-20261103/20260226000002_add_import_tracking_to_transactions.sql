-- +goose Up
-- Migration: Add import tracking columns to financial transactions
-- Purpose: Support historical owner disbursement import with selective ledger posting
-- Date: 2026-02-26

-- Add ledger_status to track whether the transaction has been posted to the ledger
ALTER TABLE financial.transactions
ADD COLUMN IF NOT EXISTS ledger_status VARCHAR(20) NOT NULL DEFAULT 'posted';

-- Add import_job_id to link back to the import job that created this record
ALTER TABLE financial.transactions
ADD COLUMN IF NOT EXISTS import_job_id UUID;

-- Add indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_transactions_ledger_status
ON financial.transactions(ledger_status);

CREATE INDEX IF NOT EXISTS idx_transactions_import_job_id
ON financial.transactions(import_job_id)
WHERE import_job_id IS NOT NULL;

-- Add descriptive comments
COMMENT ON COLUMN financial.transactions.ledger_status IS 'Ledger posting status: posted, pending, skipped';
COMMENT ON COLUMN financial.transactions.import_job_id IS 'Reference to the import job that created this record';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_transactions_import_job_id;
DROP INDEX IF EXISTS financial.idx_transactions_ledger_status;
ALTER TABLE financial.transactions DROP COLUMN IF EXISTS import_job_id;
ALTER TABLE financial.transactions DROP COLUMN IF EXISTS ledger_status;

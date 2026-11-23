-- +goose Up
-- Migration: Add import tracking columns to rent_payments
-- Purpose: Support historical transaction import with selective ledger posting
-- Date: 2026-02-26

-- Add source column to track how the payment was created
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS source VARCHAR(20) NOT NULL DEFAULT 'manual';

-- Add ledger_status to track whether the payment has been posted to the ledger
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS ledger_status VARCHAR(20) NOT NULL DEFAULT 'posted';

-- Add import_job_id to link back to the import job that created this record
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS import_job_id UUID;

-- Add indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_rent_payments_source
ON rental.rent_payments(source);

CREATE INDEX IF NOT EXISTS idx_rent_payments_ledger_status
ON rental.rent_payments(ledger_status);

CREATE INDEX IF NOT EXISTS idx_rent_payments_import_job_id
ON rental.rent_payments(import_job_id)
WHERE import_job_id IS NOT NULL;

-- Add descriptive comments
COMMENT ON COLUMN rental.rent_payments.source IS 'How the payment was created: manual, import, api';
COMMENT ON COLUMN rental.rent_payments.ledger_status IS 'Ledger posting status: posted, pending, skipped';
COMMENT ON COLUMN rental.rent_payments.import_job_id IS 'Reference to the import job that created this record';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_import_job_id;
DROP INDEX IF EXISTS rental.idx_rent_payments_ledger_status;
DROP INDEX IF EXISTS rental.idx_rent_payments_source;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS import_job_id;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS ledger_status;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS source;

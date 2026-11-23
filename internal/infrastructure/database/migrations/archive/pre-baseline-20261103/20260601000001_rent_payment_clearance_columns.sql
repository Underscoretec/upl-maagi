-- +goose Up
-- Migration: Add clearance-tracking columns to rental.rent_payments
-- Purpose: Support async payment clearance workflow (cheque, bank transfer, bank deposit)
-- Date: 2026-06-01

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS clearance_status TEXT NOT NULL DEFAULT 'cleared'
    CHECK (clearance_status IN ('pending', 'cleared', 'reversed'));
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS cleared_at          TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS cleared_by          UUID        NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS clearance_reference TEXT        NOT NULL DEFAULT '';
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversed_at         TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversed_by         UUID        NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS reversal_reason     TEXT        NOT NULL DEFAULT '';
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS unapplied_amount    NUMERIC     NOT NULL DEFAULT 0
    CHECK (unapplied_amount >= 0);

CREATE INDEX IF NOT EXISTS idx_rent_payments_clearance_status
  ON rental.rent_payments(tenant_id, clearance_status)
  WHERE clearance_status = 'pending';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_clearance_status;
ALTER TABLE rental.rent_payments
  DROP COLUMN IF EXISTS clearance_status,
  DROP COLUMN IF EXISTS cleared_at,
  DROP COLUMN IF EXISTS cleared_by,
  DROP COLUMN IF EXISTS clearance_reference,
  DROP COLUMN IF EXISTS reversed_at,
  DROP COLUMN IF EXISTS reversed_by,
  DROP COLUMN IF EXISTS reversal_reason,
  DROP COLUMN IF EXISTS unapplied_amount;

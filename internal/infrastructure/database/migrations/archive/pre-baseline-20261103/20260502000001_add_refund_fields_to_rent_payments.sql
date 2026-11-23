-- +goose Up
-- Migration: Add refund tracking fields to rent_payments
-- Purpose: Bug #379 — after refund, amount_paid was zeroed out losing the original
--          paid amount. New fields track refund details separately so amount_paid
--          preserves the original value.
-- Date: 2026-05-02

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS refund_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
ADD COLUMN IF NOT EXISTS refund_reason TEXT DEFAULT '',
ADD COLUMN IF NOT EXISTS refunded_at TIMESTAMPTZ;

COMMENT ON COLUMN rental.rent_payments.refund_amount IS 'Amount refunded (tracked separately from amount_paid to preserve original payment record)';
COMMENT ON COLUMN rental.rent_payments.refund_reason IS 'Reason for the refund';
COMMENT ON COLUMN rental.rent_payments.refunded_at IS 'Timestamp when the refund was processed';

-- +goose Down
ALTER TABLE rental.rent_payments
DROP COLUMN IF EXISTS refund_amount,
DROP COLUMN IF EXISTS refund_reason,
DROP COLUMN IF EXISTS refunded_at;

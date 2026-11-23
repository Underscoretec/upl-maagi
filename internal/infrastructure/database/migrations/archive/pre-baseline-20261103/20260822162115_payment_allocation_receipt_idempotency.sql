-- Migration: payment-allocation receipt idempotency (proposal 18, slice 2)
-- Purpose: a receipt reference may settle a given invoice at most once, so a
--   re-import or concurrent double-submit cannot double-settle. This is the
--   concurrency backstop for the app-level pre-check in CorrelatePayment.
-- Date: 2026-08-22
--
-- Partial: applies only to allocations that carry a receipt reference; NULL/''
--   receipts are un-keyed and exempt (they cannot be deduped).
-- Composite with invoice_id: a single payment spanning several invoices (partial
--   payment) is still allowed — it just cannot allocate the same receipt to the
--   same invoice twice.

-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_allocations_receipt_invoice
ON financial.payment_allocations (tenant_id, receipt_ref, invoice_id)
WHERE receipt_ref IS NOT NULL AND receipt_ref <> '';

-- +goose Down
DROP INDEX IF EXISTS financial.uq_payment_allocations_receipt_invoice;

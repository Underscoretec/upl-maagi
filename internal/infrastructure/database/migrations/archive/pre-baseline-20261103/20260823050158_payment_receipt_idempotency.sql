-- Migration: payment-row receipt idempotency (IF-11 Phase A, doc 19 §6.1)
-- Purpose: an invoice-settlement payment's receipt reference is unique per
--   tenant, so a re-import or concurrent double-submit cannot create duplicate
--   financial.payments rows. Concurrency backstop for the app-level pre-check in
--   InvoicePaymentService.RecordInvoicePayment.
-- Date: 2026-08-23
--
-- Partial + provider-scoped: applies only to invoice-settlement payments
--   (provider='manual') that carry a receipt in external_reference. Gateway
--   payments also use external_reference (provider transaction IDs), so scoping
--   to provider='manual' avoids colliding with them; NULL/'' receipts are exempt.

-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS uq_payments_manual_receipt
ON financial.payments (tenant_id, external_reference)
WHERE provider = 'manual' AND external_reference IS NOT NULL AND external_reference <> '';

-- +goose Down
DROP INDEX IF EXISTS financial.uq_payments_manual_receipt;

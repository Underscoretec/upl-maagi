-- +goose Up
-- Migration: Make invoice_number unique PER TENANT, not globally
-- Purpose: financial.invoices.invoice_number was globally UNIQUE — two agencies
--          could never share a number, and it blocked preserving legacy invoice
--          numbers on import. Best practice is a continuous sequence per tenant,
--          so uniqueness must be scoped to (tenant_id, invoice_number).
-- Date: 2026-08-06
-- Refs: docs/implementation/agency/financial/invoice/08-legacy-invoice-import.md §5.1

-- Drop the global column-level UNIQUE constraint (default name <table>_<col>_key).
ALTER TABLE financial.invoices DROP CONSTRAINT IF EXISTS invoices_invoice_number_key;

-- Per-tenant uniqueness. Existing rows already satisfy this (global-unique ⟹ no
-- dupes), so it builds cleanly with no data migration.
CREATE UNIQUE INDEX IF NOT EXISTS uq_invoices_tenant_number
    ON financial.invoices(tenant_id, invoice_number);

-- +goose Down
DROP INDEX IF EXISTS financial.uq_invoices_tenant_number;
ALTER TABLE financial.invoices ADD CONSTRAINT invoices_invoice_number_key UNIQUE (invoice_number);

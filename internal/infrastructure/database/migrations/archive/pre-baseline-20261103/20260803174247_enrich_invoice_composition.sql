-- +goose Up
-- Migration: Enrich financial.invoices + invoice_items for the flexible,
--            composition-driven invoice model (see 06-invoice-domain-model.md).
-- Purpose: carry billing_role + period + lease_type + rule-set snapshot on the
--          invoice, and code/kind/calc-provenance/flags/display_order on each
--          line, so first/recurring/business/residential/country all produce a
--          consistent invoice shape. lease_id/period_start/period_end already
--          exist on financial.invoices.
-- Date: 2026-08-03

-- ---- invoices: composition axes + render + snapshot ----
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_role       VARCHAR(20);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS lease_type         VARCHAR(20);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS country            VARCHAR(2);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS amount_in_words    TEXT;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS rule_set_snapshot  JSONB;

-- Go-forward idempotency: one invoice per (lease, billing_role, period_start).
-- Partial so non-lease / ad-hoc invoices (NULL lease_id) are unconstrained.
CREATE UNIQUE INDEX IF NOT EXISTS uq_invoice_lease_role_period
    ON financial.invoices (lease_id, billing_role, period_start)
    WHERE lease_id IS NOT NULL AND billing_role IS NOT NULL AND period_start IS NOT NULL;

-- ---- invoice_items: line composition + calc provenance + flags ----
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS code                 VARCHAR(100);
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS kind                 VARCHAR(30);
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS display_order        INTEGER NOT NULL DEFAULT 0;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS calc_kind            VARCHAR(40);
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS base                 VARCHAR(40);
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS rate_bp              INTEGER NOT NULL DEFAULT 0;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS taxable              BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS commission_eligible  BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS refundable           BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS applies_first_period BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_invoice_items_code ON financial.invoice_items(code);

COMMENT ON COLUMN financial.invoices.billing_role IS 'Composition selector within the lease billing lifecycle (first/recurring/renewal/...); a value, not an invoice_type.';
COMMENT ON COLUMN financial.invoice_items.kind IS 'rent/deposit/prepaid_rent/fee/discount/penalty/credit/tax/commission — keys UI, tax, commission, allocation.';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_invoice_items_code;
ALTER TABLE financial.invoice_items
    DROP COLUMN IF EXISTS code,
    DROP COLUMN IF EXISTS kind,
    DROP COLUMN IF EXISTS display_order,
    DROP COLUMN IF EXISTS calc_kind,
    DROP COLUMN IF EXISTS base,
    DROP COLUMN IF EXISTS rate_bp,
    DROP COLUMN IF EXISTS taxable,
    DROP COLUMN IF EXISTS commission_eligible,
    DROP COLUMN IF EXISTS refundable,
    DROP COLUMN IF EXISTS applies_first_period;

DROP INDEX IF EXISTS financial.uq_invoice_lease_role_period;
ALTER TABLE financial.invoices
    DROP COLUMN IF EXISTS billing_role,
    DROP COLUMN IF EXISTS lease_type,
    DROP COLUMN IF EXISTS country,
    DROP COLUMN IF EXISTS amount_in_words,
    DROP COLUMN IF EXISTS rule_set_snapshot;

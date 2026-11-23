-- +goose Up
-- Migration: Index financial.invoices(lease_id, billing_role, period_start)
-- Purpose: Back the invoice-first idempotency checks with an index. The rolling
--          recurring generator (River sweeper) and the first-invoice generator
--          call FirstInvoiceExists / RecurringInvoiceExists — i.e.
--          existsForLeaseRolePeriod: COUNT(*) WHERE lease_id = ? AND
--          billing_role = ? AND period_start = ? — once per lease per sweep. With
--          no supporting index that was a sequential scan of financial.invoices
--          for every lease, so a sweep over hundreds of invoice-mode leases
--          became a query storm. The same composite index also serves
--          OpeningBalanceExists (WHERE lease_id = ? AND billing_role = ?) as a
--          leading-column prefix, so one index covers all three probes.
-- Date: 2026-09-03

CREATE INDEX IF NOT EXISTS idx_invoices_lease_role_period
    ON financial.invoices (lease_id, billing_role, period_start);

COMMENT ON INDEX financial.idx_invoices_lease_role_period IS
    'Backs invoice-first idempotency probes: existsForLeaseRolePeriod (full match) and OpeningBalanceExists (lease_id, billing_role prefix).';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_invoices_lease_role_period;

-- +goose Up
-- Migration: Add billing_mode to rental.leases and financial.renter_accounts
-- Purpose: IF-9 — per-lease ledger-feeder exclusivity. Guarantees exactly one
--          ledger feeder posts per lease (schedule vs invoice) so legacy
--          (schedule-fed) and go-forward (invoice-fed) leases can coexist
--          without double-counting financial.renter_accounts. The column is
--          denormalized onto renter_accounts so the ledger feeders can read
--          the mode locally, without a cross-module hop back to
--          rental.leases, on every posting.
--
--          Safe-by-default: NOT NULL DEFAULT 'schedule' means every existing
--          lease/account — and every new one created while
--          IsInvoiceGenerationEnabled() is OFF — keeps behaving exactly as
--          before this column existed.
-- Date: 2026-08-08
-- Refs: docs/proposals/agency/financial/invoice/05-invoice-first-target-model.md §9
--       docs/BACKLOG.md §A IF-9

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS billing_mode VARCHAR(20) NOT NULL DEFAULT 'schedule';

ALTER TABLE financial.renter_accounts
    ADD COLUMN IF NOT EXISTS billing_mode VARCHAR(20) NOT NULL DEFAULT 'schedule';

COMMENT ON COLUMN rental.leases.billing_mode IS
    'Ledger-feeder mode for this lease: schedule (legacy 4-leg projection, default) or invoice (go-forward invoice-first feeder). Set once at lease creation in LeaseService.CreateLease based on IsInvoiceGenerationEnabled(); safe-by-default when the flag is OFF.';

COMMENT ON COLUMN financial.renter_accounts.billing_mode IS
    'Denormalized copy of rental.leases.billing_mode, set when the renter account is created, so the ledger feeders (InvoiceLedgerPoster, PaymentReceivedEventHandler, the import matcher hook) can gate on it locally without a cross-module hop.';

-- +goose Down
ALTER TABLE financial.renter_accounts DROP COLUMN IF EXISTS billing_mode;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS billing_mode;

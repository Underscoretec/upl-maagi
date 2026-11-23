-- +goose Up
-- Migration: Race-proof idempotent charge/allocation postings (IF-14)
-- Purpose: InvoiceLedgerPoster.PostCharge / PostPaymentForAllocation and
--          InvoiceService.autoPostChargeForInvoice guard against double-posting
--          via a check-then-act LedgerRepository.ExistsBySource query with no
--          DB-level uniqueness backing it. Two near-simultaneous invoice.created
--          deliveries (JetStream at-least-once redelivery, or two concurrent
--          callers) each pass the check before either commits, producing two
--          financial.transactions rows for the same invoice — a live smoke test
--          observed exactly this: two rows, same invoice, same amount, 38ms apart,
--          doubling renter_accounts.balance.
--
--          A partial unique index makes the second insert fail instead of
--          duplicating. Scoped narrowly to the source_type values that the
--          invoice-first ledger poster owns exclusively (grep-verified: no other
--          writer in the codebase uses these source_type strings), so this
--          cannot collide with the schedule-driven legacy path (which uses
--          different source_type values such as "rent_payment"/"payment") or
--          with unrelated Alt-B writers (owner_advance, disbursement, agency,
--          ledger_adjustment source types are untouched).
--
--          Two tables carry these postings depending on the write path:
--            - financial.transactions: the Alt-B path (LedgerService.
--              PostChargeToRenter / PostPaymentToRenter when the
--              event_driven_ledger_for_post_charge(_to_renter)/payment flags
--              are on — the default in this codebase) creates a Transaction row
--              with source_type/source_id set directly.
--            - financial.ledger_entries: the legacy (non-Alt-B) PostChargeToRenter
--              / PostPaymentToRenter path writes LedgerEntry rows directly with
--              source_type/source_id set; and LedgerService.PostRentCollectionSplit
--              (the owner/agency cash-basis legs, called only from
--              InvoiceLedgerPoster) ALWAYS writes ledger_entries directly — it
--              never routes through financial.transactions at all — so
--              owner_rent_collection/agency_commission must be guarded here.
-- Date: 2026-08-09

CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_tenant_source_idempotent
    ON financial.transactions(tenant_id, source_type, source_id)
    WHERE source_type IN ('invoice', 'payment_allocation')
      AND source_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_ledger_entries_tenant_source_idempotent
    ON financial.ledger_entries(tenant_id, source_type, source_id)
    WHERE source_type IN ('invoice', 'payment_allocation', 'owner_rent_collection', 'agency_commission')
      AND source_id IS NOT NULL;

COMMENT ON INDEX financial.uq_transactions_tenant_source_idempotent IS
    'IF-14: guards the invoice-first renter charge (source_type=invoice) and payment-allocation (source_type=payment_allocation) legs against duplicate posting from at-least-once event redelivery or concurrent calls. See TransactionService.CreateTransactionInTx.';

COMMENT ON INDEX financial.uq_ledger_entries_tenant_source_idempotent IS
    'IF-14: guards the invoice-first owner/agency cash-basis legs (LedgerService.PostRentCollectionSplit, source_type=owner_rent_collection/agency_commission, called only from InvoiceLedgerPoster) and the legacy non-Alt-B renter charge/payment legs (source_type=invoice/payment_allocation) against duplicate posting.';

-- +goose Down
DROP INDEX IF EXISTS financial.uq_ledger_entries_tenant_source_idempotent;
DROP INDEX IF EXISTS financial.uq_transactions_tenant_source_idempotent;

-- +goose Up
-- Migration: Backfill source_type/source_id onto orphaned projected ledger_entries
-- Purpose: The Alt-B ledger projector historically created derived ledger_entries
--          WITHOUT stamping source_type/source_id (fixed going forward in
--          LedgerProjector.newEntry). This backfills the pre-fix orphans
--          deterministically from their originating transaction, clearing the
--          "ledger invariant violation: entries without source_id" startup WARN
--          and restoring provenance for IF-1 reconciliation.
-- Scope:   All current orphans are linked by transaction_id and are NON-guarded
--          source types (expense_accrual / renter_credit_application /
--          renter_settlement / sales_offer). The four IF-14-guarded types
--          (invoice / payment_allocation / owner_rent_collection / agency_commission)
--          are EXCLUDED so this can never conflict with the partial unique index
--          uq_ledger_entries_tenant_source_idempotent where it is present (those
--          types are written WITH source by their dedicated direct writers, so they
--          are not orphaned anyway).
-- Safety:  Behaviour-neutral (traceability metadata only, no amounts). Idempotent
--          (only touches rows where source_id IS NULL).
-- Date:    2026-10-25
UPDATE financial.ledger_entries le
SET source_type = t.source_type,
    source_id   = t.source_id
FROM financial.transactions t
WHERE le.transaction_id = t.id
  AND le.source_id IS NULL
  AND t.source_id IS NOT NULL
  AND COALESCE(t.source_type, '') <> ''
  AND t.source_type NOT IN ('invoice', 'payment_allocation', 'owner_rent_collection', 'agency_commission');

-- +goose Down
-- No-op: provenance-only backfill; re-clearing source would re-orphan the rows.
SELECT 1;

-- +goose Up
-- Migration: Recreate the IF-14 idempotency unique indexes (self-heal drift)
-- Purpose: migration 20260809031929 is recorded applied on some environments
--          (observed on dev) WITHOUT its two partial-unique indexes actually
--          present — a drift that leaves those envs with no DB-level guard against
--          double-posting the same invoice/payment (the IF-14 protection). Recreate
--          them idempotently: a no-op where they already exist (prod has both),
--          restore them where missing (dev). Definitions are IDENTICAL to the
--          original migration. Safe because the guarded (tenant_id, source_type,
--          source_id) data is unique (verified: dev dup_rows=0; prod already indexed).
-- Date:    2026-10-25
CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_tenant_source_idempotent
    ON financial.transactions(tenant_id, source_type, source_id)
    WHERE source_type IN ('invoice', 'payment_allocation')
      AND source_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_ledger_entries_tenant_source_idempotent
    ON financial.ledger_entries(tenant_id, source_type, source_id)
    WHERE source_type IN ('invoice', 'payment_allocation', 'owner_rent_collection', 'agency_commission')
      AND source_id IS NOT NULL;

-- +goose Down
-- No-op: these guards are owned by the original migration (20260809031929); this
-- one only ensures their presence. Do NOT drop them on rollback — that would remove
-- the double-charge guard where it legitimately exists (prod).
SELECT 1;

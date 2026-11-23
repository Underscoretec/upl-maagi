-- +goose Up
-- Migration: Add Alt B foundation columns to financial.transactions
-- Purpose: Enable FinancialMovementCategory classification, source traceability,
--          and idempotency-key-based duplicate protection for the LedgerProjector (P3).
-- Date: 2026-05-19

ALTER TABLE financial.transactions
    ADD COLUMN IF NOT EXISTS category VARCHAR(64) NOT NULL DEFAULT 'unknown',
    ADD COLUMN IF NOT EXISTS source_type VARCHAR(64) NULL,
    ADD COLUMN IF NOT EXISTS source_id UUID NULL,
    ADD COLUMN IF NOT EXISTS idempotency_key TEXT NULL;

-- Unique partial index — guards against duplicate transactions on re-import
CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_tenant_idempotency_key
    ON financial.transactions(tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

-- Index for source lookups (e.g. "all transactions from import job X")
CREATE INDEX IF NOT EXISTS idx_transactions_source
    ON financial.transactions(source_type, source_id)
    WHERE source_type IS NOT NULL AND source_id IS NOT NULL;

-- Index for category-based reporting / future projections
CREATE INDEX IF NOT EXISTS idx_transactions_category
    ON financial.transactions(tenant_id, category);

COMMENT ON COLUMN financial.transactions.category IS
    'FinancialMovementCategory enum value. New code MUST set this; existing rows default to ''unknown''.';
COMMENT ON COLUMN financial.transactions.source_type IS
    'Originating-record kind: import_job, payment_batch, owner_advance, lease_payment, manual_entry, sales_offer, etc.';
COMMENT ON COLUMN financial.transactions.source_id IS
    'Originating-record UUID. Pair with source_type for back-tracing.';
COMMENT ON COLUMN financial.transactions.idempotency_key IS
    'Caller-provided idempotency key. Import sets import:{job_id}:{row_idx}; live writers usually leave NULL.';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_transactions_category;
DROP INDEX IF EXISTS financial.idx_transactions_source;
DROP INDEX IF EXISTS financial.uq_transactions_tenant_idempotency_key;
ALTER TABLE financial.transactions
    DROP COLUMN IF EXISTS idempotency_key,
    DROP COLUMN IF EXISTS source_id,
    DROP COLUMN IF EXISTS source_type,
    DROP COLUMN IF EXISTS category;

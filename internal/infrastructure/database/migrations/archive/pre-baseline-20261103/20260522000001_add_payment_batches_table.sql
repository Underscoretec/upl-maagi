-- +goose Up
-- Migration: Add financial.payment_batches and financial.payment_batch_rows tables
-- Purpose: Support the P6 batch-payout UX — preview, live status, and partial retry.
-- Date: 2026-05-22

-- Batch header: one record per operator-initiated payout run.
CREATE TABLE IF NOT EXISTS financial.payment_batches (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'pending'
                            CHECK (status IN ('pending','running','completed','failed')),
    total_rows  INTEGER     NOT NULL DEFAULT 0,
    succeeded_rows INTEGER  NOT NULL DEFAULT 0,
    failed_rows  INTEGER    NOT NULL DEFAULT 0,
    created_by  UUID        NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE financial.payment_batches IS
    'One record per operator-initiated owner-payout batch. Tracks aggregate progress and status.';

CREATE INDEX IF NOT EXISTS idx_payment_batches_tenant_id
    ON financial.payment_batches(tenant_id);

CREATE INDEX IF NOT EXISTS idx_payment_batches_status
    ON financial.payment_batches(status);

-- Per-owner row within a batch.
CREATE TABLE IF NOT EXISTS financial.payment_batch_rows (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id    UUID        NOT NULL REFERENCES financial.payment_batches(id) ON DELETE CASCADE,
    tenant_id   UUID        NOT NULL,
    owner_id    UUID        NOT NULL,
    owner_name  TEXT        NOT NULL DEFAULT '',
    state       TEXT        NOT NULL DEFAULT 'queued'
                            CHECK (state IN ('queued','running','succeeded','failed')),
    amount_amount   BIGINT  NULL,
    amount_currency TEXT    NULL,
    error_code  TEXT        NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE financial.payment_batch_rows IS
    'One record per owner per batch. state tracks individual payout progress.';

CREATE INDEX IF NOT EXISTS idx_payment_batch_rows_batch_id
    ON financial.payment_batch_rows(batch_id);

CREATE INDEX IF NOT EXISTS idx_payment_batch_rows_tenant_state
    ON financial.payment_batch_rows(tenant_id, state);

-- RLS policies: app_user may only see rows belonging to its current tenant.
ALTER TABLE financial.payment_batches ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_batch_rows ENABLE ROW LEVEL SECURITY;

CREATE POLICY payment_batches_tenant_isolation ON financial.payment_batches
    USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID);

CREATE POLICY payment_batch_rows_tenant_isolation ON financial.payment_batch_rows
    USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID);

-- +goose Down
DROP POLICY IF EXISTS payment_batch_rows_tenant_isolation ON financial.payment_batch_rows;
DROP POLICY IF EXISTS payment_batches_tenant_isolation ON financial.payment_batches;
DROP TABLE IF EXISTS financial.payment_batch_rows;
DROP TABLE IF EXISTS financial.payment_batches;

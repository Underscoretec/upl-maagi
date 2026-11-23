-- Migration: Create financial.ledger_adjustments table
-- Purpose: Phase 2b — introduces the LedgerAdjustment aggregate as the modeled,
--          approvable escape hatch for corrections to the read-only ledger.
--          Required for the Phase 2b refactor that retires the free-form
--          manual ledger-post endpoints (PostLedgerEntryModal.vue +
--          owner manual credit/debit endpoints) and routes all corrections
--          through this aggregate.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS financial.ledger_adjustments (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                   UUID NOT NULL,

    -- Target + counterparty
    target_account_id           UUID NOT NULL,
    target_account_type         VARCHAR(20) NOT NULL,
    counterparty_account_id     UUID,
    counterparty_account_type   VARCHAR(20),

    -- Financial
    amount                      JSONB NOT NULL,
    entry_type                  VARCHAR(20) NOT NULL,
    description                 TEXT NOT NULL,

    -- Traceability
    reason                      VARCHAR(50) NOT NULL,
    referenced_entry_id         UUID,
    supporting_document_ids     JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Lifecycle
    status                      VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_by                  UUID NOT NULL,
    approved_by                 UUID,
    approved_at                 TIMESTAMPTZ,
    second_approver_id          UUID,
    second_approved_at          TIMESTAMPTZ,
    rejected_by                 UUID,
    rejected_at                 TIMESTAMPTZ,
    rejection_reason            TEXT,
    posted_at                   TIMESTAMPTZ,
    posted_transaction_id       UUID,
    reversed_at                 TIMESTAMPTZ,
    reversed_by                 UUID,
    reverses_adjustment_id      UUID,

    -- Audit
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by                  UUID NOT NULL,
    version                     INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_adjustment_target_type CHECK (target_account_type IN ('renter', 'owner', 'agency', 'vendor')),
    CONSTRAINT chk_adjustment_status CHECK (status IN ('draft', 'pending_approval', 'approved', 'rejected', 'posted', 'reversed')),
    CONSTRAINT chk_adjustment_reason CHECK (reason IN ('data_entry_error', 'legal_settlement', 'migration_correction', 'bank_reconciliation', 'other'))
);

CREATE INDEX IF NOT EXISTS idx_ledger_adjustments_tenant_status ON financial.ledger_adjustments (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_ledger_adjustments_tenant_created ON financial.ledger_adjustments (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ledger_adjustments_target ON financial.ledger_adjustments (tenant_id, target_account_id, target_account_type);
CREATE INDEX IF NOT EXISTS idx_ledger_adjustments_referenced ON financial.ledger_adjustments (tenant_id, referenced_entry_id) WHERE referenced_entry_id IS NOT NULL;

ALTER TABLE financial.ledger_adjustments ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.ledger_adjustments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.ledger_adjustments
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

COMMENT ON TABLE financial.ledger_adjustments IS 'Approvable, reversible ledger corrections. The only UI-driven path to write to financial.ledger_entries (Phase 2b).';
COMMENT ON COLUMN financial.ledger_adjustments.description IS 'Mandatory explanation, minimum 20 characters, required at creation.';
COMMENT ON COLUMN financial.ledger_adjustments.supporting_document_ids IS 'Array of file IDs from the documents module. At least 1 required before submission.';
COMMENT ON COLUMN financial.ledger_adjustments.second_approver_id IS 'Set when amount exceeds the four-eyes threshold. Must be a different user than approved_by.';
COMMENT ON COLUMN financial.ledger_adjustments.reverses_adjustment_id IS 'Points to the original adjustment when this row is a reversal entry.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.ledger_adjustments;
-- +goose StatementEnd

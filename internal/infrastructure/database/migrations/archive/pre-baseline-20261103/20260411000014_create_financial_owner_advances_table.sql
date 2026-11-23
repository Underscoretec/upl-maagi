-- Migration: Create owner_advances and owner_advance_recoupments tables
-- Purpose: Phase 8 — Owner Advance Payments. Stores cash advances paid to owners
--          ahead of rent collection and the recoupment history against future rent receipts.
-- Date: 2026-04-11

-- +goose Up

-- ============================================================
-- Table: financial.owner_advances
-- One row per owner advance request/disbursement.
-- ============================================================

CREATE TABLE IF NOT EXISTS financial.owner_advances (
    id                          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                   UUID NOT NULL,
    owner_id                    UUID NOT NULL,
    property_id                 UUID,

    -- Monetary amounts (JSONB for multi-currency support — same pattern as ledger_entries)
    principal_amount            JSONB NOT NULL,
    fee_amount                  JSONB,
    outstanding_amount          JSONB NOT NULL,
    currency                    VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Lifecycle
    status                      VARCHAR(20) NOT NULL DEFAULT 'requested',
    requested_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at                 TIMESTAMPTZ,
    approved_by                 UUID,
    disbursed_at                TIMESTAMPTZ,
    fully_recouped_at           TIMESTAMPTZ,

    -- Recoupment policy
    recoupment_mode             VARCHAR(20) NOT NULL DEFAULT 'full',
    recoupment_rate             INTEGER,                   -- 1..100 when mode=percentage
    recoupment_fixed            JSONB,                     -- flat amount when mode=fixed_amount

    -- Ledger linkage
    disbursement_transaction_id UUID,

    -- Context
    reason                      TEXT NOT NULL,
    notes                       TEXT,
    attachment_file_ids         JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Standard audit columns
    metadata                    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by                  UUID NOT NULL,
    updated_by                  UUID NOT NULL,
    version                     INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_owner_advance_status CHECK (status IN (
        'requested', 'approved', 'rejected', 'disbursed',
        'partially_recouped', 'fully_recouped', 'written_off'
    )),
    CONSTRAINT chk_owner_advance_recoupment_mode CHECK (
        recoupment_mode IN ('full', 'percentage', 'fixed_amount')
    ),
    CONSTRAINT chk_owner_advance_rate_requires_percentage CHECK (
        recoupment_rate IS NULL OR (recoupment_mode = 'percentage' AND recoupment_rate BETWEEN 1 AND 100)
    )
);

COMMENT ON TABLE financial.owner_advances IS
    'Owner advance payments — cash disbursed to an owner ahead of rent collection, '
    'recoverable from future rent receipts. Not an expense — it is a receivable.';
COMMENT ON COLUMN financial.owner_advances.outstanding_amount IS
    'Remaining principal to be recouped; decreases with each rent receipt recoupment.';
COMMENT ON COLUMN financial.owner_advances.recoupment_mode IS
    'Policy for recovery: full = 100% of net rent, percentage = N%, fixed_amount = flat sum/month.';
COMMENT ON COLUMN financial.owner_advances.disbursement_transaction_id IS
    'Ledger transaction ID posted when cash was disbursed (source_type = owner_advance_disbursement).';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_owner_advances_tenant
    ON financial.owner_advances (tenant_id);

CREATE INDEX IF NOT EXISTS idx_owner_advances_tenant_owner
    ON financial.owner_advances (tenant_id, owner_id);

CREATE INDEX IF NOT EXISTS idx_owner_advances_tenant_status
    ON financial.owner_advances (tenant_id, status);

-- Partial index used by GetOpenByOwner (recoupment drain path — hot query)
CREATE INDEX IF NOT EXISTS idx_owner_advances_open
    ON financial.owner_advances (tenant_id, owner_id, requested_at)
    WHERE status IN ('disbursed', 'partially_recouped');

-- Row-Level Security — same pattern as financial.expenses (Rev 10)
ALTER TABLE financial.owner_advances ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.owner_advances FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.owner_advances
    FOR ALL
    USING (tenant_id = app.current_tenant());

-- ============================================================
-- Table: financial.owner_advance_recoupments
-- Append-only audit trail of each partial recovery event.
-- ============================================================

CREATE TABLE IF NOT EXISTS financial.owner_advance_recoupments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    advance_id      UUID NOT NULL REFERENCES financial.owner_advances (id) ON DELETE CASCADE,
    payment_id      UUID NOT NULL,               -- the rent payment that triggered recoupment
    amount          JSONB NOT NULL,              -- amount recouped this round
    remaining_after JSONB NOT NULL,              -- outstanding balance after this entry
    recouped_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    transaction_id  UUID NOT NULL,               -- shared ledger transaction ID
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by      UUID NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by      UUID NOT NULL
);

COMMENT ON TABLE financial.owner_advance_recoupments IS
    'Append-only audit trail of each amount recovered from a rent payment against an owner advance.';
COMMENT ON COLUMN financial.owner_advance_recoupments.transaction_id IS
    'Ledger transaction ID of the split rent receipt entry (source_type = owner_advance_recoupment).';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_advance_recoupments_advance
    ON financial.owner_advance_recoupments (tenant_id, advance_id);

CREATE INDEX IF NOT EXISTS idx_advance_recoupments_payment
    ON financial.owner_advance_recoupments (tenant_id, payment_id);

-- Row-Level Security
ALTER TABLE financial.owner_advance_recoupments ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.owner_advance_recoupments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.owner_advance_recoupments
    FOR ALL
    USING (tenant_id = app.current_tenant());

-- +goose Down

DROP TABLE IF EXISTS financial.owner_advance_recoupments;
DROP TABLE IF EXISTS financial.owner_advances;

-- +goose Up
-- Migration: financial.disbursement
-- Purpose: Tracks payout disbursements from agency to any payee type.
--          Supports a multi-step lifecycle: draft → pending_signature →
--          deposited → confirmed → validated. Cancellation and failure are
--          terminal exits at any pre-validated step.
-- Date: 2026-05-25

CREATE TABLE IF NOT EXISTS financial.disbursement (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by  UUID        NOT NULL,
    updated_by  UUID        NOT NULL,

    -- ── Payee ────────────────────────────────────────────────────────────
    -- payee_type identifies the category of recipient
    payee_type  TEXT        NOT NULL
                CHECK (payee_type IN ('owner', 'vendor', 'renter', 'tax_authority', 'other')),
    payee_id    UUID        NOT NULL,

    -- Frozen snapshot of payee data at creation time (resilient to profile changes)
    payee_snapshot  JSONB   NOT NULL,

    -- ── Amount ───────────────────────────────────────────────────────────
    -- Stored as Money JSONB: {"amount": <int64 minor units>, "currency": "<ISO 4217>"}
    amount      JSONB       NOT NULL,

    -- ── Payment method ────────────────────────────────────────────────────
    method      TEXT        NOT NULL
                CHECK (method IN (
                    'bank_transfer',
                    'mobile_money',
                    'cash',
                    'check',
                    'wire_swift',
                    'other'
                )),

    -- ── Destination ───────────────────────────────────────────────────────
    -- Nullable for cash / in-person payments where no registered destination exists
    destination_id  UUID    REFERENCES financial.payment_destination(id) ON DELETE SET NULL,

    -- Frozen snapshot of destination data at creation time
    destination_snapshot    JSONB,

    -- ── Lifecycle status ─────────────────────────────────────────────────
    -- State machine:
    --   draft → pending_signature → deposited → confirmed → validated
    --   Any pre-validated state → cancelled (terminal)
    --   Any pre-validated state → failed (terminal)
    status      TEXT        NOT NULL DEFAULT 'draft'
                CHECK (status IN (
                    'draft',
                    'pending_signature',
                    'deposited',
                    'confirmed',
                    'validated',
                    'cancelled',
                    'failed'
                )),

    -- ── Lifecycle audit fields ────────────────────────────────────────────
    -- pending_signature step
    signature_requested_at  TIMESTAMPTZ,
    signature_requested_by  UUID,

    -- deposited step
    deposited_at            TIMESTAMPTZ,
    deposited_by            UUID,
    deposit_document_id     UUID,       -- reference to document storage

    -- confirmed step
    confirmed_at            TIMESTAMPTZ,
    confirmed_by            UUID,
    confirmation_document_id UUID,

    -- validated step
    validated_at            TIMESTAMPTZ,
    validated_by            UUID,

    -- cancelled step
    cancelled_at            TIMESTAMPTZ,
    cancelled_by            UUID,
    cancellation_reason     TEXT,

    -- failed step
    failed_at               TIMESTAMPTZ,
    failed_by               UUID,
    failure_reason          TEXT,

    -- ── Linkage ──────────────────────────────────────────────────────────
    -- Optional link back to the owner statement / invoice / expense that
    -- triggered this disbursement
    source_type             TEXT,       -- e.g. 'owner_statement', 'invoice', 'manual'
    source_id               UUID,

    -- Optional ledger transaction recorded when disbursement is validated
    ledger_transaction_id   UUID,

    -- ── Operator notes ────────────────────────────────────────────────────
    notes       TEXT        NOT NULL DEFAULT '',
    reference   TEXT        NOT NULL DEFAULT '',   -- operator reference / memo

    metadata    JSONB       NOT NULL DEFAULT '{}'::jsonb
);

COMMENT ON TABLE financial.disbursement IS
    'Tracks outbound payments (disbursements) from the agency to any payee. '
    'Drives a multi-step approval/confirmation lifecycle before funds are '
    'considered released.';

COMMENT ON COLUMN financial.disbursement.amount IS
    'Disbursement amount in minor currency units. '
    'Format: {"amount": <int64>, "currency": "<ISO 4217>"}.';

COMMENT ON COLUMN financial.disbursement.payee_snapshot IS
    'Frozen copy of payee identity at creation time. Allows audit even if '
    'the payee record is later modified or deleted.';

COMMENT ON COLUMN financial.disbursement.destination_snapshot IS
    'Frozen copy of the destination details at creation time. NULL for '
    'cash / in-person payments with no registered destination.';

COMMENT ON COLUMN financial.disbursement.status IS
    'Lifecycle state. Transitions: draft → pending_signature → deposited → '
    'confirmed → validated. Terminal exits: cancelled, failed.';

COMMENT ON COLUMN financial.disbursement.ledger_transaction_id IS
    'Set by the application service when the disbursement is validated and a '
    'ledger transaction is posted.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_disbursement_tenant
    ON financial.disbursement(tenant_id);

CREATE INDEX IF NOT EXISTS idx_disbursement_payee
    ON financial.disbursement(tenant_id, payee_type, payee_id);

CREATE INDEX IF NOT EXISTS idx_disbursement_status
    ON financial.disbursement(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_disbursement_destination
    ON financial.disbursement(destination_id)
    WHERE destination_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_disbursement_source
    ON financial.disbursement(tenant_id, source_type, source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_disbursement_created_at
    ON financial.disbursement(tenant_id, created_at DESC);

-- Row Level Security — convention: app.current_tenant() helper + FORCE so
-- the table owner (maggi_user) cannot silently bypass tenant isolation.
-- Pattern set by 20260318000001 (RLS Wave 1); see
-- docs/implementation/security/dynamic-credentials/rls-table-inventory.md.
ALTER TABLE financial.disbursement ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.disbursement FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.disbursement
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON financial.disbursement;
DROP INDEX IF EXISTS financial.idx_disbursement_created_at;
DROP INDEX IF EXISTS financial.idx_disbursement_source;
DROP INDEX IF EXISTS financial.idx_disbursement_destination;
DROP INDEX IF EXISTS financial.idx_disbursement_status;
DROP INDEX IF EXISTS financial.idx_disbursement_payee;
DROP INDEX IF EXISTS financial.idx_disbursement_tenant;
DROP TABLE IF EXISTS financial.disbursement;

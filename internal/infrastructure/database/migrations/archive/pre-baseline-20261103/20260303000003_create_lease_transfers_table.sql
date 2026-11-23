-- +goose Up
-- Migration: Create lease_transfers table
-- Purpose: Track lease transfers between renters with deposit handling
-- Date: 2026-03-03

CREATE TABLE IF NOT EXISTS rental.lease_transfers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,

    -- Transfer number (unique per tenant+lease)
    transfer_number INT NOT NULL DEFAULT 1,

    -- Parties
    from_renter_id UUID NOT NULL,
    to_renter_id UUID NOT NULL,

    -- Transfer details
    transfer_type VARCHAR(30) NOT NULL DEFAULT 'full_transfer'
        CHECK (transfer_type IN ('full_transfer', 'sublease', 'assignment')),
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'pending_approval', 'approved', 'rejected', 'completed', 'cancelled')),
    effective_date DATE NOT NULL,
    description TEXT NOT NULL,

    -- Financial terms
    deposit_action VARCHAR(20) NOT NULL DEFAULT 'transfer'
        CHECK (deposit_action IN ('transfer', 'refund_and_collect', 'retain')),
    new_monthly_rent JSONB,
    transfer_fee JSONB,

    -- Approval
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    rejected_by UUID,
    rejected_at TIMESTAMPTZ,
    rejection_reason TEXT,

    -- Completion
    completed_at TIMESTAMPTZ,

    -- Documents
    signed_contract_url TEXT,

    -- Audit
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INT NOT NULL DEFAULT 1
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_lease_transfers_tenant_id ON rental.lease_transfers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_lease_transfers_lease_id ON rental.lease_transfers(lease_id);
CREATE INDEX IF NOT EXISTS idx_lease_transfers_status ON rental.lease_transfers(status);
CREATE INDEX IF NOT EXISTS idx_lease_transfers_from_renter ON rental.lease_transfers(from_renter_id);
CREATE INDEX IF NOT EXISTS idx_lease_transfers_to_renter ON rental.lease_transfers(to_renter_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_lease_transfers_tenant_lease_number
    ON rental.lease_transfers(tenant_id, lease_id, transfer_number);

-- RLS
ALTER TABLE rental.lease_transfers ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON rental.lease_transfers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Comments
COMMENT ON TABLE rental.lease_transfers IS 'Tracks lease transfers between renters';
COMMENT ON COLUMN rental.lease_transfers.transfer_type IS 'full_transfer: complete handover, sublease: temporary sub-let, assignment: legal assignment';
COMMENT ON COLUMN rental.lease_transfers.deposit_action IS 'transfer: deposit moves to new renter, refund_and_collect: refund old + collect new, retain: keep as-is';

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_transfers;
DROP TABLE IF EXISTS rental.lease_transfers;

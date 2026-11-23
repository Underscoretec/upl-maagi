-- Migration: Lease Parties for Multi-Party Leases
-- Purpose: Support roommates, co-renters, guarantors in lease agreements
-- Date: 2025-12-29
-- Based on: Phase 3 - Lease Workflow Updates

-- +goose Up

-- ============================================================================
-- PART 1: Create lease_parties table
-- ============================================================================

CREATE TABLE IF NOT EXISTS rental.lease_parties (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    renter_id UUID NOT NULL,

    -- Party details
    role VARCHAR(30) NOT NULL DEFAULT 'co_renter',
    responsible_share INTEGER, -- Percentage of rent responsibility (0-100)

    -- Status
    is_active BOOLEAN NOT NULL DEFAULT true,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at TIMESTAMPTZ,
    leave_reason TEXT,

    -- Signing
    has_signed BOOLEAN NOT NULL DEFAULT false,
    signed_at TIMESTAMPTZ,
    signature_url TEXT,

    -- Notes
    notes TEXT,

    -- Audit
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Constraints
    CONSTRAINT fk_lease_parties_tenant FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_lease_parties_lease FOREIGN KEY (lease_id)
        REFERENCES rental.leases(id) ON DELETE CASCADE,
    CONSTRAINT fk_lease_parties_renter FOREIGN KEY (renter_id)
        REFERENCES rental.renters(id) ON DELETE CASCADE,
    CONSTRAINT lease_parties_role_check CHECK (
        role IN ('primary_renter', 'co_renter', 'occupant', 'guarantor', 'cosigner', 'authorized_agent')
    ),
    CONSTRAINT lease_parties_responsible_share_check CHECK (
        responsible_share IS NULL OR (responsible_share >= 0 AND responsible_share <= 100)
    )
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_lease_parties_tenant_id ON rental.lease_parties(tenant_id);
CREATE INDEX IF NOT EXISTS idx_lease_parties_lease_id ON rental.lease_parties(lease_id);
CREATE INDEX IF NOT EXISTS idx_lease_parties_renter_id ON rental.lease_parties(renter_id);
CREATE INDEX IF NOT EXISTS idx_lease_parties_role ON rental.lease_parties(role);
CREATE INDEX IF NOT EXISTS idx_lease_parties_active ON rental.lease_parties(is_active) WHERE is_active = true;

-- Unique constraint: A renter can only be a party to a lease once
CREATE UNIQUE INDEX IF NOT EXISTS idx_lease_parties_unique_renter_lease
ON rental.lease_parties(lease_id, renter_id) WHERE is_active = true;

-- Comments
COMMENT ON TABLE rental.lease_parties IS 'Parties associated with a lease (renters, co-renters, guarantors, etc.)';
COMMENT ON COLUMN rental.lease_parties.role IS 'Party role: primary_renter, co_renter, occupant, guarantor, cosigner, authorized_agent';
COMMENT ON COLUMN rental.lease_parties.responsible_share IS 'Percentage of rent responsibility (0-100), null means equal split';
COMMENT ON COLUMN rental.lease_parties.has_signed IS 'Whether the party has signed the lease agreement';
COMMENT ON COLUMN rental.lease_parties.is_active IS 'Whether the party is still active on the lease';

-- ============================================================================
-- PART 2: Add send_portal_invite to leases for activation workflow
-- ============================================================================

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS send_portal_invite BOOLEAN DEFAULT false;

COMMENT ON COLUMN rental.leases.send_portal_invite IS 'Whether to send portal invite to renters on lease activation';

-- +goose Down

-- Remove send_portal_invite column
ALTER TABLE rental.leases DROP COLUMN IF EXISTS send_portal_invite;

-- Drop lease_parties table and indexes
DROP INDEX IF EXISTS rental.idx_lease_parties_unique_renter_lease;
DROP INDEX IF EXISTS rental.idx_lease_parties_active;
DROP INDEX IF EXISTS rental.idx_lease_parties_role;
DROP INDEX IF EXISTS rental.idx_lease_parties_renter_id;
DROP INDEX IF EXISTS rental.idx_lease_parties_lease_id;
DROP INDEX IF EXISTS rental.idx_lease_parties_tenant_id;
DROP TABLE IF EXISTS rental.lease_parties;

-- +goose Up
-- Migration: Create lease_party_events table
-- Purpose: Audit trail for all party changes on leases (add, remove, role change)
-- Date: 2026-03-03

CREATE TABLE IF NOT EXISTS rental.lease_party_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,
    lease_party_id UUID,
    renter_id UUID NOT NULL,

    -- Event details
    event_type VARCHAR(30) NOT NULL
        CHECK (event_type IN ('party_added', 'party_removed', 'role_changed', 'share_changed', 'signed')),
    previous_role VARCHAR(30),
    new_role VARCHAR(30),
    previous_share INT,
    new_share INT,
    reason TEXT,

    -- Audit
    performed_by UUID NOT NULL,
    performed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Metadata
    metadata JSONB
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_lease_party_events_tenant_id ON rental.lease_party_events(tenant_id);
CREATE INDEX IF NOT EXISTS idx_lease_party_events_lease_id ON rental.lease_party_events(lease_id);
CREATE INDEX IF NOT EXISTS idx_lease_party_events_renter_id ON rental.lease_party_events(renter_id);
CREATE INDEX IF NOT EXISTS idx_lease_party_events_type ON rental.lease_party_events(event_type);
CREATE INDEX IF NOT EXISTS idx_lease_party_events_performed_at ON rental.lease_party_events(performed_at);

-- RLS
ALTER TABLE rental.lease_party_events ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON rental.lease_party_events
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

COMMENT ON TABLE rental.lease_party_events IS 'Audit trail for all lease party changes';

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_party_events;
DROP TABLE IF EXISTS rental.lease_party_events;

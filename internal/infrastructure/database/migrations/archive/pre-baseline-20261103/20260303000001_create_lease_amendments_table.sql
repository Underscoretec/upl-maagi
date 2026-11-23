-- +goose Up
-- +goose StatementBegin

-- Migration: Create lease_amendments table
-- Purpose: Track mid-lease changes (rent adjustments, term extensions, modifications)
--          with full audit trail while preserving original lease values.
-- Date: 2026-03-03

CREATE TABLE IF NOT EXISTS rental.lease_amendments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    amendment_number VARCHAR(20) NOT NULL,
    effective_date DATE NOT NULL,
    description TEXT NOT NULL,
    amendment_type VARCHAR(30) NOT NULL CHECK (amendment_type IN (
        'rent_change', 'term_extension', 'term_modification', 'party_change', 'other'
    )),

    -- Structured change record (nullable — set only what changed)
    previous_rent JSONB,
    new_rent JSONB,
    previous_end_date DATE,
    new_end_date DATE,
    term_changes JSONB,

    -- Approval / Signing
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN (
        'draft', 'pending_approval', 'approved', 'rejected', 'superseded'
    )),
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    rejected_by UUID,
    rejected_at TIMESTAMP WITH TIME ZONE,
    rejection_reason TEXT,
    signed_contract_url TEXT,

    -- Audit
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_lease_amendments_tenant_id ON rental.lease_amendments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_lease_amendments_lease_id ON rental.lease_amendments(lease_id);
CREATE INDEX IF NOT EXISTS idx_lease_amendments_status ON rental.lease_amendments(status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_lease_amendments_number ON rental.lease_amendments(tenant_id, lease_id, amendment_number);

-- Foreign key to leases
ALTER TABLE rental.lease_amendments
    ADD CONSTRAINT fk_lease_amendments_lease
    FOREIGN KEY (lease_id) REFERENCES rental.leases(id) ON DELETE CASCADE;

-- Enable RLS
ALTER TABLE rental.lease_amendments ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON rental.lease_amendments
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Comments
COMMENT ON TABLE rental.lease_amendments IS 'Tracks mid-lease changes (rent, dates, terms) with full audit trail';
COMMENT ON COLUMN rental.lease_amendments.amendment_number IS 'Human-readable identifier, e.g. AMD-001, scoped to lease';
COMMENT ON COLUMN rental.lease_amendments.previous_rent IS 'Original rent amount before amendment (domain.Money JSONB)';
COMMENT ON COLUMN rental.lease_amendments.new_rent IS 'New rent amount after amendment (domain.Money JSONB)';
COMMENT ON COLUMN rental.lease_amendments.term_changes IS 'Structured JSONB of other term changes, e.g. {"pets_allowed": true}';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rental.lease_amendments;
-- +goose StatementEnd

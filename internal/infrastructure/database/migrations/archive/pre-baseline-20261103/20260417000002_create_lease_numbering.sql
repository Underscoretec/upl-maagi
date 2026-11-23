-- +goose Up
-- Migration: Create lease numbering scheme tables
-- Purpose: Allow each tenant to configure a custom lease numbering format
--          with versioned schemes and atomic sequence counters.
-- Date: 2026-04-17

-- Versioned numbering schemes per tenant.
-- Only one active scheme per tenant (where replaced_at IS NULL).
-- Old schemes are kept for audit trail.
CREATE TABLE IF NOT EXISTS tenant.lease_numbering_schemes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenant.organizations(id),
    template        VARCHAR(200) NOT NULL,
    prefix          VARCHAR(20) DEFAULT '',
    seq_reset_mode  VARCHAR(20) NOT NULL DEFAULT 'yearly',
    seq_padding     INT NOT NULL DEFAULT 4,
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    replaced_at     TIMESTAMPTZ,
    created_by      UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE tenant.lease_numbering_schemes IS
    'Versioned lease numbering configuration per tenant. Only one active scheme per tenant (where replaced_at IS NULL). Old schemes are kept for audit.';

COMMENT ON COLUMN tenant.lease_numbering_schemes.template IS
    'Token-based format string. Tokens: {PREFIX}, {YYYY}, {YY}, {MM}, {DD}, {SEQ}, {SEQ:N}, {PROP}, {UNIT}, {RAND}';

COMMENT ON COLUMN tenant.lease_numbering_schemes.seq_reset_mode IS
    'Controls when the sequence counter resets: yearly = resets Jan 1, monthly = resets on the 1st, never = global counter.';

-- Partial index: fast lookup for the active scheme per tenant.
CREATE INDEX IF NOT EXISTS idx_lease_numbering_tenant_active
    ON tenant.lease_numbering_schemes(tenant_id) WHERE replaced_at IS NULL;

-- Atomic sequence counters for lease number generation.
-- scope_key varies by reset mode: "2026" for yearly, "202604" for monthly, "global" for never.
CREATE TABLE IF NOT EXISTS tenant.lease_sequence_counters (
    tenant_id   UUID NOT NULL,
    scope_key   VARCHAR(20) NOT NULL,
    next_value  BIGINT NOT NULL DEFAULT 1,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, scope_key)
);

COMMENT ON TABLE tenant.lease_sequence_counters IS
    'Atomic sequence counters for lease numbering. Incremented via UPSERT + RETURNING to guarantee uniqueness under concurrent access.';

-- RLS: tenant isolation for lease_numbering_schemes
ALTER TABLE tenant.lease_numbering_schemes ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.lease_numbering_schemes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.lease_numbering_schemes
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- RLS: tenant isolation for lease_sequence_counters
ALTER TABLE tenant.lease_sequence_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.lease_sequence_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.lease_sequence_counters
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Grant access to app_user role (matches existing CRUD grants pattern)
GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.lease_numbering_schemes TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.lease_sequence_counters TO app_user;

-- Confirmation flag: set to true after tenant confirms their scheme before first import.
-- Reset to false when the scheme is changed.
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS lease_numbering_confirmed BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN tenant.organizations.lease_numbering_confirmed IS
    'Set to true after the tenant explicitly confirms their lease numbering scheme before their first import. Reset to false when the scheme is changed.';

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON tenant.lease_sequence_counters;
DROP POLICY IF EXISTS tenant_isolation ON tenant.lease_numbering_schemes;
ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS lease_numbering_confirmed;
DROP TABLE IF EXISTS tenant.lease_sequence_counters;
DROP TABLE IF EXISTS tenant.lease_numbering_schemes;

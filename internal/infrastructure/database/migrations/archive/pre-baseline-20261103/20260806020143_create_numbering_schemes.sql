-- +goose Up
-- Migration: Create consolidated tenant numbering schemes
-- Purpose: Tenant-configurable, document-type-keyed numbering (invoice first;
--          extensible to receipt/disbursement/…). Generalizes the lease
--          numbering mechanism (tenant.lease_numbering_schemes) into one table
--          keyed by document_type, per docs/proposals/customizations/01-framework-proposal.md
--          ("Numérotation") and docs/implementation/agency/financial/invoice/08-legacy-invoice-import.md §6.3.
-- Date: 2026-08-06

-- Versioned numbering schemes per (tenant, document_type).
-- Active scheme = replaced_at IS NULL; old schemes kept for audit.
CREATE TABLE IF NOT EXISTS tenant.numbering_schemes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenant.organizations(id),
    document_type   VARCHAR(30) NOT NULL,
    template        VARCHAR(200) NOT NULL,
    prefix          VARCHAR(20) DEFAULT '',
    seq_reset_mode  VARCHAR(20) NOT NULL DEFAULT 'yearly',
    seq_padding     INT NOT NULL DEFAULT 4,
    confirmed       BOOLEAN NOT NULL DEFAULT false,
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    replaced_at     TIMESTAMPTZ,
    created_by      UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE tenant.numbering_schemes IS
    'Versioned per-(tenant, document_type) numbering configuration. Active scheme = replaced_at IS NULL. Old schemes kept for audit.';
COMMENT ON COLUMN tenant.numbering_schemes.template IS
    'Token-based format string. Tokens: {PREFIX}, {YYYY}, {YY}, {MM}, {DD}, {SEQ}, {SEQ:N}, {RAND}, plus context tokens (e.g. {LEASE_CODE}, {OWNER_CODE}).';
COMMENT ON COLUMN tenant.numbering_schemes.seq_reset_mode IS
    'When the sequence counter resets: yearly (Jan 1), monthly (the 1st), or never (global).';
COMMENT ON COLUMN tenant.numbering_schemes.confirmed IS
    'Set true after the tenant confirms this scheme (e.g. before a first import). New/updated schemes start unconfirmed.';

-- Exactly one active scheme per (tenant, document_type).
CREATE UNIQUE INDEX IF NOT EXISTS uq_numbering_schemes_active
    ON tenant.numbering_schemes(tenant_id, document_type) WHERE replaced_at IS NULL;

-- Atomic sequence counters per (tenant, document_type, scope).
-- scope_key: "2026" (yearly), "202608" (monthly), "global" (never).
CREATE TABLE IF NOT EXISTS tenant.numbering_sequence_counters (
    tenant_id     UUID NOT NULL,
    document_type VARCHAR(30) NOT NULL,
    scope_key     VARCHAR(20) NOT NULL,
    next_value    BIGINT NOT NULL DEFAULT 1,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, document_type, scope_key)
);

COMMENT ON TABLE tenant.numbering_sequence_counters IS
    'Atomic per-(tenant, document_type, scope) counters. Incremented via UPSERT + RETURNING to guarantee uniqueness under concurrent access.';

-- RLS: tenant isolation via the app.current_tenant() helper + FORCE (repo convention).
ALTER TABLE tenant.numbering_schemes ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.numbering_schemes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.numbering_schemes
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tenant.numbering_sequence_counters ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.numbering_sequence_counters FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.numbering_sequence_counters
    FOR ALL USING (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.numbering_schemes TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON tenant.numbering_sequence_counters TO app_user;

-- Seed a default invoice scheme for every org lacking an active one, so it is
-- visible/editable in Settings. The system also works without this row — the Go
-- code falls back to numbering.DefaultScheme(invoice) when no row exists.
-- (migration_role is BYPASSRLS, so this INSERT is not blocked by the policy above.)
INSERT INTO tenant.numbering_schemes (tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding, created_by)
SELECT o.id, 'invoice', 'INV-{RENTER_CODE}-{YYYY}-{SEQ}', 'INV', 'yearly', 4, o.id
FROM tenant.organizations o
WHERE NOT EXISTS (
    SELECT 1 FROM tenant.numbering_schemes s
    WHERE s.tenant_id = o.id AND s.document_type = 'invoice' AND s.replaced_at IS NULL
);

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON tenant.numbering_sequence_counters;
DROP POLICY IF EXISTS tenant_isolation ON tenant.numbering_schemes;
DROP TABLE IF EXISTS tenant.numbering_sequence_counters;
DROP TABLE IF EXISTS tenant.numbering_schemes;

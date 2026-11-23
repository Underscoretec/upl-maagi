-- Migration: Create financial.historical_commission_rates table
-- Purpose: P6 — store per-owner per-period commission rates derived from the
--          legacy disbursement CSV (Paiement_Proprietaire_*.csv). Populated by
--          OwnerDisbursementImportProcessor and consumed by CommissionLookupService
--          so that LedgerPostingService can apply per-statement commission accuracy
--          to historical renter payments (D4 Approach 3).
--
-- Design notes:
--   - property_id is nullable: the legacy CSV does not always carry per-property
--     granularity. NULL means "applies to all properties for this owner".
--   - rate is stored as a percentage (0-100), not a decimal (0-1).
--   - source_statement_id links back to the legacy idreleve column for audit.
--   - RLS uses the standard tenant_isolation policy mirroring agency_accounts.
--   - period_end is inclusive; consumers query WHERE period_start <= asOf AND asOf <= period_end.
-- Date: 2026-05-17

-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS financial.historical_commission_rates (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID        NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    owner_id            UUID        NOT NULL,
    property_id         UUID        NULL,
    period_start        DATE        NOT NULL,
    period_end          DATE        NOT NULL,
    rate                NUMERIC(5,2) NOT NULL,
    source_statement_id VARCHAR(64) NULL,
    notes               TEXT        NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by          UUID        NULL,

    CONSTRAINT chk_hcr_period_order    CHECK (period_end >= period_start),
    CONSTRAINT chk_hcr_rate_range      CHECK (rate >= 0 AND rate <= 100)
);

COMMENT ON TABLE financial.historical_commission_rates IS
    'Per-owner per-period commission rates derived from the legacy disbursement export (Paiement_Proprietaire_*.csv). '
    'Populated by OwnerDisbursementImportProcessor during P6 import. '
    'Consumed by CommissionLookupService to apply per-statement commission accuracy to historical renter payments.';

COMMENT ON COLUMN financial.historical_commission_rates.owner_id IS
    'Owner UUID. References owner.owners(id) logically (no FK to avoid cross-schema migration ordering issues).';
COMMENT ON COLUMN financial.historical_commission_rates.property_id IS
    'Property UUID or NULL. NULL means this rate applies to all properties for the owner.';
COMMENT ON COLUMN financial.historical_commission_rates.period_start IS
    'Start of the statement period (inclusive). Derived from datereleve in the legacy CSV (month-start).';
COMMENT ON COLUMN financial.historical_commission_rates.period_end IS
    'End of the statement period (inclusive). Derived from datereleve in the legacy CSV (month-end).';
COMMENT ON COLUMN financial.historical_commission_rates.rate IS
    'Commission rate as a percentage (0–100). Computed as: (total_recouvre − total_depense − caution − solde_a_reverser + solde_anciens_restant) / total_recouvre × 100.';
COMMENT ON COLUMN financial.historical_commission_rates.source_statement_id IS
    'Legacy idreleve value — links this rate record back to the original statement for audit.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_hcr_tenant_owner_period
    ON financial.historical_commission_rates(tenant_id, owner_id, period_start, period_end);

CREATE INDEX IF NOT EXISTS idx_hcr_tenant_owner
    ON financial.historical_commission_rates(tenant_id, owner_id);

-- Row-Level Security: mirror the standard tenant_isolation policy used by
-- other financial tables (e.g. agency_accounts).
ALTER TABLE financial.historical_commission_rates ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON financial.historical_commission_rates;

CREATE POLICY tenant_isolation ON financial.historical_commission_rates
    USING (tenant_id = current_setting('app.current_tenant_id', TRUE)::UUID);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON financial.historical_commission_rates;
ALTER TABLE financial.historical_commission_rates DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS financial.idx_hcr_tenant_owner_period;
DROP INDEX IF EXISTS financial.idx_hcr_tenant_owner;

DROP TABLE IF EXISTS financial.historical_commission_rates;

-- +goose StatementEnd

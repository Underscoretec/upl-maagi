-- Migration: fiscal years, yearly tax files (dossiers), DGI notices as assessments and instalments as obligations (increment P0.2)
-- Purpose: second step of the property tax redesign (docs/proposals/owner/tax/property-tax-management-redesign.md §3, §6.1, §8):
--   * tax.fiscal_years: one per tenant, country and year, with the rule set it uses and its status (open, closing, closed).
--   * tax.annual_dossiers: the yearly tax file of one taxable asset for the taxpayer of 1 January. The taxpayer never
--     changes during the year; current owner, registered taxpayer and funding party are kept apart (§5.6), with the
--     fiscal mutation status. Unique per tenant, 1 January taxpayer, asset and fiscal year.
--   * tax.tax_notices becomes the assessment (the DGI notice) in place: dossier, amounts per tax (IRF, IPF, TVHA,
--     penalties) in minor units, currency, source (manual, import) and verification (recorded, imported_unverified).
--     Only an assessment creates obligations; estimates live on the dossier.
--   * tax.tax_installments becomes the obligation in place: dossier, source assessment and source (assessment,
--     import, manual).
--   * tax.tax_declarations gains dossier_id (the declaration workflow itself is increment P1.3).
-- Date: 2026-12-19
-- Additive and idempotent, migration_role-runnable (no superuser-only operations). Existing rows keep their ids;
-- linking imported records to dossiers is done by the import and the fiscal year opening, not here.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.fiscal_years (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL,
    country_code  text NOT NULL,
    fiscal_year   integer NOT NULL CHECK (fiscal_year BETWEEN 2000 AND 2200),
    rule_set_id   text NOT NULL DEFAULT '',
    status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closing', 'closed')),
    opened_by     uuid,
    opened_at     timestamptz NOT NULL DEFAULT now(),
    closed_by     uuid,
    closed_at     timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS fiscal_years_tenant_country_year ON tax.fiscal_years (tenant_id, country_code, fiscal_year);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.annual_dossiers (
    id                            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                     uuid NOT NULL,
    fiscal_year_id                uuid NOT NULL REFERENCES tax.fiscal_years (id) ON DELETE CASCADE,
    taxable_asset_id              uuid NOT NULL REFERENCES tax.taxable_assets (id) ON DELETE RESTRICT,
    taxpayer_profile_id           uuid REFERENCES tax.property_tax_accounts (id) ON DELETE SET NULL,
    taxpayer_owner_id             uuid NOT NULL,
    current_owner_id              uuid,
    registered_taxpayer_owner_id  uuid,
    funding_party_owner_id        uuid,
    mutation_status               text NOT NULL DEFAULT 'not_started' CHECK (mutation_status IN ('not_started', 'filed', 'completed')),
    engagement_id                 uuid,
    status                        text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    currency                      text NOT NULL DEFAULT '',
    carried_forward_arrears       bigint NOT NULL DEFAULT 0 CHECK (carried_forward_arrears >= 0),
    origin                        text NOT NULL DEFAULT 'manual' CHECK (origin IN ('fiscal_year_open', 'manual', 'import')),
    created_by                    uuid,
    created_at                    timestamptz NOT NULL DEFAULT now(),
    updated_by                    uuid,
    updated_at                    timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS annual_dossiers_unique_taxpayer_asset_year
    ON tax.annual_dossiers (tenant_id, taxpayer_owner_id, taxable_asset_id, fiscal_year_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS annual_dossiers_year ON tax.annual_dossiers (tenant_id, fiscal_year_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS annual_dossiers_asset ON tax.annual_dossiers (tenant_id, taxable_asset_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    ADD COLUMN IF NOT EXISTS dossier_id uuid REFERENCES tax.annual_dossiers (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS irf_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS ipf_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tvha_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS penalties_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS source text NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS verification text NOT NULL DEFAULT 'recorded';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_amounts_check,
    DROP CONSTRAINT IF EXISTS tax_notices_source_check,
    DROP CONSTRAINT IF EXISTS tax_notices_verification_check,
    ADD CONSTRAINT tax_notices_amounts_check CHECK (irf_amount >= 0 AND ipf_amount >= 0 AND tvha_amount >= 0 AND penalties_amount >= 0),
    ADD CONSTRAINT tax_notices_source_check CHECK (source IN ('manual', 'import')),
    ADD CONSTRAINT tax_notices_verification_check CHECK (verification IN ('recorded', 'imported_unverified'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_notices_dossier ON tax.tax_notices (tenant_id, dossier_id) WHERE dossier_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    ADD COLUMN IF NOT EXISTS dossier_id uuid REFERENCES tax.annual_dossiers (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS assessment_id uuid REFERENCES tax.tax_notices (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS source text;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    DROP CONSTRAINT IF EXISTS tax_installments_source_check,
    ADD CONSTRAINT tax_installments_source_check CHECK (source IS NULL OR source IN ('assessment', 'import', 'manual'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_installments_dossier ON tax.tax_installments (tenant_id, dossier_id, due_date) WHERE dossier_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_declarations
    ADD COLUMN IF NOT EXISTS dossier_id uuid REFERENCES tax.annual_dossiers (id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_declarations_dossier ON tax.tax_declarations (tenant_id, dossier_id) WHERE dossier_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.fiscal_years ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.fiscal_years FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.fiscal_years;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.fiscal_years
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.annual_dossiers;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.annual_dossiers
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_declarations_dossier;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_declarations DROP COLUMN IF EXISTS dossier_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_installments_dossier;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    DROP CONSTRAINT IF EXISTS tax_installments_source_check,
    DROP COLUMN IF EXISTS source,
    DROP COLUMN IF EXISTS assessment_id,
    DROP COLUMN IF EXISTS dossier_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_notices_dossier;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_amounts_check,
    DROP CONSTRAINT IF EXISTS tax_notices_source_check,
    DROP CONSTRAINT IF EXISTS tax_notices_verification_check,
    DROP COLUMN IF EXISTS verification,
    DROP COLUMN IF EXISTS source,
    DROP COLUMN IF EXISTS currency,
    DROP COLUMN IF EXISTS penalties_amount,
    DROP COLUMN IF EXISTS tvha_amount,
    DROP COLUMN IF EXISTS ipf_amount,
    DROP COLUMN IF EXISTS irf_amount,
    DROP COLUMN IF EXISTS dossier_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.annual_dossiers;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.fiscal_years;
-- +goose StatementEnd

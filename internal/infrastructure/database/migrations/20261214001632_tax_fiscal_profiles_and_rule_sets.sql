-- Migration: property tax fiscal profiles, taxable assets and country rule sets (increment P0.1)
-- Purpose: first step of the property tax redesign (docs/proposals/owner/tax/property-tax-management-redesign.md):
--   * tax.property_tax_accounts becomes the taxpayer profile in place (same table, same ids): adds
--     taxpayer_type (individual, individual_enterprise, legal_entity, large_enterprise = DGE,
--     medium_enterprise = DME; NULL while unknown), dge_dme_sector (industrial, commercial, services;
--     optional, only for DGE and DME), tax_regime (free text, optional), origin (manual, import) and an optional owner
--     override of the declaration fee policy (declaration_fee_policy, declaration_fee_discount_percent).
--     The classification feeds estimates only (the DGI notice is final), so nothing here blocks saving.
--     Existing profiles get their taxpayer type from the owner record (individual -> individual;
--     company, trust, partnership, joint_tenancy -> legal_entity; NULL only for an owner with no type).
--   * tax.property_fiscal_profiles: what the tax authority knows about a property (DGI fiscal reference,
--     land title, cadastral reference, areas, completion date, built or undeveloped, use, exemption
--     notes). Effective-dated: a change closes the open row and adds a new one, facts are never
--     rewritten in place; every version after the first records why (change_reason) and who (created_by).
--   * tax.taxable_assets (parcel, building or unit) and tax.taxable_asset_properties, which links an
--     asset to one or more MAAGI properties or units.
--   * Côte d'Ivoire country pack: a versioned fiscal rules catalog (tax.rules_catalog: individually versioned,
--     effective-dated entries, a change is a new entry that supersedes the old one), its context
--     (tax.rules_context) and the yearly rule sets (tax.rule_sets for 2025, 2026 and 2027), which are the
--     catalog resolved for each year, ALL unverified, with rates in basis points, the fee scale, a resolved calendar
--     snapshot per year and the yearly calendar template (tax.calendar_template). The seeder is seed-once, so existing packs get them here;
--     fresh databases get the same content from configs/reference/country_profiles.json.
-- Date: 2026-12-14
-- Additive and idempotent, migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD COLUMN IF NOT EXISTS taxpayer_type varchar(30),
    ADD COLUMN IF NOT EXISTS tax_regime    text,
    ADD COLUMN IF NOT EXISTS dge_dme_sector varchar(20),
    ADD COLUMN IF NOT EXISTS origin        varchar(20) NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS declaration_fee_policy           varchar(20),
    ADD COLUMN IF NOT EXISTS declaration_fee_discount_percent smallint;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_taxpayer_type_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD CONSTRAINT property_tax_accounts_taxpayer_type_check
    CHECK (taxpayer_type IS NULL OR taxpayer_type IN ('individual', 'individual_enterprise', 'legal_entity', 'large_enterprise', 'medium_enterprise'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_declaration_fee_policy_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD CONSTRAINT property_tax_accounts_declaration_fee_policy_check
    CHECK (declaration_fee_policy IS NULL OR declaration_fee_policy IN ('scale', 'discount', 'waived'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_declaration_fee_discount_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD CONSTRAINT property_tax_accounts_declaration_fee_discount_check
    CHECK (declaration_fee_discount_percent IS NULL OR (declaration_fee_discount_percent BETWEEN 0 AND 100));
-- +goose StatementEnd

-- +goose StatementBegin
-- Taxpayer type from the owner record (same database, no backfill script). Joint tenancy (indivision) is a
-- legal entity like a company; an owner type outside the known list leaves the type NULL.
UPDATE tax.property_tax_accounts pta
SET taxpayer_type = CASE o.owner_type
        WHEN 'individual' THEN 'individual'
        WHEN 'company' THEN 'legal_entity'
        WHEN 'trust' THEN 'legal_entity'
        WHEN 'partnership' THEN 'legal_entity'
        WHEN 'joint_tenancy' THEN 'legal_entity'
    END
FROM owner.owners o
WHERE o.id = pta.owner_id
  AND pta.taxpayer_type IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_dge_dme_sector_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD CONSTRAINT property_tax_accounts_dge_dme_sector_check
    CHECK ((dge_dme_sector IS NULL OR dge_dme_sector IN ('industrial', 'commercial', 'services'))
           AND (taxpayer_type IN ('large_enterprise', 'medium_enterprise') OR dge_dme_sector IS NULL));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_origin_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    ADD CONSTRAINT property_tax_accounts_origin_check
    CHECK (origin IN ('manual', 'import'));
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN tax.property_tax_accounts.taxpayer_type IS 'Taxpayer category: individual, individual_enterprise, legal_entity, large_enterprise (DGE), medium_enterprise (DME); NULL while unknown';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN tax.property_tax_accounts.origin IS 'How the profile was created: manual or import';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.property_fiscal_profiles (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             uuid NOT NULL,
    property_id           uuid NOT NULL,
    unit_id               uuid,
    effective_from        date NOT NULL,
    effective_to          date,
    dgi_fiscal_reference  text NOT NULL DEFAULT '',
    land_title_number     text NOT NULL DEFAULT '',
    cadastral_reference   text NOT NULL DEFAULT '',
    land_area_sqm         double precision CHECK (land_area_sqm IS NULL OR land_area_sqm >= 0),
    built_area_sqm        double precision CHECK (built_area_sqm IS NULL OR built_area_sqm >= 0),
    completion_date       date,
    development_status    text NOT NULL CHECK (development_status IN ('built', 'undeveloped')),
    property_use          text NOT NULL CHECK (property_use IN ('residential', 'commercial', 'mixed')),
    exemption_notes       text NOT NULL DEFAULT '',
    asset_holding         text CHECK (asset_holding IS NULL OR asset_holding IN ('personal', 'enterprise')),
    change_reason         text NOT NULL DEFAULT '',
    created_by            uuid,
    created_at            timestamptz NOT NULL DEFAULT now(),
    closed_by             uuid,
    closed_at             timestamptz,
    CONSTRAINT property_fiscal_profiles_period_check
        CHECK (effective_to IS NULL OR effective_to >= effective_from)
);
-- +goose StatementEnd

-- +goose StatementBegin
-- At most one open (current) row per property or unit.
CREATE UNIQUE INDEX IF NOT EXISTS property_fiscal_profiles_one_open
    ON tax.property_fiscal_profiles (tenant_id, property_id, COALESCE(unit_id, '00000000-0000-0000-0000-000000000000'::uuid))
    WHERE effective_to IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS property_fiscal_profiles_property
    ON tax.property_fiscal_profiles (tenant_id, property_id, effective_from DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.taxable_assets (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('parcel', 'building', 'unit')),
    label          text NOT NULL,
    dgi_reference  text NOT NULL DEFAULT '',
    status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_by     uuid,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_by     uuid,
    updated_at     timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS taxable_assets_tenant ON tax.taxable_assets (tenant_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.taxable_asset_properties (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid NOT NULL,
    asset_id     uuid NOT NULL REFERENCES tax.taxable_assets (id) ON DELETE CASCADE,
    property_id  uuid NOT NULL,
    unit_id      uuid,
    created_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
-- A property (or unit) is linked to a given asset at most once.
CREATE UNIQUE INDEX IF NOT EXISTS taxable_asset_properties_unique_link
    ON tax.taxable_asset_properties (asset_id, property_id, COALESCE(unit_id, '00000000-0000-0000-0000-000000000000'::uuid));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS taxable_asset_properties_property
    ON tax.taxable_asset_properties (tenant_id, property_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_fiscal_profiles ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_fiscal_profiles FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.property_fiscal_profiles;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.property_fiscal_profiles
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_assets ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_assets FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.taxable_assets;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.taxable_assets
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_asset_properties ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_asset_properties FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.taxable_asset_properties;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.taxable_asset_properties
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.property_fiscal_profiles, tax.taxable_assets, tax.taxable_asset_properties TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.property_fiscal_profiles, tax.taxable_assets, tax.taxable_asset_properties TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
-- Country pack merge (Côte d'Ivoire). These three statements are written to be reused verbatim by later rule
-- changes: replace the JSON literal and nothing else. They are idempotent (running one twice leaves the same
-- result) and never touch what is already there except where stated.
--
-- 1. tax.rules_catalog: APPEND each entry whose id is not already present, creating the array if missing.
--    Existing entries are never modified or removed (entries are immutable: a change is a NEW entry with a
--    higher version that supersedes the old one). Existing order is kept, new entries follow in order.
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{tax,rules_catalog}',
    COALESCE(cp.config->'tax'->'rules_catalog', '[]'::jsonb)
    || COALESCE((
        SELECT jsonb_agg(n.entry ORDER BY n.ord)
        FROM jsonb_array_elements(src.v) WITH ORDINALITY AS n(entry, ord)
        WHERE NOT EXISTS (
            SELECT 1 FROM jsonb_array_elements(COALESCE(cp.config->'tax'->'rules_catalog', '[]'::jsonb)) AS e(entry)
            WHERE e.entry->>'id' = n.entry->>'id')
    ), '[]'::jsonb), true)
FROM (SELECT $rules_catalog$[{"id": "ci.rate.irf.individual.v1", "rule_key": "rate.irf", "applies_to": {"taxpayer_types": ["individual"], "condition": "income_producing_property_ordinary_regime"}, "value": {"rate_bps": 300, "base": "annual_rental_value"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.rate.irf.enterprise.v1", "rule_key": "rate.irf", "applies_to": {"taxpayer_types": ["individual_enterprise", "legal_entity"], "condition": "income_producing_property_ordinary_regime"}, "value": {"rate_bps": 400, "base": "annual_rental_value"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.rate.ipf.individual.v1", "rule_key": "rate.ipf", "applies_to": {"taxpayer_types": ["individual"], "condition": "income_producing_property_ordinary_regime"}, "value": {"rate_bps": 900, "base": "annual_rental_value"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.rate.ipf.enterprise.v1", "rule_key": "rate.ipf", "applies_to": {"taxpayer_types": ["individual_enterprise", "legal_entity"], "condition": "income_producing_property_ordinary_regime"}, "value": {"rate_bps": 1100, "base": "annual_rental_value"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.rate.tvha.v1", "rule_key": "rate.tvha", "applies_to": {"taxpayer_types": ["individual", "individual_enterprise", "legal_entity"], "condition": "income_producing_property_ordinary_regime", "applies_when": "where_applicable"}, "value": {"rate_bps": 200, "base": "annual_rental_value"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": 2025, "version": 1, "source": "TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.rate.tvha.v2", "rule_key": "rate.tvha", "applies_to": {"taxpayer_types": ["individual", "individual_enterprise", "legal_entity"], "condition": "income_producing_property_ordinary_regime", "applies_when": "where_applicable"}, "value": {"rate_bps": 20, "base": "market_value"}, "effective_from_fiscal_year": 2026, "effective_to_fiscal_year": null, "version": 2, "supersedes": "ci.rate.tvha.v1", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.fee_scale.declaration.v1", "rule_key": "fee_scale.declaration", "applies_to": {}, "value": {"method": "per_slice", "vat_applies": true, "vat_rate": 0.18, "agency_policies": ["scale", "discount", "waived"], "brackets": [{"up_to": {"amount": 3000000, "currency": "XOF"}, "rate": 0.005}, {"up_to": {"amount": 6000000, "currency": "XOF"}, "rate": 0.004}, {"up_to": {"amount": 12000000, "currency": "XOF"}, "rate": 0.003}, {"up_to": {"amount": 24000000, "currency": "XOF"}, "rate": 0.002}, {"up_to": null, "rate": 0.001}], "source": "Decree n° 2024-1115 of 19 December 2024, article 9 (cap: an agency may charge less, never more)"}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "Decree n° 2024-1115 of 19 December 2024, article 9", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.calendar.declaration.v1", "rule_key": "calendar.declaration", "applies_to": {}, "value": {"windows": [{"taxpayer_category": "individual", "start": "10-01", "end": "11-15", "year_offset": -1, "annual_required": false}, {"taxpayer_category": "legal_entity", "start": "01-15", "end": "01-15", "year_offset": 0, "annual_required": true}, {"taxpayer_category": "dge_dme_industrial", "start": "01-10", "end": "01-10", "year_offset": 0, "annual_required": true}, {"taxpayer_category": "dge_dme_commercial", "start": "01-15", "end": "01-15", "year_offset": 0, "annual_required": true}, {"taxpayer_category": "dge_dme_services", "start": "01-20", "end": "01-20", "year_offset": 0, "annual_required": true}]}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "DGI communique of 27 October 2023; DGI fiscal calendar", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.calendar.instalments.v1", "rule_key": "calendar.instalments", "applies_to": {}, "value": {"splits": [{"taxpayer_category": "individual", "percentages": [25, 25, 25, 25], "dates": ["03-15", "06-15", "09-15", "12-15"]}, {"taxpayer_category": "individual_enterprise", "percentages": [50, 50], "dates": ["03-15", "06-15"]}, {"taxpayer_category": "legal_entity", "percentages": [50, 50], "dates": ["03-15", "06-15"]}]}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "DGI fiscal calendar; operational specification, not a legal opinion", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.withholding.remittance.v1", "rule_key": "withholding.remittance", "applies_to": {}, "value": {"day_of_month": 15}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "DGI fiscal calendar: remitted by the 15th of the following month", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}, {"id": "ci.supplementary.triggers.v1", "rule_key": "supplementary.triggers", "applies_to": {}, "value": {"triggers": [{"code": "property_modification", "label": "Modification d'immeuble", "source": "CGI art. 177"}, {"code": "rental_value_change", "label": "Modification de la valeur locative", "source": "CGI art. 177"}, {"code": "property_use_change", "label": "Modification de l'affectation de l'immeuble", "source": "CGI art. 177"}, {"code": "property_transfer", "label": "Cession de l'immeuble", "source": "CGI art. 177"}, {"code": "taxpayer_change", "label": "Changement du redevable de l'impôt", "source": "CGI art. 177"}], "statutory_days": null, "statutory_rule": "next_ordinary_campaign", "statutory_rule_confirmed": false}, "effective_from_fiscal_year": 2025, "effective_to_fiscal_year": null, "version": 1, "source": "CGI articles 177 to 179; no rolling statutory deadline (unconfirmed)", "verification_status": "unverified", "verified_by": null, "verified_at": null, "recorded_at": "2026-12-14T00:00:00Z"}]$rules_catalog$::jsonb AS v) AS src
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND cp.config ? 'tax';
-- +goose StatementEnd

-- +goose StatementBegin
-- 2. tax.rules_context: legal_references are appended by `ref` (existing references kept); every other key the
--    migration supplies (internal_targets, internal_defaults, source) replaces the stored value, and keys it
--    does not supply keep their stored value.
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{tax,rules_context}',
    (COALESCE(cp.config->'tax'->'rules_context', '{}'::jsonb) || (src.v - 'legal_references'))
    || jsonb_build_object('legal_references',
        COALESCE(cp.config->'tax'->'rules_context'->'legal_references', '[]'::jsonb)
        || COALESCE((
            SELECT jsonb_agg(n.entry ORDER BY n.ord)
            FROM jsonb_array_elements(COALESCE(src.v->'legal_references', '[]'::jsonb)) WITH ORDINALITY AS n(entry, ord)
            WHERE NOT EXISTS (
                SELECT 1 FROM jsonb_array_elements(COALESCE(cp.config->'tax'->'rules_context'->'legal_references', '[]'::jsonb)) AS e(entry)
                WHERE e.entry->>'ref' = n.entry->>'ref')
        ), '[]'::jsonb)), true)
FROM (SELECT $rules_context${"legal_references": [{"ref": "1", "citation": "DGI communique of 27 October 2023 (property tax declaration campaign)"}, {"ref": "2", "citation": "CGI articles 177 to 179"}, {"ref": "3", "citation": "DGI, Le systeme fiscal ivoirien, p.42"}, {"ref": "4", "citation": "DGI property tax declaration form"}, {"ref": "5", "citation": "DGI fiscal calendar"}, {"ref": "6", "citation": "DGI legislation portal; 2026 fiscal annex"}], "internal_targets": [{"taxpayer_category": "individual", "step": "review", "month_day": "09-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "preparation", "month_day": "10-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "approval", "month_day": "10-31", "year_offset": -1}, {"taxpayer_category": "individual", "step": "filing", "month_day": "11-05", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "review", "month_day": "12-01", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "preparation", "month_day": "12-15", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "approval", "year_offset": 0, "days_before_deadline": 10}, {"taxpayer_category": "legal_entity", "step": "filing", "year_offset": 0, "days_before_deadline": 5}], "internal_defaults": {"reminder_days": [30, 15, 7, 1], "supplementary_internal_days": 30}, "source": "MAAGI | Property tax declaration calendar, Cote d'Ivoire (14 Dec 2026): operational specification, not a legal opinion. Dates follow the DGI communique of 27 Oct 2023 and the DGI fiscal calendar. Validation outstanding: exceptional extensions, amendments, post-campaign changes, special regimes."}$rules_context$::jsonb AS v) AS src
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND cp.config ? 'tax';
-- +goose StatementEnd

-- +goose StatementBegin
-- 3. tax.rule_sets: derived snapshots of the catalog (one per fiscal year), so they are UPSERTED by `id`: each
--    year supplied replaces its stored snapshot in place, years not supplied are untouched, missing years are
--    appended. Regenerate the supplied years with the Go resolver (ResolveRuleSet); the stored-equals-resolver
--    integration test fails if a snapshot drifts from the catalog.
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{tax,rule_sets}',
    COALESCE((
        SELECT jsonb_agg(COALESCE(n.entry, e.entry) ORDER BY e.ord)
        FROM jsonb_array_elements(COALESCE(cp.config->'tax'->'rule_sets', '[]'::jsonb)) WITH ORDINALITY AS e(entry, ord)
        LEFT JOIN jsonb_array_elements(src.v) AS n(entry) ON n.entry->>'id' = e.entry->>'id'
    ), '[]'::jsonb)
    || COALESCE((
        SELECT jsonb_agg(n.entry ORDER BY n.ord)
        FROM jsonb_array_elements(src.v) WITH ORDINALITY AS n(entry, ord)
        WHERE NOT EXISTS (
            SELECT 1 FROM jsonb_array_elements(COALESCE(cp.config->'tax'->'rule_sets', '[]'::jsonb)) AS e(entry)
            WHERE e.entry->>'id' = n.entry->>'id')
    ), '[]'::jsonb), true)
FROM (SELECT $rule_sets$[{"id": "ci-2025", "country_code": "CI", "rule_version": 1, "fiscal_year": 2025, "effective_from": "2025-01-01", "effective_to": "2025-12-31", "source": "Resolved from the CI fiscal rules catalog: DGI communique of 27 October 2023; DGI fiscal calendar; DGI fiscal calendar; operational specification, not a legal opinion; Decree n° 2024-1115 of 19 December 2024, article 9; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.; TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist; CGI articles 177 to 179; no rolling statutory deadline (unconfirmed); DGI fiscal calendar: remitted by the 15th of the following month", "verification_status": "unverified", "categories": [{"code": "ipf", "label": "IPF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "irf", "label": "IRF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "tvha", "label": "TVHA", "base": "annual_rental_value", "source": "TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist"}], "rates": [{"category": "ipf", "taxpayer_type": "individual", "rate_bps": 900, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.individual.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "individual_enterprise", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "legal_entity", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual", "rate_bps": 300, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.individual.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual_enterprise", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "legal_entity", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "tvha", "taxpayer_type": "individual", "rate_bps": 200, "base": "annual_rental_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v1", "catalog_version": 1}, {"category": "tvha", "taxpayer_type": "individual_enterprise", "rate_bps": 200, "base": "annual_rental_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v1", "catalog_version": 1}, {"category": "tvha", "taxpayer_type": "legal_entity", "rate_bps": 200, "base": "annual_rental_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "TVHA before the 2026 fiscal annex: 2% on the rental value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v1", "catalog_version": 1}], "calendar": {"declaration_windows": [{"taxpayer_category": "individual", "start": "2024-10-01", "end": "2024-11-15", "annual_required": false}, {"taxpayer_category": "legal_entity", "start": "2025-01-15", "end": "2025-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_industrial", "start": "2025-01-10", "end": "2025-01-10", "annual_required": true}, {"taxpayer_category": "dge_dme_commercial", "start": "2025-01-15", "end": "2025-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_services", "start": "2025-01-20", "end": "2025-01-20", "annual_required": true}], "instalment_splits": [{"taxpayer_category": "individual", "percentages": [25, 25, 25, 25], "dates": ["2025-03-15", "2025-06-15", "2025-09-15", "2025-12-15"]}, {"taxpayer_category": "individual_enterprise", "percentages": [50, 50], "dates": ["2025-03-15", "2025-06-15"]}, {"taxpayer_category": "legal_entity", "percentages": [50, 50], "dates": ["2025-03-15", "2025-06-15"]}], "supplementary": {"statutory_days": null, "statutory_rule": "next_ordinary_campaign", "statutory_rule_confirmed": false}, "withholding_remittance_day_of_month": 15, "dge_dme_without_sector": "legal_entity", "source": "MAAGI | Property tax declaration calendar, Cote d'Ivoire (14 Dec 2026): operational specification, not a legal opinion. Dates follow the DGI communique of 27 Oct 2023 and the DGI fiscal calendar. Validation outstanding: exceptional extensions, amendments, post-campaign changes, special regimes."}, "internal_calendar": {"reminder_days": [30, 15, 7, 1], "supplementary_internal_days": 30, "targets": [{"taxpayer_category": "individual", "step": "review", "date": "2024-09-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "preparation", "date": "2024-10-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "approval", "date": "2024-10-31", "year_offset": -1}, {"taxpayer_category": "individual", "step": "filing", "date": "2024-11-05", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "review", "date": "2024-12-01", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "preparation", "date": "2024-12-15", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "approval", "date": "2025-01-05", "year_offset": 0, "days_before_deadline": 10}, {"taxpayer_category": "legal_entity", "step": "filing", "date": "2025-01-10", "year_offset": 0, "days_before_deadline": 5}]}, "legal_references": [{"ref": "1", "citation": "DGI communique of 27 October 2023 (property tax declaration campaign)"}, {"ref": "2", "citation": "CGI articles 177 to 179"}, {"ref": "3", "citation": "DGI, Le systeme fiscal ivoirien, p.42"}, {"ref": "4", "citation": "DGI property tax declaration form"}, {"ref": "5", "citation": "DGI fiscal calendar"}, {"ref": "6", "citation": "DGI legislation portal; 2026 fiscal annex"}], "official_extensions": [], "basis": [{"rule_key": "calendar.declaration", "entry_id": "ci.calendar.declaration.v1", "version": 1}, {"rule_key": "calendar.instalments", "entry_id": "ci.calendar.instalments.v1", "version": 1}, {"rule_key": "fee_scale.declaration", "entry_id": "ci.fee_scale.declaration.v1", "version": 1}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.tvha", "entry_id": "ci.rate.tvha.v1", "version": 1, "taxpayer_types": ["individual", "individual_enterprise", "legal_entity"]}, {"rule_key": "supplementary.triggers", "entry_id": "ci.supplementary.triggers.v1", "version": 1}, {"rule_key": "withholding.remittance", "entry_id": "ci.withholding.remittance.v1", "version": 1}], "fee_scale": {"method": "per_slice", "vat_applies": true, "vat_rate": 0.18, "brackets": [{"up_to": {"amount": 3000000, "currency": "XOF"}, "rate": 0.005}, {"up_to": {"amount": 6000000, "currency": "XOF"}, "rate": 0.004}, {"up_to": {"amount": 12000000, "currency": "XOF"}, "rate": 0.003}, {"up_to": {"amount": 24000000, "currency": "XOF"}, "rate": 0.002}, {"up_to": null, "rate": 0.001}], "source": "Decree n° 2024-1115 of 19 December 2024, article 9 (cap: an agency may charge less, never more)", "agency_policies": ["scale", "discount", "waived"]}, "supplementary_triggers": [{"code": "property_modification", "label": "Modification d'immeuble", "source": "CGI art. 177"}, {"code": "rental_value_change", "label": "Modification de la valeur locative", "source": "CGI art. 177"}, {"code": "property_use_change", "label": "Modification de l'affectation de l'immeuble", "source": "CGI art. 177"}, {"code": "property_transfer", "label": "Cession de l'immeuble", "source": "CGI art. 177"}, {"code": "taxpayer_change", "label": "Changement du redevable de l'impôt", "source": "CGI art. 177"}]}, {"id": "ci-2026", "country_code": "CI", "rule_version": 2, "fiscal_year": 2026, "effective_from": "2026-01-01", "effective_to": "2026-12-31", "source": "Resolved from the CI fiscal rules catalog: DGI communique of 27 October 2023; DGI fiscal calendar; DGI fiscal calendar; operational specification, not a legal opinion; Decree n° 2024-1115 of 19 December 2024, article 9; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.; 2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist; CGI articles 177 to 179; no rolling statutory deadline (unconfirmed); DGI fiscal calendar: remitted by the 15th of the following month", "verification_status": "unverified", "categories": [{"code": "ipf", "label": "IPF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "irf", "label": "IRF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "tvha", "label": "TVHA", "base": "market_value", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist"}], "rates": [{"category": "ipf", "taxpayer_type": "individual", "rate_bps": 900, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.individual.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "individual_enterprise", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "legal_entity", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual", "rate_bps": 300, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.individual.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual_enterprise", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "legal_entity", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "tvha", "taxpayer_type": "individual", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}, {"category": "tvha", "taxpayer_type": "individual_enterprise", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}, {"category": "tvha", "taxpayer_type": "legal_entity", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}], "calendar": {"declaration_windows": [{"taxpayer_category": "individual", "start": "2025-10-01", "end": "2025-11-15", "annual_required": false}, {"taxpayer_category": "legal_entity", "start": "2026-01-15", "end": "2026-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_industrial", "start": "2026-01-10", "end": "2026-01-10", "annual_required": true}, {"taxpayer_category": "dge_dme_commercial", "start": "2026-01-15", "end": "2026-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_services", "start": "2026-01-20", "end": "2026-01-20", "annual_required": true}], "instalment_splits": [{"taxpayer_category": "individual", "percentages": [25, 25, 25, 25], "dates": ["2026-03-15", "2026-06-15", "2026-09-15", "2026-12-15"]}, {"taxpayer_category": "individual_enterprise", "percentages": [50, 50], "dates": ["2026-03-15", "2026-06-15"]}, {"taxpayer_category": "legal_entity", "percentages": [50, 50], "dates": ["2026-03-15", "2026-06-15"]}], "supplementary": {"statutory_days": null, "statutory_rule": "next_ordinary_campaign", "statutory_rule_confirmed": false}, "withholding_remittance_day_of_month": 15, "dge_dme_without_sector": "legal_entity", "source": "MAAGI | Property tax declaration calendar, Cote d'Ivoire (14 Dec 2026): operational specification, not a legal opinion. Dates follow the DGI communique of 27 Oct 2023 and the DGI fiscal calendar. Validation outstanding: exceptional extensions, amendments, post-campaign changes, special regimes."}, "internal_calendar": {"reminder_days": [30, 15, 7, 1], "supplementary_internal_days": 30, "targets": [{"taxpayer_category": "individual", "step": "review", "date": "2025-09-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "preparation", "date": "2025-10-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "approval", "date": "2025-10-31", "year_offset": -1}, {"taxpayer_category": "individual", "step": "filing", "date": "2025-11-05", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "review", "date": "2025-12-01", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "preparation", "date": "2025-12-15", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "approval", "date": "2026-01-05", "year_offset": 0, "days_before_deadline": 10}, {"taxpayer_category": "legal_entity", "step": "filing", "date": "2026-01-10", "year_offset": 0, "days_before_deadline": 5}]}, "legal_references": [{"ref": "1", "citation": "DGI communique of 27 October 2023 (property tax declaration campaign)"}, {"ref": "2", "citation": "CGI articles 177 to 179"}, {"ref": "3", "citation": "DGI, Le systeme fiscal ivoirien, p.42"}, {"ref": "4", "citation": "DGI property tax declaration form"}, {"ref": "5", "citation": "DGI fiscal calendar"}, {"ref": "6", "citation": "DGI legislation portal; 2026 fiscal annex"}], "official_extensions": [], "basis": [{"rule_key": "calendar.declaration", "entry_id": "ci.calendar.declaration.v1", "version": 1}, {"rule_key": "calendar.instalments", "entry_id": "ci.calendar.instalments.v1", "version": 1}, {"rule_key": "fee_scale.declaration", "entry_id": "ci.fee_scale.declaration.v1", "version": 1}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.tvha", "entry_id": "ci.rate.tvha.v2", "version": 2, "taxpayer_types": ["individual", "individual_enterprise", "legal_entity"]}, {"rule_key": "supplementary.triggers", "entry_id": "ci.supplementary.triggers.v1", "version": 1}, {"rule_key": "withholding.remittance", "entry_id": "ci.withholding.remittance.v1", "version": 1}], "fee_scale": {"method": "per_slice", "vat_applies": true, "vat_rate": 0.18, "brackets": [{"up_to": {"amount": 3000000, "currency": "XOF"}, "rate": 0.005}, {"up_to": {"amount": 6000000, "currency": "XOF"}, "rate": 0.004}, {"up_to": {"amount": 12000000, "currency": "XOF"}, "rate": 0.003}, {"up_to": {"amount": 24000000, "currency": "XOF"}, "rate": 0.002}, {"up_to": null, "rate": 0.001}], "source": "Decree n° 2024-1115 of 19 December 2024, article 9 (cap: an agency may charge less, never more)", "agency_policies": ["scale", "discount", "waived"]}, "supplementary_triggers": [{"code": "property_modification", "label": "Modification d'immeuble", "source": "CGI art. 177"}, {"code": "rental_value_change", "label": "Modification de la valeur locative", "source": "CGI art. 177"}, {"code": "property_use_change", "label": "Modification de l'affectation de l'immeuble", "source": "CGI art. 177"}, {"code": "property_transfer", "label": "Cession de l'immeuble", "source": "CGI art. 177"}, {"code": "taxpayer_change", "label": "Changement du redevable de l'impôt", "source": "CGI art. 177"}]}, {"id": "ci-2027", "country_code": "CI", "rule_version": 2, "fiscal_year": 2027, "effective_from": "2027-01-01", "effective_to": "2027-12-31", "source": "Resolved from the CI fiscal rules catalog: DGI communique of 27 October 2023; DGI fiscal calendar; DGI fiscal calendar; operational specification, not a legal opinion; Decree n° 2024-1115 of 19 December 2024, article 9; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.; African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.; 2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist; CGI articles 177 to 179; no rolling statutory deadline (unconfirmed); DGI fiscal calendar: remitted by the 15th of the following month", "verification_status": "unverified", "categories": [{"code": "ipf", "label": "IPF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "irf", "label": "IRF", "base": "annual_rental_value", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025."}, {"code": "tvha", "label": "TVHA", "base": "market_value", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist"}], "rates": [{"category": "ipf", "taxpayer_type": "individual", "rate_bps": 900, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.individual.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "individual_enterprise", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "ipf", "taxpayer_type": "legal_entity", "rate_bps": 1100, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.ipf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual", "rate_bps": 300, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.individual.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "individual_enterprise", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "irf", "taxpayer_type": "legal_entity", "rate_bps": 400, "base": "annual_rental_value", "condition": "income_producing_property_ordinary_regime", "source": "African Tax Legislation Atlas, product owner research 2026; to be confirmed by a CI tax specialist. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality. Carried back to 2025 with the same values, unconfirmed for 2025.", "catalog_entry_id": "ci.rate.irf.enterprise.v1", "catalog_version": 1}, {"category": "tvha", "taxpayer_type": "individual", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}, {"category": "tvha", "taxpayer_type": "individual_enterprise", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}, {"category": "tvha", "taxpayer_type": "legal_entity", "rate_bps": 20, "base": "market_value", "applies_when": "where_applicable", "condition": "income_producing_property_ordinary_regime", "source": "2026 fiscal annex: TVHA 0.2% on the market value; product owner research 2026; to be confirmed by a CI tax specialist", "catalog_entry_id": "ci.rate.tvha.v2", "catalog_version": 2}], "calendar": {"declaration_windows": [{"taxpayer_category": "individual", "start": "2026-10-01", "end": "2026-11-15", "annual_required": false}, {"taxpayer_category": "legal_entity", "start": "2027-01-15", "end": "2027-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_industrial", "start": "2027-01-10", "end": "2027-01-10", "annual_required": true}, {"taxpayer_category": "dge_dme_commercial", "start": "2027-01-15", "end": "2027-01-15", "annual_required": true}, {"taxpayer_category": "dge_dme_services", "start": "2027-01-20", "end": "2027-01-20", "annual_required": true}], "instalment_splits": [{"taxpayer_category": "individual", "percentages": [25, 25, 25, 25], "dates": ["2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"]}, {"taxpayer_category": "individual_enterprise", "percentages": [50, 50], "dates": ["2027-03-15", "2027-06-15"]}, {"taxpayer_category": "legal_entity", "percentages": [50, 50], "dates": ["2027-03-15", "2027-06-15"]}], "supplementary": {"statutory_days": null, "statutory_rule": "next_ordinary_campaign", "statutory_rule_confirmed": false}, "withholding_remittance_day_of_month": 15, "dge_dme_without_sector": "legal_entity", "source": "MAAGI | Property tax declaration calendar, Cote d'Ivoire (14 Dec 2026): operational specification, not a legal opinion. Dates follow the DGI communique of 27 Oct 2023 and the DGI fiscal calendar. Validation outstanding: exceptional extensions, amendments, post-campaign changes, special regimes."}, "internal_calendar": {"reminder_days": [30, 15, 7, 1], "supplementary_internal_days": 30, "targets": [{"taxpayer_category": "individual", "step": "review", "date": "2026-09-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "preparation", "date": "2026-10-01", "year_offset": -1}, {"taxpayer_category": "individual", "step": "approval", "date": "2026-10-31", "year_offset": -1}, {"taxpayer_category": "individual", "step": "filing", "date": "2026-11-05", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "review", "date": "2026-12-01", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "preparation", "date": "2026-12-15", "year_offset": -1}, {"taxpayer_category": "legal_entity", "step": "approval", "date": "2027-01-05", "year_offset": 0, "days_before_deadline": 10}, {"taxpayer_category": "legal_entity", "step": "filing", "date": "2027-01-10", "year_offset": 0, "days_before_deadline": 5}]}, "legal_references": [{"ref": "1", "citation": "DGI communique of 27 October 2023 (property tax declaration campaign)"}, {"ref": "2", "citation": "CGI articles 177 to 179"}, {"ref": "3", "citation": "DGI, Le systeme fiscal ivoirien, p.42"}, {"ref": "4", "citation": "DGI property tax declaration form"}, {"ref": "5", "citation": "DGI fiscal calendar"}, {"ref": "6", "citation": "DGI legislation portal; 2026 fiscal annex"}], "official_extensions": [], "basis": [{"rule_key": "calendar.declaration", "entry_id": "ci.calendar.declaration.v1", "version": 1}, {"rule_key": "calendar.instalments", "entry_id": "ci.calendar.instalments.v1", "version": 1}, {"rule_key": "fee_scale.declaration", "entry_id": "ci.fee_scale.declaration.v1", "version": 1}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.ipf", "entry_id": "ci.rate.ipf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.enterprise.v1", "version": 1, "taxpayer_types": ["individual_enterprise", "legal_entity"]}, {"rule_key": "rate.irf", "entry_id": "ci.rate.irf.individual.v1", "version": 1, "taxpayer_types": ["individual"]}, {"rule_key": "rate.tvha", "entry_id": "ci.rate.tvha.v2", "version": 2, "taxpayer_types": ["individual", "individual_enterprise", "legal_entity"]}, {"rule_key": "supplementary.triggers", "entry_id": "ci.supplementary.triggers.v1", "version": 1}, {"rule_key": "withholding.remittance", "entry_id": "ci.withholding.remittance.v1", "version": 1}], "fee_scale": {"method": "per_slice", "vat_applies": true, "vat_rate": 0.18, "brackets": [{"up_to": {"amount": 3000000, "currency": "XOF"}, "rate": 0.005}, {"up_to": {"amount": 6000000, "currency": "XOF"}, "rate": 0.004}, {"up_to": {"amount": 12000000, "currency": "XOF"}, "rate": 0.003}, {"up_to": {"amount": 24000000, "currency": "XOF"}, "rate": 0.002}, {"up_to": null, "rate": 0.001}], "source": "Decree n° 2024-1115 of 19 December 2024, article 9 (cap: an agency may charge less, never more)", "agency_policies": ["scale", "discount", "waived"]}, "supplementary_triggers": [{"code": "property_modification", "label": "Modification d'immeuble", "source": "CGI art. 177"}, {"code": "rental_value_change", "label": "Modification de la valeur locative", "source": "CGI art. 177"}, {"code": "property_use_change", "label": "Modification de l'affectation de l'immeuble", "source": "CGI art. 177"}, {"code": "property_transfer", "label": "Cession de l'immeuble", "source": "CGI art. 177"}, {"code": "taxpayer_change", "label": "Changement du redevable de l'impôt", "source": "CGI art. 177"}]}]$rule_sets$::jsonb AS v) AS src
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND cp.config ? 'tax';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = (((config #- '{tax,rule_sets}') #- '{tax,rules_context}') #- '{tax,rules_catalog}')
WHERE scope_level = 'country' AND country_code = 'CI' AND config ? 'tax';
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.taxable_asset_properties;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.taxable_assets;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.property_fiscal_profiles;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_tax_accounts
    DROP CONSTRAINT IF EXISTS property_tax_accounts_dge_dme_sector_check,
    DROP CONSTRAINT IF EXISTS property_tax_accounts_declaration_fee_discount_check,
    DROP CONSTRAINT IF EXISTS property_tax_accounts_declaration_fee_policy_check,
    DROP CONSTRAINT IF EXISTS property_tax_accounts_origin_check,
    DROP CONSTRAINT IF EXISTS property_tax_accounts_taxpayer_type_check,
    DROP COLUMN IF EXISTS dge_dme_sector,
    DROP COLUMN IF EXISTS declaration_fee_discount_percent,
    DROP COLUMN IF EXISTS declaration_fee_policy,
    DROP COLUMN IF EXISTS origin,
    DROP COLUMN IF EXISTS tax_regime,
    DROP COLUMN IF EXISTS taxpayer_type;
-- +goose StatementEnd

-- Migration: config.country_profiles — the L1 (country) config store, one row per country (CFG.2a)
-- Purpose: Consolidate L1 country config into the config schema with a per-country grain. Replaces the
--   profile-keyed tenant.regulatory_profiles as the resolver's L1 source (dual-read window until cutover),
--   and becomes the home for the tax country config currently hardcoded in the Go map
--   internal/modules/tax/domain/country_config.go (merged in CFG.2b). Region groupings become region-scoped
--   rows; the reader resolves most-specific-wins: L0 -> region row -> country row.
--   See docs/proposals/architecture/country-profiles-l1-consolidation.md.
-- Date: 2026-10-30
--
-- config.* are GLOBAL reference data (no tenant_id) -> NO per-tenant RLS; SELECT to app_user, writes via
-- migration_role / the (pending) country admin API. Idempotent; migration_role-runnable (owns the config
-- schema + SELECT on tenant.regulatory_profiles for the seed).

-- +goose Up
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;

CREATE TABLE IF NOT EXISTS config.country_profiles (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    scope_level  text        NOT NULL CHECK (scope_level IN ('region','country')),
    region       text        NOT NULL,                       -- west_africa | europe | north_america | …
    country_code text        NULL,                           -- NULL for region rows; ISO-2 for country rows
    -- REGION rows carry their member countries (the old *_default profiles' countries[]), so the resolver
    -- maps a country -> its region row by membership (config-less countries like CA/US need no own row, and
    -- a country NOT in any region's list — e.g. the anglophone GH/NG/SL/LR — correctly inherits no regional
    -- regulatory config, matching the old most-specific-single-profile semantics). NULL on country rows.
    countries    text[]      NULL,
    currency     text        NULL,                           -- top-level shared fields (deduped from sub-trees)
    legal_system text        NULL,
    language     text        NULL,
    config       jsonb       NOT NULL DEFAULT '{}',          -- sub-trees: tax / defaults / workflows / ui_schemas
    is_active    boolean     NOT NULL DEFAULT true,
    version      integer     NOT NULL DEFAULT 1,
    updated_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
-- One region row per region; one row per country.
CREATE UNIQUE INDEX IF NOT EXISTS uq_country_profiles_region
    ON config.country_profiles (region) WHERE scope_level = 'region';
CREATE UNIQUE INDEX IF NOT EXISTS uq_country_profiles_country
    ON config.country_profiles (country_code) WHERE scope_level = 'country';

-- Append-only history (+ rollback), mirroring platform_config_versions / entity_config_versions.
CREATE TABLE IF NOT EXISTS config.country_profile_versions (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    profile_id    uuid        NOT NULL,
    scope_level   text        NOT NULL,
    region        text        NOT NULL,
    country_code  text        NULL,
    countries     text[]      NULL,
    version       integer     NOT NULL,
    currency      text        NULL,
    legal_system  text        NULL,
    language      text        NULL,
    config        jsonb       NOT NULL,
    changed_by    uuid,
    reason        text,
    change_kind   text        NOT NULL DEFAULT 'set',          -- set | rollback | backfill
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (profile_id, version)
);

GRANT SELECT ON config.country_profiles, config.country_profile_versions TO app_user;

COMMENT ON TABLE config.country_profiles IS 'L1 (country) config — one row per country (+ region-scoped rows); config consolidation CFG.2. Resolver reads most-specific-wins L0->region->country.';

-- ───────────────────────── Seed ─────────────────────────
-- (A) Regulatory sub-trees copied VERBATIM from the live L1 (no transcription of fee_catalog/ui_schemas).

-- Region rows from the *_default profiles (carry their member countries[] for country->region mapping).
INSERT INTO config.country_profiles (scope_level, region, country_code, countries, config)
SELECT 'region', rp.region, NULL, rp.countries, rp.config
FROM tenant.regulatory_profiles rp
WHERE rp.id IN ('west_africa_default','north_america_default')
ON CONFLICT DO NOTHING;

-- Country rows from country-specific profiles (CI, FR). currency lifted to the top-level column.
INSERT INTO config.country_profiles (scope_level, region, country_code, currency, config)
SELECT 'country', rp.region, rp.countries[1], rp.config->'defaults'->>'currency', rp.config
FROM tenant.regulatory_profiles rp
WHERE rp.id IN ('cote_d_ivoire','france')
ON CONFLICT DO NOTHING;

-- (B) Tax country config — the 5 real entries transcribed from the Go map countryConfigs
--     (internal/modules/tax/domain/country_config.go). currency/legal_system/language at top level.
INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config) VALUES
 ('country','west_africa','SN','XOF','civil_law','fr', jsonb_build_object('tax', '{
    "payment_schedule":"quarterly","grace_period_days":5,"penalty_rate":0.02,"max_penalty_rate":0.50,
    "declaration_cycle":"annual","declaration_deadline":"12-31","amendment_period_days":90,
    "tax_rates":{"house":0.025,"apartment":0.02,"commercial":0.03,"land":0.015,"default":0.02},
    "exemption_threshold":{"amount":5000000,"currency":"XOF"},
    "payment_deadlines":[{"quarter":1,"month":3,"day":15,"description":"Q1 Payment"},{"quarter":2,"month":6,"day":15,"description":"Q2 Payment"},{"quarter":3,"month":9,"day":15,"description":"Q3 Payment"},{"quarter":4,"month":12,"day":15,"description":"Q4 Payment"}]}'::jsonb)),
 ('country','west_africa','GH','GHS','common_law','en', jsonb_build_object('tax', '{
    "payment_schedule":"annual","grace_period_days":15,"penalty_rate":0.05,"max_penalty_rate":0.50,
    "declaration_cycle":"annual","declaration_deadline":"01-31","amendment_period_days":60,
    "tax_rates":{"residential":0.75,"commercial":1.50,"industrial":1.00,"default":0.75},
    "exemption_threshold":{"amount":50000,"currency":"GHS"},
    "payment_deadlines":[{"quarter":1,"month":3,"day":31,"description":"Annual Property Rate"}]}'::jsonb)),
 ('country','west_africa','NG','NGN','common_law','en', jsonb_build_object('tax', '{
    "payment_schedule":"annual","grace_period_days":30,"penalty_rate":0.10,"max_penalty_rate":0.50,
    "declaration_cycle":"annual","declaration_deadline":"12-31","amendment_period_days":30,
    "tax_rates":{"residential":0.375,"commercial":1.00,"industrial":2.00,"default":0.375},
    "exemption_threshold":{"amount":40000000,"currency":"NGN"},
    "payment_deadlines":[{"quarter":1,"month":3,"day":31,"description":"Annual Property Tax"}]}'::jsonb)),
 ('country','west_africa','SL','SLE','common_law','en', jsonb_build_object('tax', '{
    "payment_schedule":"annual","grace_period_days":10,"penalty_rate":0.02,"max_penalty_rate":0.50,
    "declaration_cycle":"annual","declaration_deadline":"03-31","amendment_period_days":90,
    "tax_rates":{"residential":0.50,"commercial":1.00,"default":0.50},
    "exemption_threshold":{"amount":100000000,"currency":"SLE"},
    "payment_deadlines":[{"quarter":1,"month":4,"day":30,"description":"Annual Property Tax"}]}'::jsonb)),
 ('country','west_africa','LR','LRD','common_law','en', jsonb_build_object('tax', '{
    "payment_schedule":"annual","grace_period_days":15,"penalty_rate":0.025,"max_penalty_rate":0.50,
    "declaration_cycle":"annual","declaration_deadline":"12-31","amendment_period_days":60,
    "tax_rates":{"residential":1.00,"commercial":1.50,"default":1.00},
    "exemption_threshold":{"amount":500000,"currency":"LRD"},
    "payment_deadlines":[{"quarter":1,"month":3,"day":31,"description":"Annual Property Tax"}]}'::jsonb))
ON CONFLICT DO NOTHING;

-- (C) Tax PLACEHOLDERS (CFG.2 decision (b)): CI + the 11 other WA-default countries. currency/legal_system/
--     language are FACTUAL (all WAEMU: XOF, civil law, French) — not invented fiscal numbers; the tax RATES/
--     deadlines/thresholds are _needs_review nulls for the operator to fill. CFG.2b's tax reader treats a
--     _needs_review entry as "no usable tax config" (never a silent zero rate).
--     CI already has a (regulatory) country row -> merge the tax placeholder into it + set legal_system/language.
UPDATE config.country_profiles
   SET config = config || jsonb_build_object('tax', '{
         "_needs_review":true,"payment_schedule":"quarterly","declaration_cycle":"annual",
         "tax_rates":{"default":null},"exemption_threshold":null,"penalty_rate":null,"max_penalty_rate":null,
         "grace_period_days":null,"declaration_deadline":null,"amendment_period_days":null,"payment_deadlines":null}'::jsonb),
       legal_system = COALESCE(legal_system,'civil_law'),
       language     = COALESCE(language,'fr')
 WHERE scope_level='country' AND country_code='CI';

-- The 11 WA-default countries with no regulatory country row -> new country rows, tax placeholder only.
INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
SELECT 'country','west_africa', cc, 'XOF','civil_law','fr',
       jsonb_build_object('tax', '{
         "_needs_review":true,"payment_schedule":"quarterly","declaration_cycle":"annual",
         "tax_rates":{"default":null},"exemption_threshold":null,"penalty_rate":null,"max_penalty_rate":null,
         "grace_period_days":null,"declaration_deadline":null,"amendment_period_days":null,"payment_deadlines":null}'::jsonb)
FROM unnest(ARRAY['CM','ML','BF','GN','TG','BJ','NE','TD','CG','GA','CF']) AS cc
ON CONFLICT DO NOTHING;

-- Seed the version table (v1) for every seeded row.
INSERT INTO config.country_profile_versions (profile_id, scope_level, region, country_code, countries, version, currency, legal_system, language, config, change_kind)
SELECT id, scope_level, region, country_code, countries, version, currency, legal_system, language, config, 'backfill'
FROM config.country_profiles
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS config.country_profile_versions;
DROP TABLE IF EXISTS config.country_profiles;

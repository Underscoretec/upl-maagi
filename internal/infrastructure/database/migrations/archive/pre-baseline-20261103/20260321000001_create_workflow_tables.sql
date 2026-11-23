-- +goose Up
-- +goose StatementBegin
-- Migration: Create configurable workflow definition tables
-- Purpose: Store workflow stage configurations and regulatory profiles that drive
--          the configurable prospect-to-renter and maintenance lifecycle engines.
--          workflow_definitions holds the canonical stage graph for each workflow
--          type; regulatory_profiles overlay region/country-specific enablement
--          rules on top of those definitions.
-- Date: 2026-03-21

-- -------------------------------------------------------------------------
-- tenant.workflow_definitions
-- -------------------------------------------------------------------------
-- Stores the full stage graph for a named workflow type.  The `config` column
-- carries the entire definition (stages, universal_transitions, terminal_states,
-- reopenable_states, suspendable_states, …) as JSONB so the engine can evolve
-- without schema changes.  workflow_type is globally unique — all tenants share
-- the same canonical definitions; per-tenant enablement is handled via
-- regulatory_profiles.
CREATE TABLE IF NOT EXISTS tenant.workflow_definitions (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_type   TEXT        NOT NULL UNIQUE,
    name            TEXT        NOT NULL,
    module          TEXT        NOT NULL,
    version         INTEGER     NOT NULL DEFAULT 1,
    config          JSONB       NOT NULL,
    is_active       BOOLEAN     NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE  tenant.workflow_definitions                IS 'Canonical stage-graph definitions for each configurable workflow type (shared across all tenants)';
COMMENT ON COLUMN tenant.workflow_definitions.workflow_type  IS 'Unique machine-readable identifier for the workflow (e.g. prospect_to_renter, maintenance_request)';
COMMENT ON COLUMN tenant.workflow_definitions.name           IS 'Human-readable display name for the workflow';
COMMENT ON COLUMN tenant.workflow_definitions.module         IS 'DDD module that owns this workflow (e.g. rental, maintenance)';
COMMENT ON COLUMN tenant.workflow_definitions.version        IS 'Schema version of the config payload; increment when config structure changes';
COMMENT ON COLUMN tenant.workflow_definitions.config         IS 'Full workflow config: stages[], universal_transitions[], terminal_states[], reopenable_states[], suspendable_states[], etc.';
COMMENT ON COLUMN tenant.workflow_definitions.is_active      IS 'When false the workflow definition is retired and should not be used for new instances';

CREATE INDEX IF NOT EXISTS idx_workflow_definitions_module
    ON tenant.workflow_definitions (module);

-- -------------------------------------------------------------------------
-- tenant.regulatory_profiles
-- -------------------------------------------------------------------------
-- Each profile describes the workflow overrides that apply in a geographic
-- region / set of countries.  Only the system tenant may mutate these rows
-- (see RLS policies below); all tenants may read them to determine which
-- stages are enabled for their locale.
CREATE TABLE IF NOT EXISTS tenant.regulatory_profiles (
    id          TEXT        PRIMARY KEY,
    name        TEXT        NOT NULL,
    region      TEXT        NOT NULL,
    countries   TEXT[]      NOT NULL,
    config      JSONB       NOT NULL,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by  UUID
);

COMMENT ON TABLE  tenant.regulatory_profiles             IS 'Region/country-specific workflow enablement overrides; managed exclusively by the system tenant';
COMMENT ON COLUMN tenant.regulatory_profiles.id          IS 'Stable slug identifier (e.g. north_america_default, france_default)';
COMMENT ON COLUMN tenant.regulatory_profiles.name        IS 'Human-readable profile name';
COMMENT ON COLUMN tenant.regulatory_profiles.region      IS 'Broad geographic region (e.g. north_america, europe)';
COMMENT ON COLUMN tenant.regulatory_profiles.countries   IS 'ISO 3166-1 alpha-2 country codes covered by this profile';
COMMENT ON COLUMN tenant.regulatory_profiles.config      IS 'Per-workflow stage enablement flags and any region-specific overrides';
COMMENT ON COLUMN tenant.regulatory_profiles.is_active   IS 'Inactive profiles are retained for audit but ignored by the workflow engine';
COMMENT ON COLUMN tenant.regulatory_profiles.updated_by  IS 'UUID of the system user who last modified this profile';

CREATE INDEX IF NOT EXISTS idx_regulatory_profiles_region
    ON tenant.regulatory_profiles (region);

-- -------------------------------------------------------------------------
-- Row-Level Security for regulatory_profiles
-- -------------------------------------------------------------------------
-- All tenants (and the system tenant) may SELECT profiles so the workflow
-- engine can resolve overrides at runtime.  Only the system tenant
-- ('00000000-0000-0000-0000-000000000001') may INSERT, UPDATE, or DELETE
-- profiles, ensuring regulatory data is centrally governed.
ALTER TABLE tenant.regulatory_profiles ENABLE ROW LEVEL SECURITY;

-- Allow every authenticated session to read all profiles.
DROP POLICY IF EXISTS regulatory_profiles_select ON tenant.regulatory_profiles;
CREATE POLICY regulatory_profiles_select ON tenant.regulatory_profiles
    FOR SELECT
    USING (true);

-- Allow only the system tenant to write profiles.
DROP POLICY IF EXISTS regulatory_profiles_write ON tenant.regulatory_profiles;
CREATE POLICY regulatory_profiles_write ON tenant.regulatory_profiles
    FOR ALL
    USING  (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::UUID)
    WITH CHECK (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::UUID);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove configurable workflow definition tables

DROP TABLE IF EXISTS tenant.regulatory_profiles;
DROP TABLE IF EXISTS tenant.workflow_definitions;

-- +goose StatementEnd

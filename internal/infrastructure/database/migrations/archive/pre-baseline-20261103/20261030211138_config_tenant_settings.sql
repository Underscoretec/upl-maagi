-- Migration: config.tenant_settings — the L2 (tenant) override store (config consolidation CFG.3a)
-- Purpose: Centralized tenant-level config override store for the config ladder's L2 layer. One row per
--   tenant, keyed by tenant_id; `overrides` is a map of canonical registry key -> raw JSON value. Replaces
--   the struct-tag-keyed `tenant.organizations.settings` JSONB blob (decomposed into this store in CFG.3b),
--   collapsing the 3-place key mapping (registry + applyKnobToSettings + GetConfigLayerSnapshot) into one
--   canonical-key map. Consumed via the shared TenantConfigReader/Writer port.
--   See docs/proposals/architecture/tenant-settings-l2-consolidation.md.
-- Date: 2026-10-30
--
-- TENANT-SCOPED (like config.entity_configs; unlike the global config.platform_configs / country_profiles)
-- -> forced RLS on app.current_tenant(). Reads/writes bind to database.{Run,}InTenantTx. Idempotent;
-- migration_role-runnable (owns the config schema, has CREATE on db). Behaviour-neutral: the table starts
-- EMPTY, so the dual-read resolver falls back to organizations.settings until CFG.3b decomposes the blob.

-- +goose Up
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;

CREATE TABLE IF NOT EXISTS config.tenant_settings (
    tenant_id   uuid        NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    overrides   jsonb       NOT NULL DEFAULT '{}',         -- { "<canonical config key>": <raw JSON value> }
    version     integer     NOT NULL DEFAULT 1,
    updated_by  uuid,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id)
);

ALTER TABLE config.tenant_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE config.tenant_settings FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON config.tenant_settings;
CREATE POLICY tenant_isolation ON config.tenant_settings
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

-- Append-only history (+ rollback), mirroring config.entity_config_versions / platform_config_versions.
CREATE TABLE IF NOT EXISTS config.tenant_settings_versions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id   uuid        NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    version     integer     NOT NULL,
    overrides   jsonb       NOT NULL,
    changed_by  uuid,
    reason      text,
    change_kind text        NOT NULL DEFAULT 'set',        -- set | rollback | backfill
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, version)
);

ALTER TABLE config.tenant_settings_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE config.tenant_settings_versions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON config.tenant_settings_versions;
CREATE POLICY tenant_isolation ON config.tenant_settings_versions
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON config.tenant_settings TO app_user;
GRANT SELECT, INSERT ON config.tenant_settings_versions TO app_user;

COMMENT ON TABLE config.tenant_settings IS 'L2 (tenant) config overrides — one row per tenant keyed by tenant_id; overrides = {canonical key: raw JSON} (config consolidation CFG.3). Replaces tenant.organizations.settings.';

-- +goose Down
DROP TABLE IF EXISTS config.tenant_settings_versions;
DROP TABLE IF EXISTS config.tenant_settings;

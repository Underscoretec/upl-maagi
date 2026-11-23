-- Migration: config.entity_configs — the L3 (entity) override store (config consolidation C2.1)
-- Purpose: Centralized, entity-generic per-entity override store for the config ladder's entity layer.
--   One row per overridden entity, keyed by (tenant_id, entity_type, entity_id); `overrides` is a map of
--   canonical registry key -> raw JSON value. Any entity_type ('lease','property','owner','unit',…) —
--   adding a kind is a code allowlist entry, no schema change. Replaces the per-aggregate `settings`
--   bolt-on (rental.leases.settings migrates into this store in C2.3). Consumed via the shared
--   EntityConfigReader/Writer port; per-domain projectors turn the map into typed structs.
--   See docs/proposals/architecture/l3-entity-config-generic-override-map.md.
-- Date: 2026-10-29
--
-- TENANT-SCOPED (unlike config.platform_configs, which is global) -> forced RLS on app.current_tenant(),
-- mirroring files.tenant_storage_usage. Reads/writes bind to database.RunInTenantTx. Idempotent;
-- migration_role-runnable (owns the config schema, has CREATE on db).

-- +goose Up
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;

CREATE TABLE IF NOT EXISTS config.entity_configs (
    tenant_id   uuid        NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    entity_type text        NOT NULL,                      -- 'lease' | 'property' | 'owner' | 'unit' | …
    entity_id   uuid        NOT NULL,
    overrides   jsonb       NOT NULL DEFAULT '{}',         -- { "<canonical config key>": <raw JSON value> }
    version     integer     NOT NULL DEFAULT 1,
    updated_by  uuid,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, entity_type, entity_id)
);

ALTER TABLE config.entity_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE config.entity_configs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON config.entity_configs;
CREATE POLICY tenant_isolation ON config.entity_configs
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

-- Append-only history (+ rollback), mirroring tenant_settings_versions / platform_config_versions.
CREATE TABLE IF NOT EXISTS config.entity_config_versions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id   uuid        NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    entity_type text        NOT NULL,
    entity_id   uuid        NOT NULL,
    version     integer     NOT NULL,
    overrides   jsonb       NOT NULL,
    changed_by  uuid,
    reason      text,
    change_kind text        NOT NULL DEFAULT 'set',        -- set | rollback | backfill
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, entity_type, entity_id, version)
);

ALTER TABLE config.entity_config_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE config.entity_config_versions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON config.entity_config_versions;
CREATE POLICY tenant_isolation ON config.entity_config_versions
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON config.entity_configs TO app_user;
GRANT SELECT, INSERT ON config.entity_config_versions TO app_user;

COMMENT ON TABLE config.entity_configs IS 'L3 (entity) config overrides — centralized, entity-generic (config consolidation C2); one row per overridden entity, keyed by (tenant,type,id)';

-- +goose Down
DROP TABLE IF EXISTS config.entity_config_versions;
DROP TABLE IF EXISTS config.entity_configs;

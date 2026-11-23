-- Migration: config.platform_configs — the L0 platform-default store (config consolidation CFG.1)
-- Purpose: Move L0 platform defaults off hardcoded Go into a platform-admin-editable DB table (no
--   rebuilds). Holds OVERRIDES of the Go/registry defaults, keyed by the customizations-registry key;
--   the PlatformConfigService provider reads this table and falls back to the registry Default in code,
--   so an EMPTY table is behaviour-identical to today. Plans stay in their own config.plans* tables.
--   See docs/proposals/architecture/config-schema-consolidation.md (§L0).
-- Date: 2026-10-27
--
-- config.* are GLOBAL reference data (no tenant_id) -> NO per-tenant RLS; SELECT to app_user, writes to
-- migration_role/platform-admin. Idempotent; migration_role-runnable (owns the schema, has CREATE on db).

-- +goose Up
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;

CREATE TABLE IF NOT EXISTS config.platform_configs (
    key        text PRIMARY KEY,                       -- customizations-registry key (e.g. "payment_profile.due_day")
    value      jsonb NOT NULL,                         -- the L0 override value (JSON-encoded)
    updated_by uuid,                                   -- platform admin / system user that set it (nullable)
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Append-only history (+ rollback), mirroring tenant_settings_versions / regulatory_profile_versions.
CREATE TABLE IF NOT EXISTS config.platform_config_versions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key         text NOT NULL,
    version     integer NOT NULL,
    value       jsonb NOT NULL,
    changed_by  uuid,
    reason      text,
    change_kind text NOT NULL DEFAULT 'set',           -- set | rollback | backfill
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (key, version)
);

-- Read path (the provider) runs as app_user; writes stay platform-admin/migration_role (CFG.6 admin API).
GRANT SELECT ON config.platform_configs, config.platform_config_versions TO app_user;

COMMENT ON TABLE config.platform_configs IS 'L0 platform-default overrides (config consolidation); provider falls back to the customizations-registry Default when a key is absent';

-- +goose Down
DROP TABLE IF EXISTS config.platform_config_versions;
DROP TABLE IF EXISTS config.platform_configs;

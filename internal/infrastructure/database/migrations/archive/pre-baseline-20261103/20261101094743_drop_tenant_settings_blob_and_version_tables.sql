-- Migration: CFG.5c+3c — drop the L2 blob (tenant.organizations.settings), the dead kv table
--   (tenant.tenant_settings) and the legacy L2 version table (tenant.tenant_settings_versions)
-- Purpose: The tenant (L2) config is fully homed in config.tenant_settings (the CFG.3 override store),
--   populated by the decomposition rollout (run in all envs, dry-run = 0, with billing.fee_catalog homed
--   in PR1) and written by the dual-write/store-only paths. After the code repoint (getSettings reads the
--   store overlay alone; mutateSettings + every legacy per-field updater write the store; the raw
--   settings->> readers read the store; history/rollback read config.tenant_settings_versions), nothing
--   references these three objects.
--   - organizations.settings: redundant copy — resolved L2 config is reconstructed from the store over the
--     L0→L1 floor, byte-identical to before; a re-import + decompose-tenant-settings rebuilds it if needed.
--   - tenant.tenant_settings: a dead key/value table, unused since the CFG.3 store landed.
--   - tenant.tenant_settings_versions: the legacy blob-shaped L2 audit trail — superseded by
--     config.tenant_settings_versions going forward. The pre-consolidation history is intentionally
--     dropped (CFG.5c decision); it is NOT reimport-recoverable, by choice.
-- Date: 2026-11-01
--
-- migration_role-runnable (ALTER/DROP on objects in the tenant schema, which migration_role owns). The
-- Down re-creates the schema objects for reversibility ONLY — the dropped data (blob, kv rows, old version
-- history) is not restored; the live config lives in config.tenant_settings / config.tenant_settings_versions.

-- +goose Up
ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS settings;
DROP TABLE IF EXISTS tenant.tenant_settings_versions;
DROP TABLE IF EXISTS tenant.tenant_settings;

-- +goose Down
-- Schema-only reversal (no data restored).
ALTER TABLE tenant.organizations ADD COLUMN IF NOT EXISTS settings jsonb DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS tenant.tenant_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    setting_key VARCHAR(255) NOT NULL,
    setting_value JSONB,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, setting_key)
);

CREATE TABLE IF NOT EXISTS tenant.tenant_settings_versions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL,
    version          INT  NOT NULL,
    settings         JSONB NOT NULL,
    changed_by       UUID,
    reason           TEXT,
    change_kind      TEXT NOT NULL DEFAULT 'set',
    rolled_back_from INT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, version)
);
CREATE INDEX IF NOT EXISTS idx_tenant_settings_versions_tenant
    ON tenant.tenant_settings_versions (tenant_id, version DESC);
ALTER TABLE tenant.tenant_settings_versions ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_settings_versions_select ON tenant.tenant_settings_versions;
CREATE POLICY tenant_settings_versions_select ON tenant.tenant_settings_versions
    FOR SELECT USING (tenant_id = app.current_tenant());
DROP POLICY IF EXISTS tenant_settings_versions_insert ON tenant.tenant_settings_versions;
CREATE POLICY tenant_settings_versions_insert ON tenant.tenant_settings_versions
    FOR INSERT WITH CHECK (tenant_id = app.current_tenant());
GRANT SELECT, INSERT ON tenant.tenant_settings_versions TO app_user;
REVOKE UPDATE, DELETE ON tenant.tenant_settings_versions FROM app_user;

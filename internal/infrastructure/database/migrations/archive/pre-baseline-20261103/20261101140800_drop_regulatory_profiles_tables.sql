-- Migration: regulatory L1 cutover — drop the legacy tenant.regulatory_profiles data table
--            and its tenant.regulatory_profile_versions history table.
-- Purpose: L1 country-pack config is fully consolidated into config.country_profiles
--   (+ config.country_profile_versions): reads resolve from it (CFG.2a), writes/history/rollback
--   go through the /admin/config/countries write path (CFG.6-country), and the legacy
--   /regulatory-profiles/* endpoints + the dual-read + PostgresRegulatoryProfileRepository are
--   removed in this change. Nothing references these two tables after the code cut.
--   No data loss: the live regulatory config was seeded into config.country_profiles (CFG.2a seed
--   20261030181435) and resolution has read from there since; the pre-drop drift check (see
--   docs/proposals/architecture/regulatory-l1-cutover.md) reconciles any post-seed legacy edits.
--   The pre-consolidation blob-shaped version history (tenant.regulatory_profile_versions) is
--   intentionally dropped — config.country_profile_versions carries history going forward.
-- Date: 2026-11-01
--
-- migration_role-runnable (DROP/CREATE on tenant-schema objects migration_role owns). The Down
-- recreates the schema objects for reversibility ONLY — the dropped data is not restored.

-- +goose Up
DROP TABLE IF EXISTS tenant.regulatory_profile_versions;
DROP TABLE IF EXISTS tenant.regulatory_profiles;

-- +goose Down
-- Schema-only reversal (no data restored).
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
CREATE INDEX IF NOT EXISTS idx_regulatory_profiles_region ON tenant.regulatory_profiles (region);
ALTER TABLE tenant.regulatory_profiles ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS regulatory_profiles_select ON tenant.regulatory_profiles;
CREATE POLICY regulatory_profiles_select ON tenant.regulatory_profiles FOR SELECT USING (true);
DROP POLICY IF EXISTS regulatory_profiles_write ON tenant.regulatory_profiles;
CREATE POLICY regulatory_profiles_write ON tenant.regulatory_profiles
    FOR ALL
    USING (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::uuid)
    WITH CHECK (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::uuid);

CREATE TABLE IF NOT EXISTS tenant.regulatory_profile_versions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id       TEXT NOT NULL,
    version          INT  NOT NULL,
    config           JSONB NOT NULL,
    changed_by       UUID,
    reason           TEXT,
    change_kind      TEXT NOT NULL DEFAULT 'set',
    rolled_back_from INT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (profile_id, version)
);
CREATE INDEX IF NOT EXISTS idx_regulatory_profile_versions_profile
    ON tenant.regulatory_profile_versions (profile_id, version DESC);
ALTER TABLE tenant.regulatory_profile_versions ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS regulatory_profile_versions_select ON tenant.regulatory_profile_versions;
CREATE POLICY regulatory_profile_versions_select ON tenant.regulatory_profile_versions FOR SELECT USING (true);
DROP POLICY IF EXISTS regulatory_profile_versions_insert ON tenant.regulatory_profile_versions;
CREATE POLICY regulatory_profile_versions_insert ON tenant.regulatory_profile_versions
    FOR INSERT WITH CHECK (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::uuid);
GRANT SELECT, INSERT ON tenant.regulatory_profile_versions TO app_user;
REVOKE UPDATE, DELETE ON tenant.regulatory_profile_versions FROM app_user;

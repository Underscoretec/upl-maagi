-- Migration: Append-only version history for country packs (regulatory_profiles)
-- Purpose: Config schema & versioning Phase 2 (country layer). Every write to a
--   country pack appends an immutable snapshot of its full config JSONB, enabling
--   history + one-click rollback for the high-blast platform-admin country editor
--   (a bad country default changes behaviour for every tenant in that country).
--   See docs/proposals/customizations/13-config-schema-versioning.md §3.2.
-- Date: 2026-10-12

-- +goose Up

-- Append-only history. Immutability is enforced at the grant level below
-- (app role gets SELECT+INSERT only — no UPDATE/DELETE), migration-role-runnable
-- without a trigger.
CREATE TABLE IF NOT EXISTS tenant.regulatory_profile_versions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id       TEXT NOT NULL,              -- e.g. 'cote_d_ivoire'
    version          INT  NOT NULL,              -- per-profile monotonic (1,2,3,…)
    config           JSONB NOT NULL,             -- full snapshot of regulatory_profiles.config
    changed_by       UUID,                       -- operator (identity.users.id)
    reason           TEXT,
    change_kind      TEXT NOT NULL DEFAULT 'set', -- 'set' | 'rollback' | 'backfill'
    rolled_back_from INT,                        -- for change_kind='rollback', the source version
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (profile_id, version)
);

CREATE INDEX IF NOT EXISTS idx_regprofile_versions_profile
    ON tenant.regulatory_profile_versions (profile_id, version DESC);

-- RLS mirrors tenant.regulatory_profiles: readable by all tenants, writable only
-- within the system tenant (operator / admin pool).
ALTER TABLE tenant.regulatory_profile_versions ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS regprofile_versions_select ON tenant.regulatory_profile_versions;
CREATE POLICY regprofile_versions_select ON tenant.regulatory_profile_versions
    FOR SELECT
    USING (true);

DROP POLICY IF EXISTS regprofile_versions_insert ON tenant.regulatory_profile_versions;
CREATE POLICY regprofile_versions_insert ON tenant.regulatory_profile_versions
    FOR INSERT
    WITH CHECK (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::UUID);

-- Grant-level immutability: the application role may read + append, never mutate.
GRANT SELECT, INSERT ON tenant.regulatory_profile_versions TO app_user;
REVOKE UPDATE, DELETE ON tenant.regulatory_profile_versions FROM app_user;

-- Backfill: seed one version=1 snapshot per existing country pack.
INSERT INTO tenant.regulatory_profile_versions (profile_id, version, config, change_kind, reason)
SELECT id, 1, config, 'backfill', 'initial snapshot'
FROM tenant.regulatory_profiles
ON CONFLICT (profile_id, version) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS tenant.regulatory_profile_versions;

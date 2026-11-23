-- Migration: Append-only version history for tenant settings (organizations.settings)
-- Purpose: Config schema & versioning Phase 2 (tenant layer, L2). Every write to a
--   tenant's settings JSONB appends an immutable snapshot, enabling history +
--   one-click rollback for the agency-admin settings editors (lease-defaults,
--   accounting, generation-schedules, fee/payment-method catalogs, …). This is the
--   tenant-isolated analog of tenant.regulatory_profile_versions (the country layer).
--   See docs/proposals/customizations/13-config-schema-versioning.md §3.2.
-- Date: 2026-10-12

-- +goose Up

-- Append-only history. Immutability is enforced at the grant level below
-- (app role gets SELECT+INSERT only — no UPDATE/DELETE), migration-role-runnable
-- without a trigger.
CREATE TABLE IF NOT EXISTS tenant.tenant_settings_versions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL,              -- tenant.organizations.id
    version          INT  NOT NULL,              -- per-tenant monotonic (1,2,3,…)
    settings         JSONB NOT NULL,             -- full snapshot of organizations.settings
    changed_by       UUID,                       -- operator (identity.users.id); NULL for auto 'set'
    reason           TEXT,                        -- e.g. the field label on 'set', free text on rollback
    change_kind      TEXT NOT NULL DEFAULT 'set', -- 'set' | 'rollback' | 'backfill'
    rolled_back_from INT,                        -- for change_kind='rollback', the source version
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, version)
);

CREATE INDEX IF NOT EXISTS idx_tenant_settings_versions_tenant
    ON tenant.tenant_settings_versions (tenant_id, version DESC);

-- RLS: tenant-isolated for BOTH read and write (unlike the country layer, which is
-- globally readable). A tenant sees and appends only its own history. Not FORCEd,
-- so the migration role (table owner) can run the cross-tenant backfill below; at
-- runtime the app connects as a non-owner role and is subject to the policies.
ALTER TABLE tenant.tenant_settings_versions ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_settings_versions_select ON tenant.tenant_settings_versions;
CREATE POLICY tenant_settings_versions_select ON tenant.tenant_settings_versions
    FOR SELECT
    USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS tenant_settings_versions_insert ON tenant.tenant_settings_versions;
CREATE POLICY tenant_settings_versions_insert ON tenant.tenant_settings_versions
    FOR INSERT
    WITH CHECK (tenant_id = app.current_tenant());

-- Grant-level immutability: the application role may read + append, never mutate.
GRANT SELECT, INSERT ON tenant.tenant_settings_versions TO app_user;
REVOKE UPDATE, DELETE ON tenant.tenant_settings_versions FROM app_user;

-- Backfill: seed one version=1 snapshot per existing tenant's current settings.
INSERT INTO tenant.tenant_settings_versions (tenant_id, version, settings, change_kind, reason)
SELECT id, 1, COALESCE(settings, '{}'::jsonb), 'backfill', 'initial snapshot'
FROM tenant.organizations
ON CONFLICT (tenant_id, version) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS tenant.tenant_settings_versions;

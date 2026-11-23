-- +goose Up
-- Migration: Create tenant_memberships table
-- Purpose: Decouple user identity from tenant scope. Users have one identity,
--          memberships link them to tenants with per-tenant role and language.
-- Date: 2026-04-28

CREATE TABLE IF NOT EXISTS user_management.tenant_memberships (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL,
    tenant_id          UUID NOT NULL,
    role_id            UUID REFERENCES user_management.roles(id),
    status             VARCHAR(20) NOT NULL DEFAULT 'active',
    preferred_language VARCHAR(10) DEFAULT 'fr',
    joined_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    invited_by         UUID,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_tenant UNIQUE (user_id, tenant_id)
);

CREATE INDEX IF NOT EXISTS idx_memberships_user_id ON user_management.tenant_memberships(user_id);
CREATE INDEX IF NOT EXISTS idx_memberships_tenant_id ON user_management.tenant_memberships(tenant_id);
CREATE INDEX IF NOT EXISTS idx_memberships_status ON user_management.tenant_memberships(status);

ALTER TABLE user_management.tenant_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.tenant_memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.tenant_memberships
    USING (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON user_management.tenant_memberships TO app_user;

COMMENT ON TABLE user_management.tenant_memberships IS
    'Links a user identity to one or more tenants with per-tenant role and language preference.';

-- +goose Down
DROP TABLE IF EXISTS user_management.tenant_memberships;

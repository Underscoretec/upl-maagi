-- +goose Up
-- Migration: financial.payment_provider_credentials
-- Purpose: Per-tenant, per-provider mobile-money gateway credentials (BYO model —
--          each tenant contracts operators directly and provides their own keys).
--          Secrets are stored encrypted at rest (AES-256-GCM via FieldEncryptor;
--          BYTEA holds the JSON envelope) and NEVER in plaintext. This table backs
--          the GatewayResolver that replaces the global string-keyed gateway
--          registry for mobile money (Phase 0 of the mobile-money pivot — see
--          docs/proposals/architecture/mobile-money/mobile-money-phase0-design.md §3A).
-- Date: 2026-09-23
--
-- migration_role note: this DDLs only inside the already-owned `financial` schema
-- (no CREATE SCHEMA, no public DDL), so it is runnable by migration_role and stays
-- green under TestMigrationsAfterPhaseOneAreMigrationRoleRunnable.

CREATE TABLE IF NOT EXISTS financial.payment_provider_credentials (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,

    -- Which rail these credentials authenticate against.
    provider    TEXT        NOT NULL
                CHECK (provider IN ('orange_money', 'wave', 'mtn_momo', 'mock_momo')),

    -- Sandbox vs live keys can coexist per tenant/provider (see UNIQUE below).
    environment TEXT        NOT NULL DEFAULT 'sandbox'
                CHECK (environment IN ('sandbox', 'live')),

    -- Non-secret operator config.
    merchant_id TEXT        NOT NULL DEFAULT '',
    base_url    TEXT        NOT NULL DEFAULT '',

    -- Secrets: BYTEA holding the FieldEncryptor JSON envelope. NULL = unset.
    -- Never logged, never returned in plaintext by read APIs (masked).
    encrypted_api_key        BYTEA,
    encrypted_secret         BYTEA,
    encrypted_webhook_secret BYTEA,

    -- Lifecycle. `enabled=false` means the GatewayResolver treats the provider as
    -- not configured for the tenant (ErrProviderNotConfigured).
    enabled     BOOLEAN     NOT NULL DEFAULT FALSE,
    rotated_at  TIMESTAMPTZ,

    -- Audit.
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by  UUID        NOT NULL,
    updated_by  UUID        NOT NULL,

    -- One credential row per tenant/provider/environment.
    UNIQUE (tenant_id, provider, environment)
);

-- RLS per the project convention: app.current_tenant() helper + FORCE (so the
-- table OWNER — migration_role — cannot silently bypass isolation). See
-- docs/implementation/security/dynamic-credentials/rls-table-inventory.md
-- "Policy Convention".
ALTER TABLE financial.payment_provider_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_provider_credentials FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.payment_provider_credentials
    FOR ALL
    USING (tenant_id = app.current_tenant());

-- +goose Down
DROP TABLE IF EXISTS financial.payment_provider_credentials;

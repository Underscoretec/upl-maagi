-- Migration: payment links (pay without signing in) + renter payment preferences
-- Purpose: renters who never sign in pay from a secure link sent by SMS, WhatsApp or email
--   (decided 2026-11-15; docs/proposals/architecture/mobile-money/mobile-money-out-of-band-payment-links.md).
--   financial.payment_links: one row per issued link; only the SHA-256 of the token is stored.
--   financial.renter_payment_preferences: how a renter last paid (provider, phone, PI-SPI alias)
--     so the next payment, in the portal or through a link, can be prefilled.
--   financial.lookup_payment_link_by_hash: SECURITY DEFINER lookup for the PUBLIC link
--     endpoints, which have no tenant context: returns only (tenant_id, link_id); the caller then
--     re-reads the link under the tenant's RLS scope (same convention as
--     financial.lookup_payment_tenant_by_reference).
-- Date: 2026-11-15
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.payment_links (
    id          uuid PRIMARY KEY,
    tenant_id   uuid NOT NULL,
    lease_id    uuid NOT NULL,
    renter_id   uuid NOT NULL,                 -- renter profile id (= invoices.client_id)
    token_hash  text NOT NULL,                 -- hex SHA-256 of the link token; the token itself is never stored
    status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active','used','revoked')),
    expires_at  timestamptz NOT NULL,
    payment_id  uuid,                          -- latest payment started through the link
    channel     text NOT NULL DEFAULT 'none' CHECK (channel IN ('none','email','sms','whatsapp')),
    used_at     timestamptz,
    created_by  uuid NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT payment_links_token_hash_key UNIQUE (token_hash)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_payment_links_lease_active
    ON financial.payment_links (tenant_id, lease_id) WHERE status = 'active';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_links ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_links FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_links;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.payment_links
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE ON financial.payment_links TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.renter_payment_preferences (
    tenant_id    uuid NOT NULL,
    renter_id    uuid NOT NULL,                -- renter profile id
    provider     text NOT NULL DEFAULT '',
    phone        text NOT NULL DEFAULT '',
    pispi_alias  text NOT NULL DEFAULT '',
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, renter_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.renter_payment_preferences ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.renter_payment_preferences FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.renter_payment_preferences;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.renter_payment_preferences
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE ON financial.renter_payment_preferences TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.lookup_payment_link_by_hash(p_token_hash TEXT)
RETURNS TABLE(tenant_id UUID, link_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, financial
AS $$
    SELECT tenant_id, id FROM financial.payment_links WHERE token_hash = p_token_hash;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
REVOKE ALL ON FUNCTION financial.lookup_payment_link_by_hash(TEXT) FROM PUBLIC;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION financial.lookup_payment_link_by_hash(TEXT) TO app_user;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS financial.lookup_payment_link_by_hash(TEXT);
DROP TABLE IF EXISTS financial.renter_payment_preferences;
DROP TABLE IF EXISTS financial.payment_links;
-- +goose StatementEnd

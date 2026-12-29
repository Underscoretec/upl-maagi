-- Migration: the expanded tax service (property tax redesign P0.5e).
-- Purpose:
--   * tax_service_prices: the agency's default price of each service (zero until the agency sets one).
--   * tax_owner_services: the services an owner signed for, with their price and the signing date (with the tax
--     engagement or an amendment). Nothing is charged for a service the owner did not sign.
--   * tax_service_items: each piece of work done for an owner (a certificate obtained, a visit to the tax office, a
--     history reconstructed, a representation), once per owner, service and source; its charge to the owner when it has
--     a price (the financial transaction).
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-26
-- migration_role-runnable (CREATE TABLE in the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_service_prices (
    tenant_id   uuid NOT NULL,
    service     text NOT NULL,
    amount      bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency    varchar(3) NOT NULL,
    updated_by  uuid,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, service)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_owner_services (
    tenant_id   uuid NOT NULL,
    owner_id    uuid NOT NULL,
    service     text NOT NULL,
    amount      bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency    varchar(3) NOT NULL,
    signed_on   date NOT NULL,
    created_by  uuid,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, owner_id, service)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_service_items (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    owner_id             uuid NOT NULL,
    taxpayer_profile_id  uuid,
    service              text NOT NULL,
    fiscal_year          integer NOT NULL,
    quantity             integer NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_amount          bigint NOT NULL DEFAULT 0 CHECK (unit_amount >= 0),
    amount               bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency             varchar(3) NOT NULL,
    description          text NOT NULL DEFAULT '',
    source_key           text NOT NULL,
    performed_on         date NOT NULL,
    transaction_id       uuid,
    created_by           uuid,
    created_at           timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tax_service_items_once UNIQUE (tenant_id, owner_id, service, source_key)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_service_items_owner_year ON tax.tax_service_items (tenant_id, owner_id, fiscal_year)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_service_prices ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_service_prices FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_service_prices
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_service_prices
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_service_prices TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_service_prices TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_owner_services ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_owner_services FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_owner_services
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_owner_services
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_owner_services TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_owner_services TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_service_items ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_service_items FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_service_items
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_service_items
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_service_items TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_service_items TO app_readonly
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_service_items
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_owner_services
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_service_prices
-- +goose StatementEnd

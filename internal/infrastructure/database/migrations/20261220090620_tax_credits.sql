-- Migration: credits on an owner's tax (property tax redesign §6.2 part 7, P1.1 WH-d)
-- Purpose: a verified renter withholding proof is tax the renter already paid to the authority for the
--   owner. It becomes a credit that reduces what remains to pay on the owner's tax file of the fiscal year
--   the rent belongs to. tax.tax_credits holds one credit per source and fiscal year (a proof whose rent
--   months span two years gives two), with the property and owner it belongs to, so it reaches the tax file
--   of that property and year even when that file is opened later. Other sources (relief, overpayment)
--   can use the same table later.
-- Date: 2026-12-20
-- migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_credits (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL,
    owner_id      uuid NOT NULL,
    property_id   uuid NOT NULL,
    fiscal_year   integer NOT NULL CHECK (fiscal_year BETWEEN 2000 AND 2200),
    source        text NOT NULL CHECK (source IN ('renter_withholding')),
    source_id     uuid NOT NULL,
    amount        bigint NOT NULL CHECK (amount > 0),
    currency      text NOT NULL,
    components    text[] NOT NULL DEFAULT '{}',
    description   text NOT NULL DEFAULT '',
    created_by    uuid,
    created_at    timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_credits_source_year ON tax.tax_credits (tenant_id, source, source_id, fiscal_year);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_credits_property_year ON tax.tax_credits (tenant_id, property_id, fiscal_year);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_credits ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE tax.tax_credits FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_credits;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_credits
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_credits TO app_user;
-- +goose StatementEnd
-- +goose StatementBegin
GRANT SELECT ON tax.tax_credits TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_credits;
-- +goose StatementEnd

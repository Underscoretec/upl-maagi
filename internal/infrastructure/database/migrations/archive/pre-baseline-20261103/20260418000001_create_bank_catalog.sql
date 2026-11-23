-- +goose Up
-- Migration: Create financial.bank_catalog table
-- Purpose: Global read-only catalog of banks for cheque payment capture feature
-- Date: 2026-04-18

CREATE TABLE IF NOT EXISTS financial.bank_catalog (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country     VARCHAR(2) NOT NULL,
    short_name  VARCHAR(50) NOT NULL,
    full_name   VARCHAR(200) NOT NULL,
    swift_code  VARCHAR(11),
    active      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(country, short_name)
);

-- No RLS — global catalog, read-only by all tenants
GRANT SELECT ON financial.bank_catalog TO app_user;

CREATE INDEX IF NOT EXISTS idx_bank_catalog_country
    ON financial.bank_catalog(country) WHERE active = true;

COMMENT ON TABLE financial.bank_catalog IS 'Global read-only catalog of banks; no tenant_id, no RLS required. Used for cheque payment capture lookups.';
COMMENT ON COLUMN financial.bank_catalog.country IS 'ISO 3166-1 alpha-2 country code (e.g. CI, SN, GH)';
COMMENT ON COLUMN financial.bank_catalog.short_name IS 'Common short name / abbreviation used by the bank (e.g. BNI, SIB)';
COMMENT ON COLUMN financial.bank_catalog.full_name IS 'Official full legal name of the bank';
COMMENT ON COLUMN financial.bank_catalog.swift_code IS 'SWIFT/BIC code (8 or 11 chars); NULL when not publicly known';
COMMENT ON COLUMN financial.bank_catalog.active IS 'Set to false to soft-delete deprecated/merged banks without breaking historical records';

-- +goose Down
DROP TABLE IF EXISTS financial.bank_catalog;

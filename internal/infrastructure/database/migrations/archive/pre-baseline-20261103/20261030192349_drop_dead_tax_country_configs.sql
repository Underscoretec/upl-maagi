-- Migration: drop the dead tax.country_configs table (config consolidation CFG.2c)
-- Purpose: tax.country_configs (created by 20250828120009 + 20250830000000) has always been EMPTY with no
--   DB reader — the real country tax config was a hardcoded Go map (tax/domain/country_config.go), which
--   CFG.2b moved into L1 (config.country_profiles.config.tax, loaded at startup) and CFG.2c retired. With
--   the Go map gone and L1 the single source of record, this table is pure dead weight — drop it.
--   See docs/proposals/architecture/country-profiles-l1-consolidation.md.
-- Date: 2026-10-30
--
-- Idempotent; migration_role-runnable (migration_role owns the table).

-- +goose Up
DROP TABLE IF EXISTS tax.country_configs;

-- +goose Down
-- Recreate the (empty) table with its original shape so `goose down` is reversible. It had 0 rows and no
-- reader, so nothing is re-seeded.
CREATE TABLE IF NOT EXISTS tax.country_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    country_code VARCHAR(2) NOT NULL,
    country_name VARCHAR(255) NOT NULL,
    tax_types JSONB NOT NULL DEFAULT '[]',
    standard_rates JSONB DEFAULT '{}',
    property_tax_rate DECIMAL(5,2),
    property_tax_calculation_method VARCHAR(50),
    property_tax_exemptions JSONB DEFAULT '[]',
    rental_income_tax_rate DECIMAL(5,2),
    rental_deductible_expenses JSONB DEFAULT '[]',
    capital_gains_tax_rate DECIMAL(5,2),
    capital_gains_exemptions JSONB DEFAULT '[]',
    filing_deadlines JSONB DEFAULT '{}',
    required_documents JSONB DEFAULT '[]',
    accepted_payment_methods JSONB DEFAULT '[]',
    supported_payment_schedules JSONB DEFAULT '["quarterly", "annual"]',
    late_filing_penalty_rate DECIMAL(5,2),
    late_payment_penalty_rate DECIMAL(5,2),
    interest_rate DECIMAL(5,2),
    grace_period_days INTEGER DEFAULT 0,
    currency VARCHAR(3) NOT NULL,
    language VARCHAR(3) DEFAULT 'en',
    legal_system VARCHAR(50) DEFAULT 'common_law',
    is_active BOOLEAN DEFAULT TRUE,
    effective_from DATE NOT NULL,
    effective_to DATE,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1,
    CONSTRAINT unique_active_country UNIQUE(country_code, is_active) DEFERRABLE INITIALLY DEFERRED
);

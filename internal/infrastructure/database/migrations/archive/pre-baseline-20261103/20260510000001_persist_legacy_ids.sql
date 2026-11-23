-- Migration: Persist legacy IDs on renters, units, properties, and leases
-- Purpose: Enable the legacy-ID resolver pre-processor to look up MAAGI entities
--          by their legacy IDs without DB access; phase A of the legacy-migration slice.
-- Date: 2026-05-10
-- References: docs/proposals/agency/bulk-import/legacy-migration/legacy-id-persistence-and-payment-resolver.md

-- +goose Up

-- rental.renters: add metadata JSONB column (owners and leases already have it)
ALTER TABLE rental.renters
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}';

-- Partial index: only index rows where a legacy_renter_id was persisted.
-- Keeps index size proportional to legacy-imported rows only.
CREATE INDEX IF NOT EXISTS idx_renters_legacy_id
    ON rental.renters ((metadata->>'legacy_renter_id'))
    WHERE metadata ? 'legacy_renter_id';

-- property.units: add import_metadata JSONB column (properties already have it)
ALTER TABLE property.units
    ADD COLUMN IF NOT EXISTS import_metadata JSONB NOT NULL DEFAULT '{}';

-- Partial index for unit legacy ID lookups
CREATE INDEX IF NOT EXISTS idx_units_legacy_id
    ON property.units ((import_metadata->>'legacy_unit_id'))
    WHERE import_metadata ? 'legacy_unit_id';

-- property.properties: partial index for legacy_property_id (column already exists)
CREATE INDEX IF NOT EXISTS idx_properties_legacy_id
    ON property.properties ((import_metadata->>'legacy_property_id'))
    WHERE import_metadata ? 'legacy_property_id';

-- rental.leases: partial indexes for both legacy lease key variants (column already exists)
CREATE INDEX IF NOT EXISTS idx_leases_legacy_id
    ON rental.leases ((metadata->>'legacy_lease_id'))
    WHERE metadata ? 'legacy_lease_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_lease_number
    ON rental.leases ((metadata->>'legacy_lease_number'))
    WHERE metadata ? 'legacy_lease_number';

-- +goose Down

DROP INDEX IF EXISTS rental.idx_leases_legacy_lease_number;
DROP INDEX IF EXISTS rental.idx_leases_legacy_id;
DROP INDEX IF EXISTS property.idx_properties_legacy_id;
DROP INDEX IF EXISTS property.idx_units_legacy_id;
DROP INDEX IF EXISTS rental.idx_renters_legacy_id;
ALTER TABLE property.units DROP COLUMN IF EXISTS import_metadata;
ALTER TABLE rental.renters DROP COLUMN IF EXISTS metadata;

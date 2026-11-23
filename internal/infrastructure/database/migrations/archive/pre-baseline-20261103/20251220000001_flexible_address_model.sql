-- +goose Up
-- +goose StatementBegin
-- Migration: Flexible Address Model for Property Bulk Import
-- Purpose: Add support for cadastral data, alternative location formats, and flexible address validation
-- Date: 2025-12-20
-- Reference: docs/proposals/refactor/bulk-import/PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md

-- Step 1: Backfill NULL country values before adding NOT NULL constraint
UPDATE property.properties
SET country = 'Unknown'
WHERE country IS NULL;

-- Step 2: Remove default and add NOT NULL constraint to country
ALTER TABLE property.properties
ALTER COLUMN country DROP DEFAULT,
ALTER COLUMN country SET NOT NULL;

-- Step 3: Add administrative hierarchy columns
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS municipality VARCHAR(255),
ADD COLUMN IF NOT EXISTS department VARCHAR(255),
ADD COLUMN IF NOT EXISTS district VARCHAR(255),
ADD COLUMN IF NOT EXISTS estate VARCHAR(255);

-- Step 4: Add cadastral data columns (lot/parcel/section/block)
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS lot_number VARCHAR(50),
ADD COLUMN IF NOT EXISTS section VARCHAR(50),
ADD COLUMN IF NOT EXISTS parcel VARCHAR(50),
ADD COLUMN IF NOT EXISTS block VARCHAR(50),
ADD COLUMN IF NOT EXISTS land_registry_ref VARCHAR(255);

-- Step 5: Add alternative location identifiers
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS address_description TEXT,
ADD COLUMN IF NOT EXISTS plus_code VARCHAR(50),
ADD COLUMN IF NOT EXISTS what3words VARCHAR(100);

-- Step 6: Add flexible location data storage (for extensibility)
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS location_data JSONB DEFAULT '{}';

-- Step 7: Add catch-all metadata for import data not fitting standard fields
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS import_metadata JSONB DEFAULT '{}';

-- Step 8: Add indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_properties_lot_section_parcel
ON property.properties(lot_number, section, parcel)
WHERE lot_number IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_properties_municipality
ON property.properties(municipality)
WHERE municipality IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_properties_country
ON property.properties(country);

CREATE INDEX IF NOT EXISTS idx_properties_department
ON property.properties(department)
WHERE department IS NOT NULL;

-- Step 9: Add column comments for documentation
COMMENT ON COLUMN property.properties.municipality IS 'Municipality/Commune - administrative division';
COMMENT ON COLUMN property.properties.department IS 'Department - sub-region administrative division';
COMMENT ON COLUMN property.properties.district IS 'District/Arrondissement - local administrative area';
COMMENT ON COLUMN property.properties.estate IS 'Estate/Lotissement/Cité - named development or subdivision';
COMMENT ON COLUMN property.properties.lot_number IS 'Cadastral lot number';
COMMENT ON COLUMN property.properties.section IS 'Cadastral section identifier';
COMMENT ON COLUMN property.properties.parcel IS 'Cadastral parcel number';
COMMENT ON COLUMN property.properties.block IS 'Cadastral block/ilot number';
COMMENT ON COLUMN property.properties.land_registry_ref IS 'Land registry reference (e.g., NICAD in Senegal)';
COMMENT ON COLUMN property.properties.address_description IS 'Free-form location description for areas without formal addresses';
COMMENT ON COLUMN property.properties.plus_code IS 'Google Plus Code for precise geolocation';
COMMENT ON COLUMN property.properties.what3words IS 'What3Words address for location';
COMMENT ON COLUMN property.properties.location_data IS 'Extensible JSON storage for additional location data';
COMMENT ON COLUMN property.properties.import_metadata IS 'Catch-all JSON field for import data not fitting standard columns';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove flexible address columns and restore country default

-- Drop indexes first
DROP INDEX IF EXISTS property.idx_properties_lot_section_parcel;
DROP INDEX IF EXISTS property.idx_properties_municipality;
DROP INDEX IF EXISTS property.idx_properties_country;
DROP INDEX IF EXISTS property.idx_properties_department;

-- Remove new columns
ALTER TABLE property.properties
DROP COLUMN IF EXISTS municipality,
DROP COLUMN IF EXISTS department,
DROP COLUMN IF EXISTS district,
DROP COLUMN IF EXISTS estate,
DROP COLUMN IF EXISTS lot_number,
DROP COLUMN IF EXISTS section,
DROP COLUMN IF EXISTS parcel,
DROP COLUMN IF EXISTS block,
DROP COLUMN IF EXISTS land_registry_ref,
DROP COLUMN IF EXISTS address_description,
DROP COLUMN IF EXISTS plus_code,
DROP COLUMN IF EXISTS what3words,
DROP COLUMN IF EXISTS location_data,
DROP COLUMN IF EXISTS import_metadata;

-- Restore country default (but keep NOT NULL as it's safer)
ALTER TABLE property.properties
ALTER COLUMN country SET DEFAULT 'Senegal';

-- +goose StatementEnd

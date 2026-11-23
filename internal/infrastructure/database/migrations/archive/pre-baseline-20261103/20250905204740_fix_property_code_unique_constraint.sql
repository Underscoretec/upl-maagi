-- +goose Up
-- Drop the existing unique constraint/index on property_code
DROP INDEX IF EXISTS property.idx_property_code_unique;
ALTER TABLE property.properties DROP CONSTRAINT IF EXISTS properties_property_code_key;

-- Create a partial unique index that only applies to non-NULL, non-empty property codes
CREATE UNIQUE INDEX idx_property_code_unique_non_null 
ON property.properties (property_code) 
WHERE property_code IS NOT NULL AND property_code != '';

-- +goose Down
-- Restore original unique constraint
DROP INDEX IF EXISTS property.idx_property_code_unique_non_null;

-- Restore original constraint (this may fail if there are duplicate empty strings)
CREATE UNIQUE INDEX IF NOT EXISTS idx_property_code_unique 
ON property.properties (property_code) 
WHERE property_code IS NOT NULL;

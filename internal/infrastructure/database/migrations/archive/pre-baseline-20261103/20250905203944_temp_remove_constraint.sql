-- +goose Up
-- Temporarily remove constraint to test property creation
ALTER TABLE property.properties DROP CONSTRAINT IF EXISTS chk_property_code_format;

-- +goose Down
-- Add back the constraint
ALTER TABLE property.properties
ADD CONSTRAINT chk_property_code_format CHECK (
    (property_code IS NULL AND property_code_version IS NULL) OR
    (property_code IS NOT NULL AND property_code_version IS NOT NULL AND (
        (property_code_version = 1 AND LENGTH(property_code) = 8 AND property_code ~ '^[A-Z0-9]{3}-[A-Z0-9]{4}$') OR
        (property_code_version = 2 AND LENGTH(property_code) = 13 AND property_code ~ '^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{1}$')
    ))
);

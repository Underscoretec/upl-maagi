-- +goose Up
-- Add Property Codes to Existing Seed Data
-- Migration: 20250905121000_add_property_codes_to_seed_data.sql

-- Add sample property codes to existing seed data
-- Note: These are hardcoded for demo purposes - in production, use the PropertyCodeService

UPDATE property.properties 
SET property_code = 'ABC12-XY345-K', property_code_version = 2 
WHERE title LIKE '%Luxury Villa%' AND property_code IS NULL;

UPDATE property.properties 
SET property_code = 'DEF34-ZW567-M', property_code_version = 2 
WHERE title LIKE '%Downtown Apartment%' AND property_code IS NULL;

UPDATE property.properties 
SET property_code = 'GHJ56-QA789-P', property_code_version = 2 
WHERE title LIKE '%Suburban House%' AND property_code IS NULL;

UPDATE property.properties 
SET property_code = 'KLM78-ER234-R', property_code_version = 2 
WHERE title LIKE '%Office Space%' AND property_code IS NULL;

UPDATE property.properties 
SET property_code = 'NPQ90-TY456-S', property_code_version = 2 
WHERE title LIKE '%Warehouse%' AND property_code IS NULL;

-- Add property codes to any remaining properties using simple sequential pattern
WITH numbered_properties AS (
    SELECT id, ROW_NUMBER() OVER (ORDER BY created_at) as rn
    FROM property.properties 
    WHERE property_code IS NULL
)
UPDATE property.properties 
SET 
    property_code = 'TST' || LPAD(numbered_properties.rn::text, 2, '0') || '-DEMO' || LPAD(numbered_properties.rn::text, 1, '0') || '-X',
    property_code_version = 2
FROM numbered_properties
WHERE property.properties.id = numbered_properties.id;

-- Update lease records with corresponding property codes
UPDATE rental.leases 
SET property_code = p.property_code 
FROM property.properties p 
WHERE rental.leases.property_id = p.id 
AND rental.leases.property_code IS NULL 
AND p.property_code IS NOT NULL;

-- Log the migration in the audit table
INSERT INTO property.property_code_audit (
    tenant_id, 
    operation_type, 
    property_code, 
    code_version, 
    is_valid, 
    created_at
) VALUES (
    '550e8400-e29b-41d4-a716-446655440001', 
    'migration', 
    'SEED-MIGRATED', 
    2, 
    true, 
    NOW()
);

-- +goose Down
-- Remove property codes added by this migration

UPDATE property.properties 
SET property_code = NULL, property_code_version = 2 
WHERE property_code IN ('ABC12-XY345-K', 'DEF34-ZW567-M', 'GHJ56-QA789-P', 'KLM78-ER234-R', 'NPQ90-TY456-S')
   OR property_code LIKE 'TST%';

UPDATE rental.leases 
SET property_code = NULL 
WHERE property_code IN ('ABC12-XY345-K', 'DEF34-ZW567-M', 'GHJ56-QA789-P', 'KLM78-ER234-R', 'NPQ90-TY456-S')
   OR property_code LIKE 'TST%';

DELETE FROM property.property_code_audit 
WHERE property_code = 'SEED-MIGRATED';
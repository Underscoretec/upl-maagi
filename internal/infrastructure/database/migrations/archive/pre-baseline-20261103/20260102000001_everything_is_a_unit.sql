-- +goose Up
-- Migration: Everything is a Unit
-- Purpose: Implement the "Everything is a Unit" model where all leasable spaces are represented as units
-- This ensures consistency in lease-to-rentable-space relationships
-- Date: 2026-01-02

-- Phase 1: Create auto-units for existing non-multi-unit properties that don't have units
-- This covers single-family homes, villas, land parcels, etc.
-- The unit inherits characteristics from the parent property

INSERT INTO property.units (
    id,
    tenant_id,
    property_id,
    unit_number,
    unit_type,
    status,
    total_area,
    bedrooms,
    bathrooms,
    furnishing,
    created_by,
    created_at,
    updated_at,
    version
)
SELECT
    gen_random_uuid(),
    p.tenant_id,
    p.id,
    COALESCE(p.property_code, 'MAIN'),
    -- Map property types to unit types
    CASE
        WHEN p.property_type::text = 'land' THEN 'land'
        WHEN p.property_type::text = 'apartment' THEN 'apartment'
        WHEN p.property_type::text = 'studio' THEN 'studio'
        WHEN p.property_type::text = 'office' THEN 'office'
        WHEN p.property_type::text = 'warehouse' THEN 'warehouse'
        WHEN p.property_type::text = 'retail' THEN 'retail'
        WHEN p.property_type::text = 'commercial' THEN 'commercial'
        ELSE 'whole_property'
    END,
    -- Map property status to unit status
    CASE
        WHEN p.property_status::text = 'rented' THEN 'rented'
        WHEN p.property_status::text = 'maintenance' THEN 'maintenance'
        ELSE 'available'
    END,
    p.total_area,
    COALESCE(p.bedrooms, 0),
    COALESCE(p.bathrooms, 0),
    COALESCE(p.furnishing::text, 'unfurnished'),
    p.created_by,  -- Inherit created_by from property
    NOW(),
    NOW(),
    0
FROM property.properties p
WHERE p.is_multi_unit = false
AND NOT EXISTS (
    SELECT 1 FROM property.units u WHERE u.property_id = p.id
);

-- Phase 2: Update existing leases that have property_id but no unit_id
-- Link them to the auto-created units

UPDATE rental.leases l
SET unit_id = (
    SELECT u.id
    FROM property.units u
    WHERE u.property_id = l.property_id
    ORDER BY u.created_at ASC
    LIMIT 1
)
WHERE l.unit_id IS NULL
AND l.property_id IS NOT NULL
AND EXISTS (
    SELECT 1 FROM property.units u WHERE u.property_id = l.property_id
);

-- Phase 3: Update unit status based on active leases
-- Mark units as 'rented' if they have an active lease

UPDATE property.units u
SET status = 'rented',
    updated_at = NOW()
WHERE EXISTS (
    SELECT 1 FROM rental.leases l
    WHERE l.unit_id = u.id
    AND l.status = 'active'
)
AND u.status != 'rented';

-- Phase 4: Update property.total_units for properties that didn't have it set
UPDATE property.properties p
SET total_units = (
    SELECT COUNT(*) FROM property.units u WHERE u.property_id = p.id
)
WHERE p.total_units IS NULL
AND EXISTS (
    SELECT 1 FROM property.units u WHERE u.property_id = p.id
);

-- Add index for efficient unit lookup by property
CREATE INDEX IF NOT EXISTS idx_units_property_id_unit_number
ON property.units(property_id, unit_number);

-- Add comment documenting the "Everything is a Unit" model
COMMENT ON TABLE property.units IS
'Units represent all leasable spaces within properties.
In the "Everything is a Unit" model:
- Multi-unit properties (apartments, condos) have multiple units
- Single-unit properties (villas, land) have exactly one auto-created unit
- Leases always reference a unit, never a property directly
Unit types: apartment, studio, penthouse, loft, duplex, retail, office, warehouse,
parking, storage, commercial, whole_property, land';

-- +goose Down
-- Note: Rollback is destructive - it will delete auto-created units

-- Remove unit_id references from leases that were auto-linked
UPDATE rental.leases l
SET unit_id = NULL
WHERE l.unit_id IN (
    SELECT u.id FROM property.units u
    WHERE u.unit_type IN ('whole_property', 'land')
);

-- Delete auto-created units (those with single-unit types created by this migration)
DELETE FROM property.units
WHERE unit_type IN ('whole_property', 'land');

-- Reset total_units for affected properties
UPDATE property.properties p
SET total_units = NULL
WHERE p.is_multi_unit = false;

-- Remove index
DROP INDEX IF EXISTS property.idx_units_property_id_unit_number;

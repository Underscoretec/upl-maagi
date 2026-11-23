-- +goose Up
-- Migration: Clean up orphaned property_owners entries
-- Purpose: Remove property_owners entries pointing to non-existent properties
-- Date: 2026-01-13

-- Delete orphaned property_owners entries (properties that don't exist)
DELETE FROM owner.property_owners po
WHERE NOT EXISTS (
    SELECT 1 FROM property.properties p WHERE p.id = po.property_id
);

-- Add comment explaining the fix
COMMENT ON TABLE owner.property_owners IS 'Junction table linking owners to properties. Should be kept in sync with property.properties table.';

-- +goose Down
-- Cannot restore deleted orphaned records - they pointed to non-existent data

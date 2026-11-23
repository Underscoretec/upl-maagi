-- Migration: Backfill all property ownership records
-- Purpose: Create property_owners records for ALL existing properties
-- Date: 2025-10-23
--
-- This migration ensures that every property with an owner_id has a corresponding
-- property_owners record for the owner portal to function correctly.
-- This is a one-time backfill to address historical data before the event-driven
-- ownership creation was implemented.

-- +goose Up

-- Create property ownership records for ALL properties that have an owner_id
-- but don't yet have a property_owners record
INSERT INTO owner.property_owners (
    id,
    tenant_id,
    owner_id,
    property_id,
    ownership_percentage,
    ownership_type,
    is_primary,
    is_active,
    start_date,
    created_at,
    updated_at,
    created_by
)
SELECT
    uuid_generate_v4() AS id,
    p.tenant_id,
    p.owner_id,
    p.id AS property_id,
    100.00 AS ownership_percentage,      -- Default to full ownership
    'full' AS ownership_type,            -- Default to full ownership type
    true AS is_primary,                  -- Mark as primary owner
    true AS is_active,                   -- Mark as active
    COALESCE(p.created_at::date, CURRENT_DATE) AS start_date,  -- Use property creation date
    NOW() AS created_at,
    NOW() AS updated_at,
    p.created_by
FROM property.properties p
LEFT JOIN owner.property_owners po
    ON po.property_id = p.id
    AND po.tenant_id = p.tenant_id
    AND po.owner_id = p.owner_id
WHERE
    po.id IS NULL                        -- Only create if ownership record doesn't exist
    AND p.owner_id IS NOT NULL           -- Only for properties with an owner
    AND p.tenant_id IS NOT NULL          -- Only for properties with a tenant
ON CONFLICT (id) DO NOTHING;

-- Property ownership records have been created for all existing properties

-- Add helpful index if it doesn't exist
CREATE INDEX IF NOT EXISTS idx_property_owners_owner_id
    ON owner.property_owners(owner_id);

CREATE INDEX IF NOT EXISTS idx_property_owners_property_id
    ON owner.property_owners(property_id);

CREATE INDEX IF NOT EXISTS idx_property_owners_tenant_id_owner_id
    ON owner.property_owners(tenant_id, owner_id);

-- +goose Down

-- Remove only the property ownership records created by this migration
-- Note: This is approximate since we can't track exactly which records were created
-- by this migration vs. the previous seed migration or the event handler
DELETE FROM owner.property_owners
WHERE created_at >= (
    SELECT started_at
    FROM goose_db_version
    WHERE version_id = 20251023000003
    LIMIT 1
);

RAISE NOTICE 'Rolled back property ownership backfill migration';

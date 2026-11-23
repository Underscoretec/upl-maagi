-- Migration: Sync property_owners table with properties
-- Purpose: Ensure all properties with an owner_id have a corresponding property_owners record
-- Date: 2025-12-14
--
-- This migration addresses the data consistency issue where properties assigned to owners
-- may not have corresponding records in the owner.property_owners table. This can happen when:
-- 1. Properties are created via the API but the event handler fails
-- 2. Properties are assigned to owners after the initial backfill migration
-- 3. Properties are updated to have a different owner_id

-- +goose Up

-- Insert missing property_owners records for all properties that have an owner_id
-- but don't have a corresponding property_owners record
-- +goose StatementBegin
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
    100.00 AS ownership_percentage,
    'full' AS ownership_type,
    true AS is_primary,
    true AS is_active,
    COALESCE(p.created_at::date, CURRENT_DATE) AS start_date,
    NOW() AS created_at,
    NOW() AS updated_at,
    COALESCE(p.created_by, p.owner_id) AS created_by
FROM property.properties p
LEFT JOIN owner.property_owners po
    ON po.property_id = p.id
    AND po.tenant_id = p.tenant_id
WHERE
    po.id IS NULL                        -- Only create if ownership record doesn't exist
    AND p.owner_id IS NOT NULL           -- Only for properties with an owner
    AND p.tenant_id IS NOT NULL          -- Only for properties with a tenant
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- Also update any property_owners records where the owner_id doesn't match the property's owner_id
-- This handles cases where the property was reassigned to a different owner
-- +goose StatementBegin
UPDATE owner.property_owners po
SET
    is_active = false,
    updated_at = NOW()
FROM property.properties p
WHERE
    po.property_id = p.id
    AND po.tenant_id = p.tenant_id
    AND po.owner_id != p.owner_id
    AND po.is_active = true;
-- +goose StatementEnd

-- Create new ownership records for properties that were reassigned
-- +goose StatementBegin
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
    100.00 AS ownership_percentage,
    'full' AS ownership_type,
    true AS is_primary,
    true AS is_active,
    CURRENT_DATE AS start_date,
    NOW() AS created_at,
    NOW() AS updated_at,
    COALESCE(p.created_by, p.owner_id) AS created_by
FROM property.properties p
LEFT JOIN owner.property_owners po
    ON po.property_id = p.id
    AND po.tenant_id = p.tenant_id
    AND po.owner_id = p.owner_id
    AND po.is_active = true
WHERE
    po.id IS NULL                        -- No active ownership record for current owner
    AND p.owner_id IS NOT NULL           -- Only for properties with an owner
    AND p.tenant_id IS NOT NULL          -- Only for properties with a tenant
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- Add helpful index if it doesn't exist
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_property_owners_owner_id
    ON owner.property_owners(owner_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_property_owners_property_id
    ON owner.property_owners(property_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_property_owners_tenant_id_owner_id
    ON owner.property_owners(tenant_id, owner_id);
-- +goose StatementEnd

-- Log the sync result
-- +goose StatementBegin
DO $$
DECLARE
    synced_count INT;
BEGIN
    SELECT COUNT(*) INTO synced_count
    FROM owner.property_owners po
    WHERE po.created_at >= NOW() - INTERVAL '1 minute';

    RAISE NOTICE 'Property owners sync complete. % records created/updated', synced_count;
END $$;
-- +goose StatementEnd

-- +goose Down

-- Remove records created by this migration (approximate - removes records created in the last minute of migration run)
-- +goose StatementBegin
DELETE FROM owner.property_owners
WHERE created_at >= (
    SELECT started_at
    FROM goose_db_version
    WHERE version_id = 20251214000001
    LIMIT 1
);
-- +goose StatementEnd

-- Migration: Backfill unit_id on maintenance requests
-- Purpose: For properties with exactly one unit, auto-assign that unit to their maintenance requests.
--          This ensures unit information is available in API responses without extra lookups.
-- Date: 2026-03-22

-- +goose Up

-- Backfill unit_id for maintenance requests where:
-- 1. unit_id is currently NULL
-- 2. The request's property has exactly one unit
UPDATE maintenance.maintenance_requests mr
SET unit_id = (
    SELECT u.id
    FROM property.units u
    WHERE u.property_id = mr.property_id
    LIMIT 1
)
WHERE mr.unit_id IS NULL
AND (SELECT COUNT(*) FROM property.units WHERE property_id = mr.property_id) = 1;

-- +goose Down

-- Revert: clear unit_id that was auto-assigned
-- Note: This is a best-effort revert. It clears unit_id for single-unit property requests,
-- which may also clear manually-set values if any were added after the migration.
UPDATE maintenance.maintenance_requests mr
SET unit_id = NULL
WHERE mr.unit_id IS NOT NULL
AND (SELECT COUNT(*) FROM property.units WHERE property_id = mr.property_id) = 1;

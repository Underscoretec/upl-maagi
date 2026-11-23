-- Migration: Fix unit status for active leases
-- Purpose: Units with active leases should have status 'rented' but were left as 'available'
--          due to silent error swallowing in ActivateLease/CreateLease methods
-- Date: 2026-03-20

-- +goose Up

-- Update units that have an active lease but are not marked as 'rented'
UPDATE property.units u
SET status = 'rented',
    updated_at = NOW()
FROM rental.leases l
WHERE l.unit_id = u.id
  AND l.status = 'active'
  AND u.status != 'rented';

-- Also recalculate property status based on unit occupancy
-- Properties where ALL units are rented → 'fully_rented'
-- Properties where SOME units are rented → 'partially_rented'
-- Properties where NO units are rented → keep current status
UPDATE property.properties p
SET property_status = CASE
    WHEN unit_stats.total_units = unit_stats.rented_units THEN 'fully_rented'
    WHEN unit_stats.rented_units > 0 THEN 'partially_rented'
    ELSE p.property_status
END,
updated_at = NOW()
FROM (
    SELECT u.property_id,
           COUNT(*) AS total_units,
           COUNT(*) FILTER (WHERE u.status = 'rented') AS rented_units
    FROM property.units u
    GROUP BY u.property_id
) unit_stats
WHERE p.id = unit_stats.property_id
  AND unit_stats.rented_units > 0
  AND p.property_status NOT IN ('fully_rented', 'partially_rented');

-- +goose Down

-- Note: Cannot safely revert since we don't know original unit statuses
-- This is a data fix for production inconsistency
SELECT 1;

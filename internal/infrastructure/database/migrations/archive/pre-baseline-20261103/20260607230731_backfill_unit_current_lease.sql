-- Migration: Backfill property.units.current_lease_id
-- Purpose: For every unit currently in 'rented' status, set
--          current_lease_id to the most recent active lease on that unit.
--          Without this, re-activation flows after F8 lands would see
--          rented units with NULL current_lease_id and treat them as
--          "conflicting" rather than "same lease re-claiming."
-- Date: 2026-06-07

-- +goose Up

UPDATE property.units u
SET current_lease_id = sub.lease_id
FROM (
  SELECT DISTINCT ON (l.unit_id)
    l.unit_id,
    l.id AS lease_id
  FROM rental.leases l
  WHERE l.unit_id IS NOT NULL
    AND l.status = 'active'
  ORDER BY l.unit_id, l.updated_at DESC, l.created_at DESC
) sub
WHERE u.id = sub.unit_id
  AND u.status = 'rented'
  AND u.current_lease_id IS NULL;

-- +goose Down
-- No down — backfill is idempotent and reversing it would put units back
-- into the ambiguous state the F8 fix relies on disambiguating.
SELECT 1;

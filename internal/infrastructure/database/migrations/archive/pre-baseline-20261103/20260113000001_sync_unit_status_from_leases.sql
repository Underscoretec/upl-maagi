-- +goose Up
-- +goose StatementBegin
-- Migration: Sync unit status from existing leases
-- Purpose: Update unit status to 'rented' for units that have active/draft leases
-- Date: 2026-01-13
--
-- This fixes data imported before the lease-unit status sync was implemented.
-- When a lease is created with a unit_id, the unit status should be set to 'rented'.

-- Update unit status to 'rented' for units that have leases with draft or active status
UPDATE property.units u
SET status = 'rented',
    updated_at = NOW()
FROM rental.leases l
WHERE l.unit_id = u.id
  AND l.deleted_at IS NULL
  AND l.status IN ('draft', 'active', 'pending')
  AND u.status = 'available';

-- Log the update
DO $$
DECLARE
    updated_count INT;
BEGIN
    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RAISE NOTICE 'Updated % units to rented status based on existing leases', updated_count;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: This down migration sets units back to 'available' but should be used with caution
-- as it may incorrectly mark legitimately rented units as available.
-- In practice, you would want to keep the corrected data.

-- No automatic rollback - manual intervention required if needed
-- +goose StatementEnd

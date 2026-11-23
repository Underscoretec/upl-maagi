-- Migration: Add property.units.current_lease_id
-- Purpose: Track which lease currently occupies a unit so MarkOccupied
--          can distinguish "same lease re-claiming" (idempotent) from
--          "another lease conflicting" (real error). Vacate clears it.
-- Strategy: see docs/implementation/agency/workflows/temporal-io-pilot/FOLLOW-UPS.md (F8)
-- Date: 2026-06-07

-- +goose Up

ALTER TABLE property.units
  ADD COLUMN IF NOT EXISTS current_lease_id UUID NULL
    REFERENCES rental.leases(id) ON DELETE SET NULL;

COMMENT ON COLUMN property.units.current_lease_id IS
  'Lease currently occupying this unit. NULL = vacant. MarkOccupied sets it; Vacate / CancelReservation clear it. Domain enforces single-occupier — MarkOccupied rejects a different leaseID when already set.';

CREATE INDEX IF NOT EXISTS idx_units_current_lease
  ON property.units(tenant_id, current_lease_id)
  WHERE current_lease_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS property.idx_units_current_lease;
ALTER TABLE property.units DROP COLUMN IF EXISTS current_lease_id;

-- Migration: Multi-Unit Property Improvements
-- Purpose: Add unit linkage to maintenance requests and last_lease_end_date to renters
-- Date: 2025-12-29
-- Based on: IMPLEMENTATION_PLAN.md Phase 1

-- +goose Up

-- ============================================================================
-- PART 1: Maintenance Request Unit Linkage
-- ============================================================================

-- Add unit_id to maintenance requests for multi-unit properties
ALTER TABLE maintenance.maintenance_requests
    ADD COLUMN IF NOT EXISTS unit_id UUID;

-- Add foreign key constraint to units table
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_maintenance_requests_unit'
    ) THEN
        ALTER TABLE maintenance.maintenance_requests
            ADD CONSTRAINT fk_maintenance_requests_unit
            FOREIGN KEY (unit_id) REFERENCES property.units(id) ON DELETE SET NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- Add location_type for cost allocation classification
ALTER TABLE maintenance.maintenance_requests
    ADD COLUMN IF NOT EXISTS location_type VARCHAR(50) DEFAULT 'unit';

-- Add check constraint for location_type
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'maintenance_requests_location_type_check'
    ) THEN
        ALTER TABLE maintenance.maintenance_requests
            ADD CONSTRAINT maintenance_requests_location_type_check
            CHECK (location_type IN ('unit', 'common_area', 'exterior', 'building_system'));
    END IF;
END $$;
-- +goose StatementEnd

-- Add cost_allocation for determining who pays
ALTER TABLE maintenance.maintenance_requests
    ADD COLUMN IF NOT EXISTS cost_allocation VARCHAR(50) DEFAULT 'owner';

-- Add check constraint for cost_allocation
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'maintenance_requests_cost_allocation_check'
    ) THEN
        ALTER TABLE maintenance.maintenance_requests
            ADD CONSTRAINT maintenance_requests_cost_allocation_check
            CHECK (cost_allocation IN ('owner', 'tenant', 'shared', 'hoa'));
    END IF;
END $$;
-- +goose StatementEnd

-- Index for unit lookups on maintenance requests
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_unit_id
ON maintenance.maintenance_requests(unit_id) WHERE unit_id IS NOT NULL;

-- Index for location_type queries (e.g., reporting on common area vs unit issues)
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_location_type
ON maintenance.maintenance_requests(location_type);

-- Comments
COMMENT ON COLUMN maintenance.maintenance_requests.unit_id IS 'Reference to specific unit for multi-unit properties (null for property-level or single-unit)';
COMMENT ON COLUMN maintenance.maintenance_requests.location_type IS 'Location classification: unit, common_area, exterior, building_system';
COMMENT ON COLUMN maintenance.maintenance_requests.cost_allocation IS 'Who pays: owner (default), tenant, shared, hoa';

-- ============================================================================
-- PART 2: Renter Last Lease End Date (for retention tracking)
-- ============================================================================

-- Add last_lease_end_date for tracking when renters become former
ALTER TABLE rental.renters
    ADD COLUMN IF NOT EXISTS last_lease_end_date TIMESTAMPTZ;

-- Index for retention policy queries (find renters with old last_lease_end_date)
CREATE INDEX IF NOT EXISTS idx_renters_last_lease_end_date
ON rental.renters(last_lease_end_date)
WHERE status = 'former' AND last_lease_end_date IS NOT NULL;

-- Comment
COMMENT ON COLUMN rental.renters.last_lease_end_date IS 'Timestamp of most recent lease termination - used for retention policies';

-- +goose Down

-- Remove renter last_lease_end_date
DROP INDEX IF EXISTS rental.idx_renters_last_lease_end_date;
ALTER TABLE rental.renters DROP COLUMN IF EXISTS last_lease_end_date;

-- Remove maintenance request columns
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_location_type;
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_unit_id;
ALTER TABLE maintenance.maintenance_requests DROP CONSTRAINT IF EXISTS maintenance_requests_cost_allocation_check;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS cost_allocation;
ALTER TABLE maintenance.maintenance_requests DROP CONSTRAINT IF EXISTS maintenance_requests_location_type_check;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS location_type;
ALTER TABLE maintenance.maintenance_requests DROP CONSTRAINT IF EXISTS fk_maintenance_requests_unit;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS unit_id;

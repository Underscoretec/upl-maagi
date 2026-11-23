-- Migration: Multi-Unit Property Model
-- Purpose: Add support for multi-unit properties (buildings, condos) and improved owner identification
-- Date: 2025-12-23

-- +goose Up

-- ============================================================================
-- PART 1: Unit Types and Status Enums
-- ============================================================================

-- Create unit_type enum
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'unit_type' AND typnamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'property')) THEN
        CREATE TYPE property.unit_type AS ENUM (
            'apartment',
            'studio',
            'penthouse',
            'loft',
            'duplex',
            'retail',
            'office',
            'warehouse',
            'parking',
            'storage',
            'commercial'
        );
    END IF;
END $$;
-- +goose StatementEnd

-- Create unit_status enum
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'unit_status' AND typnamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'property')) THEN
        CREATE TYPE property.unit_status AS ENUM (
            'available',
            'rented',
            'owner_occupied',
            'maintenance',
            'renovation',
            'reserved',
            'inactive'
        );
    END IF;
END $$;
-- +goose StatementEnd

-- Create ownership_model enum
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'ownership_model' AND typnamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'property')) THEN
        CREATE TYPE property.ownership_model AS ENUM (
            'single_owner',
            'co_ownership',
            'unit_ownership'
        );
    END IF;
END $$;
-- +goose StatementEnd

-- ============================================================================
-- PART 2: Units Table
-- ============================================================================

CREATE TABLE IF NOT EXISTS property.units (
    -- Core fields (matching Entity pattern)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 0,

    -- Relationship to property
    property_id UUID NOT NULL,

    -- Unit identification
    unit_number VARCHAR(50) NOT NULL,
    unit_type VARCHAR(50) NOT NULL DEFAULT 'apartment',

    -- Physical characteristics
    floor_number INTEGER,
    total_area DECIMAL(10, 2),
    bedrooms INTEGER DEFAULT 0,
    bathrooms INTEGER DEFAULT 0,

    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'available',

    -- For condo unit-level ownership (optional)
    owner_id UUID,

    -- Additional details
    furnishing VARCHAR(50) DEFAULT 'unfurnished',
    market_rent JSONB,
    features JSONB DEFAULT '{}',
    description TEXT,

    -- Audit
    created_by UUID NOT NULL,
    updated_by UUID,

    -- Constraints
    CONSTRAINT fk_units_property FOREIGN KEY (property_id)
        REFERENCES property.properties(id) ON DELETE CASCADE,
    CONSTRAINT fk_units_tenant FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_units_owner FOREIGN KEY (owner_id)
        REFERENCES owner.owners(id) ON DELETE SET NULL,
    CONSTRAINT uq_units_property_number UNIQUE (property_id, unit_number)
);

-- Indexes for units table
CREATE INDEX IF NOT EXISTS idx_units_tenant_id ON property.units(tenant_id);
CREATE INDEX IF NOT EXISTS idx_units_property_id ON property.units(property_id);
CREATE INDEX IF NOT EXISTS idx_units_status ON property.units(status);
CREATE INDEX IF NOT EXISTS idx_units_owner_id ON property.units(owner_id) WHERE owner_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_units_unit_type ON property.units(unit_type);

-- Comments
COMMENT ON TABLE property.units IS 'Individual rentable units within multi-unit properties';
COMMENT ON COLUMN property.units.unit_number IS 'Unique identifier within property (e.g., A1, 101, G-A)';
COMMENT ON COLUMN property.units.owner_id IS 'For condos where each unit has a different owner';
COMMENT ON COLUMN property.units.market_rent IS 'Expected market rent for this unit (Money type as JSONB)';

-- ============================================================================
-- PART 3: Property Table Updates
-- ============================================================================

-- Add multi-unit support columns to properties
ALTER TABLE property.properties
    ADD COLUMN IF NOT EXISTS is_multi_unit BOOLEAN DEFAULT false;

ALTER TABLE property.properties
    ADD COLUMN IF NOT EXISTS total_units INTEGER;

ALTER TABLE property.properties
    ADD COLUMN IF NOT EXISTS ownership_model VARCHAR(50) DEFAULT 'single_owner';

-- Add check constraint for ownership_model
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'properties_ownership_model_check'
    ) THEN
        ALTER TABLE property.properties
            ADD CONSTRAINT properties_ownership_model_check
            CHECK (ownership_model IN ('single_owner', 'co_ownership', 'unit_ownership'));
    END IF;
END $$;
-- +goose StatementEnd

-- Comments
COMMENT ON COLUMN property.properties.is_multi_unit IS 'True for buildings with multiple rentable units';
COMMENT ON COLUMN property.properties.total_units IS 'Total number of units in multi-unit property';
COMMENT ON COLUMN property.properties.ownership_model IS 'single_owner (default), co_ownership (shared), unit_ownership (condo)';

-- ============================================================================
-- PART 4: Lease Table Updates
-- ============================================================================

-- Add unit_id to leases (nullable for single-unit properties)
ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS unit_id UUID;

-- Add foreign key constraint
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_leases_unit'
    ) THEN
        ALTER TABLE rental.leases
            ADD CONSTRAINT fk_leases_unit
            FOREIGN KEY (unit_id) REFERENCES property.units(id) ON DELETE SET NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- Index for unit lookups
CREATE INDEX IF NOT EXISTS idx_leases_unit_id ON rental.leases(unit_id) WHERE unit_id IS NOT NULL;

-- Comment
COMMENT ON COLUMN rental.leases.unit_id IS 'Reference to specific unit for multi-unit properties (null for single-unit)';

-- ============================================================================
-- PART 5: Owner Table Updates (Email Tracking)
-- ============================================================================

-- Add original_email tracking
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS original_email VARCHAR(255);

-- Add synthetic email flag
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS email_is_synthetic BOOLEAN DEFAULT false;

-- Comments
COMMENT ON COLUMN owner.owners.original_email IS 'Original email before deduplication (for shared contact emails)';
COMMENT ON COLUMN owner.owners.email_is_synthetic IS 'True if email was auto-generated (missing email or deduplicated)';

-- Index for original email lookups
CREATE INDEX IF NOT EXISTS idx_owners_original_email ON owner.owners(original_email) WHERE original_email IS NOT NULL;

-- ============================================================================
-- PART 6: Import Jobs Type Update
-- ============================================================================

-- Add new values to the bulk_import_job_type enum for multi-unit support
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'properties_with_units_import' AND enumtypid = 'rental.bulk_import_job_type'::regtype) THEN
        ALTER TYPE rental.bulk_import_job_type ADD VALUE 'properties_with_units_import';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'leases_with_units_import' AND enumtypid = 'rental.bulk_import_job_type'::regtype) THEN
        ALTER TYPE rental.bulk_import_job_type ADD VALUE 'leases_with_units_import';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down

-- Note: PostgreSQL enum values cannot be removed without recreating the type.
-- The added enum values (properties_with_units_import, leases_with_units_import)
-- will remain in the enum type after rollback. This is safe as they won't be used.

-- Remove owner email tracking columns
ALTER TABLE owner.owners DROP COLUMN IF EXISTS email_is_synthetic;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS original_email;
DROP INDEX IF EXISTS owner.idx_owners_original_email;

-- Remove lease unit reference
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_unit;
DROP INDEX IF EXISTS rental.idx_leases_unit_id;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS unit_id;

-- Remove property multi-unit columns
ALTER TABLE property.properties DROP CONSTRAINT IF EXISTS properties_ownership_model_check;
ALTER TABLE property.properties DROP COLUMN IF EXISTS ownership_model;
ALTER TABLE property.properties DROP COLUMN IF EXISTS total_units;
ALTER TABLE property.properties DROP COLUMN IF EXISTS is_multi_unit;

-- Drop units table
DROP TABLE IF EXISTS property.units;

-- Drop enums
DROP TYPE IF EXISTS property.ownership_model;
DROP TYPE IF EXISTS property.unit_status;
DROP TYPE IF EXISTS property.unit_type;

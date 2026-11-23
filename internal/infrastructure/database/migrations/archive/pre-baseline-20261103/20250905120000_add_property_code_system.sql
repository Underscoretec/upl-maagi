-- +goose Up
-- Add Property Code System to Properties Table
-- Migration: 20250905120000_add_property_code_system.sql

-- Add property code columns
ALTER TABLE property.properties 
ADD COLUMN property_code VARCHAR(15) UNIQUE,
ADD COLUMN property_code_version INTEGER DEFAULT 2 NOT NULL;

-- Add comments for documentation
COMMENT ON COLUMN property.properties.property_code IS 'Human-friendly property identification code (e.g., ABC12-XY345-K)';
COMMENT ON COLUMN property.properties.property_code_version IS 'Version of the property code format (1=legacy ABC-1X2Z, 2=enhanced ABC12-XY345-K)';

-- Create optimized indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_property_code_unique 
ON property.properties (property_code) 
WHERE property_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_property_code_prefix 
ON property.properties (LEFT(property_code, 5)) 
WHERE property_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_property_code_version 
ON property.properties (property_code_version);

CREATE INDEX IF NOT EXISTS idx_property_tenant_code 
ON property.properties (tenant_id, property_code) 
WHERE property_code IS NOT NULL;

-- Add property code to leases table for tracking
ALTER TABLE rental.leases 
ADD COLUMN property_code VARCHAR(15);

CREATE INDEX IF NOT EXISTS idx_lease_property_code 
ON rental.leases (property_code) 
WHERE property_code IS NOT NULL;

COMMENT ON COLUMN rental.leases.property_code IS 'Cached property code for performance and audit trail';

-- Create property code audit table for tracking operations
CREATE TABLE IF NOT EXISTS property.property_code_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID,
    property_code VARCHAR(15) NOT NULL,
    operation_type VARCHAR(20) NOT NULL,
    code_version INTEGER NOT NULL,
    is_valid BOOLEAN,
    collision_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID
);

-- Create indexes for audit table
CREATE INDEX IF NOT EXISTS idx_audit_tenant_id ON property.property_code_audit (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_property_code ON property.property_code_audit (property_code);
CREATE INDEX IF NOT EXISTS idx_audit_operation ON property.property_code_audit (operation_type);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON property.property_code_audit (created_at);

-- Add basic constraints
ALTER TABLE property.properties
ADD CONSTRAINT chk_property_code_format CHECK (
    property_code IS NULL OR (
        (property_code_version = 1 AND LENGTH(property_code) = 8 AND property_code ~ '^[A-Z0-9]{3}-[A-Z0-9]{4}$') OR
        (property_code_version = 2 AND LENGTH(property_code) = 13 AND property_code ~ '^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{1}$')
    )
);

ALTER TABLE property.properties
ADD CONSTRAINT chk_property_code_version CHECK (
    property_code_version IN (1, 2)
);

-- +goose Down
-- Remove Property Code System

-- Drop audit table and indexes
DROP INDEX IF EXISTS property.idx_audit_created_at;
DROP INDEX IF EXISTS property.idx_audit_operation;
DROP INDEX IF EXISTS property.idx_audit_property_code;
DROP INDEX IF EXISTS property.idx_audit_tenant_id;
DROP TABLE IF EXISTS property.property_code_audit;

-- Remove lease table column and index
DROP INDEX IF EXISTS property.idx_lease_property_code;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS property_code;

-- Remove property table constraints
ALTER TABLE property.properties DROP CONSTRAINT IF EXISTS chk_property_code_version;
ALTER TABLE property.properties DROP CONSTRAINT IF EXISTS chk_property_code_format;

-- Remove property table indexes
DROP INDEX IF EXISTS property.idx_property_tenant_code;
DROP INDEX IF EXISTS property.idx_property_code_version;
DROP INDEX IF EXISTS property.idx_property_code_prefix;
DROP INDEX IF EXISTS property.idx_property_code_unique;

-- Remove property table columns
ALTER TABLE property.properties DROP COLUMN IF EXISTS property_code_version;
ALTER TABLE property.properties DROP COLUMN IF EXISTS property_code;
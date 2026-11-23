-- +goose Up
-- +goose StatementBegin
-- Migration: Cleanup maintenance_requests table after manual application
-- Purpose: Handle remaining column mappings and constraints
-- Date: 2025-09-12

-- Check if the main columns we need exist, if not add them
DO $$
BEGIN
    -- Add requestor_type if missing
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'requestor_type') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN requestor_type VARCHAR NOT NULL DEFAULT 'tenant';
    END IF;
    
    -- Add priority if missing  
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'priority') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN priority VARCHAR NOT NULL DEFAULT 'medium';
    END IF;
END $$;

-- Add indexes if they don't exist
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requestor_type ON maintenance.maintenance_requests(requestor_type);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_priority ON maintenance.maintenance_requests(priority);

-- Add basic comments
COMMENT ON COLUMN maintenance.maintenance_requests.requestor_type IS 'Type of requestor: tenant, owner, property_manager, agent, system, contractor';
COMMENT ON COLUMN maintenance.maintenance_requests.priority IS 'Priority level: low, medium, high, urgent, emergency';
-- +goose StatementEnd
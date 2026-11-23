-- +goose Up
-- +goose StatementBegin
-- Migration: Fix maintenance_request name column mapping
-- Purpose: Add missing 'name' column that GORM expects from embedded RequestorContactInfo struct
-- Date: 2025-09-12

-- Add the 'name' column that GORM is looking for
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'name') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN name CHARACTER VARYING;
    END IF;
END $$;

-- Populate the new column with data from existing contact_info_name (if it exists)
-- This handles upgrades from older schemas that had embedded struct columns
DO $$
BEGIN
    -- Only attempt data migration if the old contact_info_name column exists
    IF EXISTS (SELECT 1 FROM information_schema.columns 
               WHERE table_schema = 'maintenance' 
               AND table_name = 'maintenance_requests' 
               AND column_name = 'contact_info_name') THEN
        
        UPDATE maintenance.maintenance_requests 
        SET name = contact_info_name 
        WHERE contact_info_name IS NOT NULL AND name IS NULL;
        
    END IF;
END $$;

-- Add index for performance
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_name 
ON maintenance.maintenance_requests(name);

-- Add comment for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.name IS 'Requestor name (mapped from embedded ContactInfo struct)';
-- +goose StatementEnd
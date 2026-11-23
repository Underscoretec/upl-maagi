-- +goose Up
-- +goose StatementBegin
-- Migration: Fix remaining embedded ContactInfo fields for maintenance requests
-- Purpose: Add missing embedded struct fields that GORM expects
-- Date: 2025-09-12

-- Add all missing embedded struct fields that GORM is looking for
DO $$
BEGIN
    -- Add email field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'email') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN email CHARACTER VARYING;
    END IF;
    
    -- Add phone field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'phone') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN phone CHARACTER VARYING;
    END IF;
    
    -- Add alternate_phone field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'alternate_phone') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN alternate_phone CHARACTER VARYING;
    END IF;
    
    -- Add preferred_contact field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'preferred_contact') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN preferred_contact CHARACTER VARYING DEFAULT 'email';
    END IF;
    
    -- Add available_from field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'available_from') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN available_from CHARACTER VARYING;
    END IF;
    
    -- Add available_to field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'available_to') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN available_to CHARACTER VARYING;
    END IF;
END $$;

-- Populate the new columns with data from existing contact_info_* columns (if they exist)
-- This handles upgrades from older schemas that had embedded struct columns
DO $$
BEGIN
    -- Only attempt data migration if the old contact_info_* columns exist
    IF EXISTS (SELECT 1 FROM information_schema.columns 
               WHERE table_schema = 'maintenance' 
               AND table_name = 'maintenance_requests' 
               AND column_name = 'contact_info_email') THEN
        
        UPDATE maintenance.maintenance_requests 
        SET 
            email = contact_info_email,
            phone = contact_info_phone,
            alternate_phone = contact_info_alternate_phone,
            preferred_contact = COALESCE(contact_info_preferred_contact, 'email'),
            available_from = contact_info_available_from,
            available_to = contact_info_available_to
        WHERE email IS NULL;
        
    END IF;
END $$;

-- Add indexes for performance on commonly queried fields
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_email 
ON maintenance.maintenance_requests(email);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_phone 
ON maintenance.maintenance_requests(phone);

-- Add comments for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.email IS 'Requestor email (mapped from embedded ContactInfo struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.phone IS 'Requestor phone (mapped from embedded ContactInfo struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.alternate_phone IS 'Requestor alternate phone (mapped from embedded ContactInfo struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.preferred_contact IS 'Preferred contact method (mapped from embedded ContactInfo struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.available_from IS 'Available from time (mapped from embedded ContactInfo struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.available_to IS 'Available to time (mapped from embedded ContactInfo struct)';
-- +goose StatementEnd
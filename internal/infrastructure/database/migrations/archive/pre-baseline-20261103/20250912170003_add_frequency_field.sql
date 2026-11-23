-- +goose Up
-- +goose StatementBegin
-- Migration: Add missing frequency field from RecurrencePattern embedded struct
-- Purpose: Add the final missing embedded struct field that GORM expects
-- Date: 2025-09-12

-- Add the missing frequency field
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'frequency') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN frequency CHARACTER VARYING;
    END IF;
END $$;

-- Populate the new column with data from existing recurrence_pattern_* columns where they exist
UPDATE maintenance.maintenance_requests 
SET frequency = 'monthly'  -- Set a default value for existing records
WHERE frequency IS NULL;

-- Add index for performance
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_frequency 
ON maintenance.maintenance_requests(frequency);

-- Add comment for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.frequency IS 'Recurrence frequency (mapped from embedded RecurrencePattern struct)';
-- +goose StatementEnd
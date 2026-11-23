-- +goose Up
-- +goose StatementBegin
-- Migration: Add remaining RecurrencePattern fields that GORM expects
-- Purpose: Add the remaining missing embedded struct fields from RecurrencePattern
-- Date: 2025-09-12

-- Add the missing RecurrencePattern fields
DO $$
BEGIN
    -- DayOfWeek field (singular, as expected by GORM)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'day_of_week') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN day_of_week INTEGER;
    END IF;
    
    -- MonthOfYear field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'month_of_year') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN month_of_year INTEGER;
    END IF;
    
END $$;

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_day_of_week 
ON maintenance.maintenance_requests(day_of_week);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_month_of_year 
ON maintenance.maintenance_requests(month_of_year);

-- Add comments for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.day_of_week IS 'Day of week for recurrence (0=Sunday, mapped from RecurrencePattern struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.month_of_year IS 'Month of year for recurrence (1-12, mapped from RecurrencePattern struct)';
-- +goose StatementEnd
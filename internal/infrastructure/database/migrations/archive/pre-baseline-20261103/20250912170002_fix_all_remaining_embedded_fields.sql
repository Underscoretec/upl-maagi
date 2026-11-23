-- +goose Up
-- +goose StatementBegin
-- Migration: Fix ALL remaining embedded struct fields for maintenance requests
-- Purpose: Add all missing embedded struct fields that GORM expects from TimeSlot, InitialAssessment, RecurrencePattern, and WarrantyDetails
-- Date: 2025-09-12

-- Add all missing embedded struct fields that GORM is looking for
DO $$
BEGIN
    -- TimeSlot embedded fields (from PreferredTimeSlot field)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'start_time') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN start_time CHARACTER VARYING;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'end_time') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN end_time CHARACTER VARYING;
    END IF;
    
    -- InitialAssessment embedded fields  
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'assessed_by') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN assessed_by UUID;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'assessed_at') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN assessed_at TIMESTAMP WITH TIME ZONE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'severity') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN severity CHARACTER VARYING;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'urgency_level') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN urgency_level CHARACTER VARYING;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'estimated_duration') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN estimated_duration DOUBLE PRECISION;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'required_skills') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN required_skills JSONB DEFAULT '[]';
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'safety_considerations') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN safety_considerations TEXT;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'notes') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN notes TEXT;
    END IF;
    
    -- RecurrencePattern embedded fields
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'type') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN type CHARACTER VARYING;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'interval') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN interval INTEGER;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'days_of_week') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN days_of_week JSONB DEFAULT '[]';
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'day_of_month') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN day_of_month INTEGER;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'end_date') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN end_date TIMESTAMP WITH TIME ZONE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'max_occurrences') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN max_occurrences INTEGER;
    END IF;
    
    -- WarrantyDetails embedded fields
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'original_work_date') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN original_work_date TIMESTAMP WITH TIME ZONE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'warranty_period') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN warranty_period INTEGER;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'warranty_expiry') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN warranty_expiry TIMESTAMP WITH TIME ZONE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'contractor_id') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN contractor_id UUID;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'warranty_type') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN warranty_type CHARACTER VARYING;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'claim_reason') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN claim_reason TEXT;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'is_valid_claim') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN is_valid_claim BOOLEAN;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'claim_reviewed_by') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN claim_reviewed_by UUID;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'claim_reviewed_at') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN claim_reviewed_at TIMESTAMP WITH TIME ZONE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'maintenance' 
                   AND table_name = 'maintenance_requests' 
                   AND column_name = 'claim_notes') THEN
        ALTER TABLE maintenance.maintenance_requests 
        ADD COLUMN claim_notes TEXT;
    END IF;
    
END $$;

-- Populate the new columns with data from existing prefixed columns (if they exist)
-- This handles upgrades from older schemas that had embedded struct columns
DO $$
BEGIN
    -- Only attempt data migration if the old embedded struct columns exist
    -- Check for one representative column from each embedded struct type
    IF EXISTS (SELECT 1 FROM information_schema.columns 
               WHERE table_schema = 'maintenance' 
               AND table_name = 'maintenance_requests' 
               AND column_name = 'preferred_time_slot_start_time') THEN
        
        UPDATE maintenance.maintenance_requests 
        SET 
            start_time = preferred_time_slot_start_time,
            end_time = preferred_time_slot_end_time,
            assessed_by = initial_assessment_assessed_by,
            assessed_at = initial_assessment_assessed_at,
            severity = initial_assessment_severity,
            urgency_level = initial_assessment_urgency_level,
            estimated_duration = initial_assessment_estimated_duration,
            required_skills = initial_assessment_required_skills,
            safety_considerations = initial_assessment_safety_considerations,
            notes = initial_assessment_notes,
            type = recurrence_pattern_type,
            interval = recurrence_pattern_interval,
            days_of_week = recurrence_pattern_days_of_week,
            day_of_month = recurrence_pattern_day_of_month,
            end_date = recurrence_pattern_end_date,
            max_occurrences = recurrence_pattern_max_occurrences,
            original_work_date = warranty_details_original_work_date,
            warranty_period = warranty_details_warranty_period,
            warranty_expiry = warranty_details_warranty_expiry,
            contractor_id = warranty_details_contractor_id,
            warranty_type = warranty_details_warranty_type,
            claim_reason = warranty_details_claim_reason,
            is_valid_claim = warranty_details_is_valid_claim,
            claim_reviewed_by = warranty_details_claim_reviewed_by,
            claim_reviewed_at = warranty_details_claim_reviewed_at,
            claim_notes = warranty_details_claim_notes
        WHERE start_time IS NULL;
        
    END IF;
END $$;

-- Add indexes for performance on commonly queried fields
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_severity 
ON maintenance.maintenance_requests(severity);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_urgency_level 
ON maintenance.maintenance_requests(urgency_level);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_assessed_by 
ON maintenance.maintenance_requests(assessed_by);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_contractor_id 
ON maintenance.maintenance_requests(contractor_id);

-- Add comments for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.start_time IS 'Preferred time slot start time (mapped from embedded TimeSlot struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.end_time IS 'Preferred time slot end time (mapped from embedded TimeSlot struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.severity IS 'Assessment severity (mapped from embedded InitialAssessment struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.urgency_level IS 'Assessment urgency level (mapped from embedded InitialAssessment struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.type IS 'Recurrence pattern type (mapped from embedded RecurrencePattern struct)';
COMMENT ON COLUMN maintenance.maintenance_requests.warranty_type IS 'Warranty type (mapped from embedded WarrantyDetails struct)';
-- +goose StatementEnd
-- +goose Up
-- +goose StatementBegin

-- Add missing columns to contractors table that are expected by the Go model
-- This migration aligns the database schema with the domain model

-- Business type (required by the domain model)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS business_type VARCHAR(50) DEFAULT 'individual';

-- Update existing business_type to not null after setting defaults
UPDATE maintenance.contractors SET business_type = 'individual' WHERE business_type IS NULL;

-- Emergency rate (JSONB for Money type)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS emergency_rate JSONB;

-- Preferred vendor flag
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS preferred_vendor BOOLEAN DEFAULT FALSE;

-- Preferred contact method
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS preferred_contact_method VARCHAR(20) DEFAULT 'email';

-- Contract dates
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS contract_start_date TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS contract_end_date TIMESTAMP WITH TIME ZONE;

-- Internal notes (rename notes to internal_notes if needed or add new column)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS internal_notes TEXT;

-- Copy data from notes to internal_notes if notes exists and internal_notes is empty
UPDATE maintenance.contractors
SET internal_notes = notes
WHERE internal_notes IS NULL AND notes IS NOT NULL;

-- Documents field (JSONB)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS documents JSONB DEFAULT '[]';

-- Total jobs completed (renamed from completed_jobs in some places)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS total_jobs_completed INTEGER DEFAULT 0;

-- Copy completed_jobs to total_jobs_completed
UPDATE maintenance.contractors
SET total_jobs_completed = completed_jobs
WHERE total_jobs_completed = 0 AND completed_jobs IS NOT NULL AND completed_jobs > 0;

-- Performance tracking fields
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS average_response_time DECIMAL(10, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS on_time_completion DECIMAL(5, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS last_job_date TIMESTAMP WITH TIME ZONE;

-- Notification preferences (embedded struct stored as JSONB)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS notification_preferences JSONB DEFAULT '{}';

-- Emergency contact (embedded struct stored as JSONB)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS emergency_contact JSONB DEFAULT '{}';

-- ContractorAddress embedded fields (if using embedded instead of JSONB)
-- These match the embedded struct field names with gorm prefixes
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_street VARCHAR(255);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_city VARCHAR(100);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_state VARCHAR(100);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_zip_code VARCHAR(20);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_country VARCHAR(100) DEFAULT 'Senegal';

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_latitude DECIMAL(10, 8);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS address_longitude DECIMAL(11, 8);

-- ContractorInsurance embedded fields
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_has_insurance BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_provider VARCHAR(255);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_policy_number VARCHAR(100);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_coverage_amount JSONB;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_expiry_date TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_liability_insurance BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS insurance_info_workers_comp BOOLEAN DEFAULT FALSE;

-- ContractorAvailability embedded fields
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_is_active BOOLEAN DEFAULT TRUE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_emergency_available BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_max_concurrent_jobs INTEGER DEFAULT 5;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_current_workload INTEGER DEFAULT 0;

-- WorkingHours embedded fields (within availability)
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_monday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_monday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_tuesday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_tuesday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_wednesday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_wednesday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_thursday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_thursday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_friday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_friday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_saturday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_saturday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_sunday_start VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_sunday_end VARCHAR(5);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS availability_working_hours_time_zone VARCHAR(50) DEFAULT 'Africa/Dakar';

-- ContractorRating embedded fields
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_average_rating DECIMAL(3, 2) DEFAULT 0;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_total_reviews INTEGER DEFAULT 0;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_quality_score DECIMAL(3, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_timeliness_score DECIMAL(3, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_communication_score DECIMAL(3, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_value_score DECIMAL(3, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS rating_last_reviewed_at TIMESTAMP WITH TIME ZONE;

-- PaymentTerms embedded fields
ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_net_days INTEGER DEFAULT 30;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_accepts_credit_card BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_accepts_check BOOLEAN DEFAULT TRUE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_accepts_wire BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_early_payment_discount DECIMAL(5, 2);

ALTER TABLE maintenance.contractors
ADD COLUMN IF NOT EXISTS payment_terms_notes TEXT;

-- Add status check constraint update for 'pending' status
ALTER TABLE maintenance.contractors
DROP CONSTRAINT IF EXISTS contractors_status_check;

ALTER TABLE maintenance.contractors
ADD CONSTRAINT contractors_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'blacklisted', 'pending'));

-- Create indexes for commonly queried fields
CREATE INDEX IF NOT EXISTS idx_contractors_business_type ON maintenance.contractors(business_type);
CREATE INDEX IF NOT EXISTS idx_contractors_preferred_vendor ON maintenance.contractors(preferred_vendor) WHERE preferred_vendor = TRUE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove added columns (in reverse order)
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_notes;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_early_payment_discount;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_accepts_wire;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_accepts_check;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_accepts_credit_card;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS payment_terms_net_days;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_last_reviewed_at;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_value_score;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_communication_score;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_timeliness_score;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_quality_score;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_total_reviews;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS rating_average_rating;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_time_zone;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_sunday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_sunday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_saturday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_saturday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_friday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_friday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_thursday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_thursday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_wednesday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_wednesday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_tuesday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_tuesday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_monday_end;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_working_hours_monday_start;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_current_workload;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_max_concurrent_jobs;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_emergency_available;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS availability_is_active;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_workers_comp;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_liability_insurance;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_expiry_date;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_coverage_amount;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_policy_number;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_provider;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS insurance_info_has_insurance;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_longitude;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_latitude;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_country;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_zip_code;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_state;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_city;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS address_street;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS emergency_contact;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS notification_preferences;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS last_job_date;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS on_time_completion;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS average_response_time;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS total_jobs_completed;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS documents;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS internal_notes;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS contract_end_date;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS contract_start_date;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS preferred_contact_method;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS preferred_vendor;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS emergency_rate;
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS business_type;

-- Revert status constraint
ALTER TABLE maintenance.contractors DROP CONSTRAINT IF EXISTS contractors_status_check;
ALTER TABLE maintenance.contractors ADD CONSTRAINT contractors_status_check CHECK (status IN ('active', 'inactive', 'suspended', 'blacklisted'));

-- Drop indexes
DROP INDEX IF EXISTS maintenance.idx_contractors_business_type;
DROP INDEX IF EXISTS maintenance.idx_contractors_preferred_vendor;

-- +goose StatementEnd

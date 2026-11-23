-- Migration: Fix maintenance module column mismatches
-- Purpose: Add missing columns and fix naming inconsistencies to match domain entities
-- Date: 2025-11-03
-- Module: Maintenance Management

-- +goose Up
-- +goose StatementBegin

-- ============================================================================
-- MAINTENANCE REQUESTS TABLE FIXES
-- ============================================================================

-- Add requested_at column (critical - causing current error)
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS requested_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP;

-- Populate requested_at from created_at for existing records
UPDATE maintenance.maintenance_requests
SET requested_at = created_at
WHERE requested_at IS NULL;

-- Make requested_at NOT NULL after populating
ALTER TABLE maintenance.maintenance_requests
ALTER COLUMN requested_at SET NOT NULL;

-- Add requestor_type column (missing enum field)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'requestor_type_enum') THEN
        CREATE TYPE requestor_type_enum AS ENUM (
            'tenant',
            'owner',
            'property_manager',
            'agent',
            'system',
            'contractor'
        );
    END IF;
END $$;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS requestor_type requestor_type_enum;

-- Set default requestor_type based on existing data patterns
UPDATE maintenance.maintenance_requests
SET requestor_type = 'tenant'::requestor_type_enum
WHERE requestor_type IS NULL;

-- Add scheduling columns
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS preferred_date TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS preferred_time_slot_start_time VARCHAR(5);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS preferred_time_slot_end_time VARCHAR(5);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS urgent_by TIMESTAMP WITH TIME ZONE;

-- Add contact info embedded fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_name VARCHAR(255);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_email VARCHAR(255);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_phone VARCHAR(50);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_alternate_phone VARCHAR(50);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_preferred_contact VARCHAR(20) DEFAULT 'email';

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_available_from VARCHAR(5);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS contact_info_available_to VARCHAR(5);

-- Add initial assessment embedded fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_assessed_by UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_assessed_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_severity VARCHAR(20);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_urgency_level VARCHAR(20);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_estimated_duration FLOAT;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_required_skills JSONB DEFAULT '[]';

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_safety_considerations TEXT;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS initial_assessment_notes TEXT;

-- Add approval fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS estimated_cost JSONB;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS approval_required BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS approved_by UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS approved_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS rejection_reason TEXT;

-- Add assignment fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS assigned_to UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS assigned_by UUID;

-- Add work order generation fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS work_order_id UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS work_order_created_at TIMESTAMP WITH TIME ZONE;

-- Add completion fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS completion_notes TEXT;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS actual_cost JSONB;

-- Add satisfaction fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS satisfaction_rating INTEGER CHECK (satisfaction_rating >= 1 AND satisfaction_rating <= 5);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS customer_feedback TEXT;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS feedback_date TIMESTAMP WITH TIME ZONE;

-- Add images and documents
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS before_images JSONB DEFAULT '[]';

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS after_images JSONB DEFAULT '[]';

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS document_urls JSONB DEFAULT '[]';

-- Add communication log
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS communication_log JSONB DEFAULT '[]';

-- Add recurring request fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS is_recurring BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_frequency VARCHAR(20);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_interval INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_day_of_week INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_day_of_month INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_month_of_year INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_end_date TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS recurrence_pattern_max_occurrences INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS parent_request_id UUID;

-- Add warranty claim fields
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS is_warranty_claim BOOLEAN DEFAULT FALSE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS original_work_order_id UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_original_work_date TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_warranty_period INTEGER;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_warranty_expiry TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_contractor_id UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_warranty_type VARCHAR(50);

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_claim_reason TEXT;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_is_valid_claim BOOLEAN;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_claim_reviewed_by UUID;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_claim_reviewed_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS warranty_details_claim_notes TEXT;

-- Rename columns to match domain entity naming
-- Note: reported_by maps to requestor_id, location_details maps to location

-- ============================================================================
-- CREATE INDEXES FOR NEW COLUMNS
-- ============================================================================

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requested_at
ON maintenance.maintenance_requests(requested_at);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requestor_type
ON maintenance.maintenance_requests(requestor_type);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_assigned_to
ON maintenance.maintenance_requests(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_approved_by
ON maintenance.maintenance_requests(approved_by) WHERE approved_by IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_work_order_id
ON maintenance.maintenance_requests(work_order_id) WHERE work_order_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_parent_request_id
ON maintenance.maintenance_requests(parent_request_id) WHERE parent_request_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_original_work_order_id
ON maintenance.maintenance_requests(original_work_order_id) WHERE original_work_order_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_is_recurring
ON maintenance.maintenance_requests(is_recurring) WHERE is_recurring = TRUE;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_is_warranty_claim
ON maintenance.maintenance_requests(is_warranty_claim) WHERE is_warranty_claim = TRUE;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_completed_at
ON maintenance.maintenance_requests(completed_at) WHERE completed_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_urgent_by
ON maintenance.maintenance_requests(urgent_by) WHERE urgent_by IS NOT NULL;

-- ============================================================================
-- ADD COMMENTS FOR DOCUMENTATION
-- ============================================================================

COMMENT ON COLUMN maintenance.maintenance_requests.requested_at IS
'Timestamp when maintenance was requested - primary timestamp for request tracking';

COMMENT ON COLUMN maintenance.maintenance_requests.requestor_type IS
'Type of person making the request (tenant, owner, property_manager, agent, system, contractor)';

COMMENT ON COLUMN maintenance.maintenance_requests.estimated_cost IS
'Estimated cost in Money format (JSON: {amount: number, currency: string})';

COMMENT ON COLUMN maintenance.maintenance_requests.actual_cost IS
'Actual cost in Money format (JSON: {amount: number, currency: string})';

COMMENT ON COLUMN maintenance.maintenance_requests.communication_log IS
'Array of communication entries tracking all interactions related to this request';

COMMENT ON COLUMN maintenance.maintenance_requests.before_images IS
'Array of image URLs showing the issue before repair';

COMMENT ON COLUMN maintenance.maintenance_requests.after_images IS
'Array of image URLs showing the completed repair';

COMMENT ON COLUMN maintenance.maintenance_requests.document_urls IS
'Array of document URLs (invoices, receipts, warranties, etc.)';

COMMENT ON COLUMN maintenance.maintenance_requests.is_recurring IS
'Flag indicating if this is a recurring maintenance request';

COMMENT ON COLUMN maintenance.maintenance_requests.is_warranty_claim IS
'Flag indicating if this request is a warranty claim against previous work';

-- ============================================================================
-- WORK ORDERS TABLE FIXES
-- ============================================================================

-- Add missing columns to work_orders if they don't match domain entity
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS maintenance_request_id UUID;

-- Update foreign key reference name
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'maintenance'
        AND table_name = 'work_orders'
        AND column_name = 'request_id'
    ) THEN
        -- Copy data from old column to new column
        UPDATE maintenance.work_orders
        SET maintenance_request_id = request_id
        WHERE maintenance_request_id IS NULL AND request_id IS NOT NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_work_orders_maintenance_request_id
ON maintenance.work_orders(maintenance_request_id) WHERE maintenance_request_id IS NOT NULL;

COMMENT ON COLUMN maintenance.work_orders.maintenance_request_id IS
'Reference to the maintenance request that generated this work order';

-- ============================================================================
-- CONTRACTORS TABLE FIXES
-- ============================================================================

-- The contractors table structure is mostly correct, just ensure indexes exist
CREATE INDEX IF NOT EXISTS idx_contractors_email
ON maintenance.contractors(email);

CREATE INDEX IF NOT EXISTS idx_contractors_specialties
ON maintenance.contractors USING gin(specialties);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove added columns in reverse order
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_claim_notes;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_claim_reviewed_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_claim_reviewed_by;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_is_valid_claim;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_claim_reason;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_warranty_type;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_contractor_id;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_warranty_expiry;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_warranty_period;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS warranty_details_original_work_date;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS original_work_order_id;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS is_warranty_claim;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS parent_request_id;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_max_occurrences;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_end_date;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_month_of_year;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_day_of_month;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_day_of_week;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_interval;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS recurrence_pattern_frequency;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS is_recurring;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS communication_log;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS document_urls;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS after_images;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS before_images;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS feedback_date;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS customer_feedback;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS satisfaction_rating;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS actual_cost;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS completion_notes;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS completed_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS work_order_created_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS work_order_id;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS assigned_by;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS assigned_to;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS rejection_reason;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS approved_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS approved_by;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS approval_required;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS estimated_cost;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_notes;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_safety_considerations;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_required_skills;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_estimated_duration;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_urgency_level;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_severity;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_assessed_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS initial_assessment_assessed_by;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_available_to;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_available_from;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_preferred_contact;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_alternate_phone;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_phone;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_email;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS contact_info_name;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS urgent_by;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS preferred_time_slot_end_time;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS preferred_time_slot_start_time;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS preferred_date;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS requestor_type;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS requested_at;

-- Drop enum type
DROP TYPE IF EXISTS requestor_type_enum;

-- Drop indexes
DROP INDEX IF EXISTS idx_maintenance_requests_urgent_by;
DROP INDEX IF EXISTS idx_maintenance_requests_completed_at;
DROP INDEX IF EXISTS idx_maintenance_requests_is_warranty_claim;
DROP INDEX IF EXISTS idx_maintenance_requests_is_recurring;
DROP INDEX IF EXISTS idx_maintenance_requests_original_work_order_id;
DROP INDEX IF EXISTS idx_maintenance_requests_parent_request_id;
DROP INDEX IF EXISTS idx_maintenance_requests_work_order_id;
DROP INDEX IF EXISTS idx_maintenance_requests_approved_by;
DROP INDEX IF EXISTS idx_maintenance_requests_assigned_to;
DROP INDEX IF EXISTS idx_maintenance_requests_requestor_type;
DROP INDEX IF EXISTS idx_maintenance_requests_requested_at;

-- +goose StatementEnd

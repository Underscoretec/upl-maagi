-- Migration: Add missing columns to work_orders table
-- Purpose: Align database schema with WorkOrder domain model for KPI tracking
-- Date: 2025-11-06
-- Related: Maintenance KPI tracking implementation

-- +goose Up
-- Add work order type column
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS type VARCHAR(50) NOT NULL DEFAULT 'reactive';

-- Add comment for type column
COMMENT ON COLUMN maintenance.work_orders.type IS 'Type of work order: reactive, preventive, emergency, inspection, upgrade';

-- Add check constraint for type (will fail silently if already exists)
ALTER TABLE maintenance.work_orders
DROP CONSTRAINT IF EXISTS work_orders_type_check;

ALTER TABLE maintenance.work_orders
ADD CONSTRAINT work_orders_type_check
CHECK (type IN ('reactive', 'preventive', 'emergency', 'inspection', 'upgrade'));

-- Add assignment tracking columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS assigned_by UUID;

-- Add scheduling columns (renaming/adding to match domain model)
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS scheduled_start_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS scheduled_end_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS actual_start_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS actual_end_date TIMESTAMP WITH TIME ZONE;

-- Add budget approval columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS budget_approved BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS approved_by UUID,
ADD COLUMN IF NOT EXISTS approved_at TIMESTAMP WITH TIME ZONE;

-- Add location and access columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS location VARCHAR(255),
ADD COLUMN IF NOT EXISTS access_instructions TEXT,
ADD COLUMN IF NOT EXISTS contact_person VARCHAR(255),
ADD COLUMN IF NOT EXISTS contact_phone VARCHAR(50);

-- Add work details columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS work_performed TEXT,
ADD COLUMN IF NOT EXISTS materials_used JSONB DEFAULT '[]'::jsonb;

-- Add quality tracking columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS quality_rating INTEGER,
ADD COLUMN IF NOT EXISTS quality_notes TEXT,
ADD COLUMN IF NOT EXISTS follow_up_required BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS follow_up_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS follow_up_notes TEXT;

-- Add warranty columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS warranty_period INTEGER,
ADD COLUMN IF NOT EXISTS warranty_expiry TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS warranty_notes TEXT;

-- Add recurring work order columns
ALTER TABLE maintenance.work_orders
ADD COLUMN IF NOT EXISTS is_recurring BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS frequency VARCHAR(50),
ADD COLUMN IF NOT EXISTS interval INTEGER,
ADD COLUMN IF NOT EXISTS day_of_week INTEGER,
ADD COLUMN IF NOT EXISTS day_of_month INTEGER,
ADD COLUMN IF NOT EXISTS month_of_year INTEGER,
ADD COLUMN IF NOT EXISTS end_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS max_occurrences INTEGER,
ADD COLUMN IF NOT EXISTS next_scheduled_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS parent_work_order_id UUID;

-- Add check constraint for quality rating
ALTER TABLE maintenance.work_orders
DROP CONSTRAINT IF EXISTS work_orders_quality_rating_check;

ALTER TABLE maintenance.work_orders
ADD CONSTRAINT work_orders_quality_rating_check
CHECK (quality_rating IS NULL OR (quality_rating >= 1 AND quality_rating <= 5));

-- Add indexes for new columns
CREATE INDEX IF NOT EXISTS idx_work_orders_type ON maintenance.work_orders(type);
CREATE INDEX IF NOT EXISTS idx_work_orders_assigned_at ON maintenance.work_orders(assigned_at) WHERE assigned_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_work_orders_assigned_by ON maintenance.work_orders(assigned_by) WHERE assigned_by IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_work_orders_scheduled_start ON maintenance.work_orders(scheduled_start_date) WHERE scheduled_start_date IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_work_orders_actual_start ON maintenance.work_orders(actual_start_date) WHERE actual_start_date IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_work_orders_parent ON maintenance.work_orders(parent_work_order_id) WHERE parent_work_order_id IS NOT NULL;

-- Add comments for documentation
COMMENT ON COLUMN maintenance.work_orders.assigned_at IS 'Timestamp when work order was assigned to contractor';
COMMENT ON COLUMN maintenance.work_orders.assigned_by IS 'User who assigned the work order';
COMMENT ON COLUMN maintenance.work_orders.budget_approved IS 'Whether the estimated cost has been approved';
COMMENT ON COLUMN maintenance.work_orders.quality_rating IS 'Quality rating from 1-5 after completion';
COMMENT ON COLUMN maintenance.work_orders.follow_up_required IS 'Whether follow-up work is needed';
COMMENT ON COLUMN maintenance.work_orders.is_recurring IS 'Whether this is a recurring maintenance task';
COMMENT ON COLUMN maintenance.work_orders.parent_work_order_id IS 'Parent work order ID for recurring tasks';

-- +goose Down
-- Remove indexes
DROP INDEX IF EXISTS maintenance.idx_work_orders_type;
DROP INDEX IF EXISTS maintenance.idx_work_orders_assigned_at;
DROP INDEX IF EXISTS maintenance.idx_work_orders_assigned_by;
DROP INDEX IF EXISTS maintenance.idx_work_orders_scheduled_start;
DROP INDEX IF EXISTS maintenance.idx_work_orders_actual_start;
DROP INDEX IF EXISTS maintenance.idx_work_orders_parent;

-- Remove constraints
ALTER TABLE maintenance.work_orders DROP CONSTRAINT IF EXISTS work_orders_type_check;
ALTER TABLE maintenance.work_orders DROP CONSTRAINT IF EXISTS work_orders_quality_rating_check;

-- Remove columns (in reverse order of addition)
ALTER TABLE maintenance.work_orders
DROP COLUMN IF EXISTS parent_work_order_id,
DROP COLUMN IF EXISTS next_scheduled_date,
DROP COLUMN IF EXISTS max_occurrences,
DROP COLUMN IF EXISTS end_date,
DROP COLUMN IF EXISTS month_of_year,
DROP COLUMN IF EXISTS day_of_month,
DROP COLUMN IF EXISTS day_of_week,
DROP COLUMN IF EXISTS interval,
DROP COLUMN IF EXISTS frequency,
DROP COLUMN IF EXISTS is_recurring,
DROP COLUMN IF EXISTS warranty_notes,
DROP COLUMN IF EXISTS warranty_expiry,
DROP COLUMN IF EXISTS warranty_period,
DROP COLUMN IF EXISTS follow_up_notes,
DROP COLUMN IF EXISTS follow_up_date,
DROP COLUMN IF EXISTS follow_up_required,
DROP COLUMN IF EXISTS quality_notes,
DROP COLUMN IF EXISTS quality_rating,
DROP COLUMN IF EXISTS materials_used,
DROP COLUMN IF EXISTS work_performed,
DROP COLUMN IF EXISTS contact_phone,
DROP COLUMN IF EXISTS contact_person,
DROP COLUMN IF EXISTS access_instructions,
DROP COLUMN IF EXISTS location,
DROP COLUMN IF EXISTS approved_at,
DROP COLUMN IF EXISTS approved_by,
DROP COLUMN IF EXISTS budget_approved,
DROP COLUMN IF EXISTS actual_end_date,
DROP COLUMN IF EXISTS actual_start_date,
DROP COLUMN IF EXISTS scheduled_end_date,
DROP COLUMN IF EXISTS scheduled_start_date,
DROP COLUMN IF EXISTS assigned_by,
DROP COLUMN IF EXISTS assigned_at,
DROP COLUMN IF EXISTS type;

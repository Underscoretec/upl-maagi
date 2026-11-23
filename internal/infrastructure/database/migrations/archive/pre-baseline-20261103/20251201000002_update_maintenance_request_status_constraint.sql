-- +goose Up
-- Migration: Update maintenance_requests status check constraint
-- Purpose: Add missing status values to support full workflow state machine
-- Date: 2025-12-01

-- Drop the existing check constraint
ALTER TABLE maintenance.maintenance_requests
DROP CONSTRAINT IF EXISTS maintenance_requests_status_check;

-- Add the updated constraint with all status values from the domain model
ALTER TABLE maintenance.maintenance_requests
ADD CONSTRAINT maintenance_requests_status_check CHECK (
    status IN (
        'submitted',
        'reviewing',
        'assessing',
        'approved',
        'rejected',
        'assigned',
        'scheduled',
        'in_progress',
        'on_hold',
        'completed',
        'cancelled',
        'follow_up'
    )
);

-- +goose Down
-- Revert to the original constraint
ALTER TABLE maintenance.maintenance_requests
DROP CONSTRAINT IF EXISTS maintenance_requests_status_check;

ALTER TABLE maintenance.maintenance_requests
ADD CONSTRAINT maintenance_requests_status_check CHECK (
    status IN (
        'submitted',
        'reviewing',
        'approved',
        'assigned',
        'in_progress',
        'completed',
        'rejected'
    )
);

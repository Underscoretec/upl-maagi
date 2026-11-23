-- +goose Up
-- +goose StatementBegin
-- Migration: Add renter invitation support
-- Purpose: Make user_id optional and add invitation tracking fields for renter portal access
-- Date: 2025-12-21

-- Step 1: Make user_id nullable in renters table
-- This allows renters to exist without a linked user account (similar to owners)
ALTER TABLE rental.renters
ALTER COLUMN user_id DROP NOT NULL;

-- Step 2: Add invitation tracking columns
ALTER TABLE rental.renters
ADD COLUMN IF NOT EXISTS invitation_status VARCHAR(20) DEFAULT 'none',
ADD COLUMN IF NOT EXISTS invitation_token VARCHAR(255),
ADD COLUMN IF NOT EXISTS invitation_sent_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS invitation_expires_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS invitation_accepted_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS invited_by UUID;

-- Step 3: Add index for invitation token lookups
CREATE INDEX IF NOT EXISTS idx_renters_invitation_token
ON rental.renters(invitation_token)
WHERE invitation_token IS NOT NULL;

-- Step 4: Add index for invitation status queries
CREATE INDEX IF NOT EXISTS idx_renters_invitation_status
ON rental.renters(invitation_status)
WHERE invitation_status != 'none';

-- Step 5: Add check constraint for valid invitation statuses
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_renter_invitation_status'
    ) THEN
        ALTER TABLE rental.renters
        ADD CONSTRAINT chk_renter_invitation_status
        CHECK (invitation_status IN ('none', 'pending', 'accepted', 'expired', 'cancelled'));
    END IF;
END $$;

-- Step 6: Add comments for documentation
COMMENT ON COLUMN rental.renters.user_id IS 'Reference to user account - NULL for renters without portal access';
COMMENT ON COLUMN rental.renters.invitation_status IS 'Portal invitation status: none, pending, accepted, expired, cancelled';
COMMENT ON COLUMN rental.renters.invitation_token IS 'Secure token for invitation acceptance';
COMMENT ON COLUMN rental.renters.invitation_sent_at IS 'Timestamp when invitation was sent';
COMMENT ON COLUMN rental.renters.invitation_expires_at IS 'Timestamp when invitation expires';
COMMENT ON COLUMN rental.renters.invitation_accepted_at IS 'Timestamp when invitation was accepted';
COMMENT ON COLUMN rental.renters.invited_by IS 'User ID of agency staff who sent the invitation';

-- Step 7: Clean up existing placeholder user_ids
-- Mark renters with user_ids that don't exist in users table as having no user account
-- This handles data from bulk imports that used synthetic placeholder IDs
UPDATE rental.renters rp
SET user_id = NULL,
    invitation_status = 'none'
WHERE rp.user_id IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM user_management.users u
    WHERE u.id = rp.user_id
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the check constraint
ALTER TABLE rental.renters
DROP CONSTRAINT IF EXISTS chk_renter_invitation_status;

-- Drop indexes
DROP INDEX IF EXISTS rental.idx_renters_invitation_token;
DROP INDEX IF EXISTS rental.idx_renters_invitation_status;

-- Remove the invitation columns
ALTER TABLE rental.renters
DROP COLUMN IF EXISTS invitation_status,
DROP COLUMN IF EXISTS invitation_token,
DROP COLUMN IF EXISTS invitation_sent_at,
DROP COLUMN IF EXISTS invitation_expires_at,
DROP COLUMN IF EXISTS invitation_accepted_at,
DROP COLUMN IF EXISTS invited_by;

-- Restore NOT NULL constraint on user_id
-- Note: This will fail if there are renters with NULL user_id
-- You may need to clean up data before running down migration
ALTER TABLE rental.renters
ALTER COLUMN user_id SET NOT NULL;

-- +goose StatementEnd

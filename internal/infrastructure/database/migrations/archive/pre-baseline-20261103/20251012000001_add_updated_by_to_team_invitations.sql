-- Migration: Add updated_by column to team_invitations table
-- Purpose: Track who last updated an invitation record for audit purposes
-- Date: 2025-10-12

-- +goose Up
-- Add updated_by column to track who last modified the invitation
ALTER TABLE user_management.team_invitations
ADD COLUMN IF NOT EXISTS updated_by UUID
REFERENCES user_management.users(id) ON DELETE SET NULL;

-- Add index for better query performance
CREATE INDEX IF NOT EXISTS idx_team_invitations_updated_by
ON user_management.team_invitations(updated_by);

-- Add comment to describe the column
COMMENT ON COLUMN user_management.team_invitations.updated_by IS
'User ID of who last updated this invitation record';

-- +goose Down
-- Remove the index first
DROP INDEX IF EXISTS user_management.idx_team_invitations_updated_by;

-- Remove the column
ALTER TABLE user_management.team_invitations
DROP COLUMN IF EXISTS updated_by;

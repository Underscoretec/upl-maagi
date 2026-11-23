-- +goose Up
-- +goose StatementBegin

-- Migration: Add metadata column to team_invitations
-- Purpose: Enable cross-module linking (e.g., owner_id for owner invitations)
-- Date: 2025-11-29

-- Add metadata column to team_invitations for passing context to event handlers
ALTER TABLE user_management.team_invitations
ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';

-- Add descriptive comment
COMMENT ON COLUMN user_management.team_invitations.metadata IS
    'JSON metadata for passing context to event handlers (e.g., owner_id for owner invitations)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE user_management.team_invitations
DROP COLUMN IF EXISTS metadata;

-- +goose StatementEnd

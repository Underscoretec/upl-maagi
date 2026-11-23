-- +goose Up
-- +goose StatementBegin

-- Migration: Add user_id and invitation_status to owners
-- Purpose: Enable linking property owners to user accounts via invitation flow
-- Date: 2025-11-29

-- Add user_id to link owner to their user account (nullable until invitation is accepted)
ALTER TABLE owner.owners
ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES user_management.users(id) ON DELETE SET NULL;

-- Add invitation_status for tracking onboarding state
ALTER TABLE owner.owners
ADD COLUMN IF NOT EXISTS invitation_status VARCHAR(20) DEFAULT 'none'
    CHECK (invitation_status IN ('none', 'pending', 'accepted', 'expired'));

-- Index for efficient lookup by user_id
CREATE INDEX IF NOT EXISTS idx_owners_user_id ON owner.owners(user_id) WHERE user_id IS NOT NULL;

-- Index for finding owners with pending invitations
CREATE INDEX IF NOT EXISTS idx_owners_invitation_status ON owner.owners(invitation_status) WHERE invitation_status != 'none';

-- Add descriptive comments
COMMENT ON COLUMN owner.owners.user_id IS 'Links owner to their user account (set when invitation is accepted)';
COMMENT ON COLUMN owner.owners.invitation_status IS 'Tracks onboarding invitation state: none, pending, accepted, expired';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS owner.idx_owners_invitation_status;
DROP INDEX IF EXISTS owner.idx_owners_user_id;

ALTER TABLE owner.owners
DROP COLUMN IF EXISTS invitation_status;

ALTER TABLE owner.owners
DROP COLUMN IF EXISTS user_id;

-- +goose StatementEnd

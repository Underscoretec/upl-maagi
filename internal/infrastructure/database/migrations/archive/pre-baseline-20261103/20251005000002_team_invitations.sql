-- Migration: Create team_invitations table
-- Purpose: Enable team member invitations for agency onboarding Phase 2
-- Date: 2025-10-05

-- +goose Up
-- Create team_invitations table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.team_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    role VARCHAR(100) NOT NULL,
    invited_by UUID NOT NULL,
    token VARCHAR(512) UNIQUE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    revoked_at TIMESTAMP,
    revoked_by UUID,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,

    -- Foreign key constraints
    CONSTRAINT fk_team_invitations_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_team_invitations_invited_by
        FOREIGN KEY (invited_by)
        REFERENCES user_management.users(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_team_invitations_revoked_by
        FOREIGN KEY (revoked_by)
        REFERENCES user_management.users(id)
        ON DELETE SET NULL,

    CONSTRAINT fk_team_invitations_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE CASCADE,

    -- Check constraints
    CONSTRAINT chk_team_invitations_status
        CHECK (status IN ('pending', 'accepted', 'revoked', 'expired')),

    CONSTRAINT chk_team_invitations_email_format
        CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_team_invitations_tenant_id
    ON user_management.team_invitations(tenant_id);

CREATE INDEX IF NOT EXISTS idx_team_invitations_token
    ON user_management.team_invitations(token);

CREATE INDEX IF NOT EXISTS idx_team_invitations_email_tenant
    ON user_management.team_invitations(email, tenant_id);

CREATE INDEX IF NOT EXISTS idx_team_invitations_status
    ON user_management.team_invitations(status);

CREATE INDEX IF NOT EXISTS idx_team_invitations_expires_at
    ON user_management.team_invitations(expires_at);

CREATE INDEX IF NOT EXISTS idx_team_invitations_invited_by
    ON user_management.team_invitations(invited_by);

CREATE INDEX IF NOT EXISTS idx_team_invitations_created_at
    ON user_management.team_invitations(created_at DESC);

-- Add comments for documentation
COMMENT ON TABLE user_management.team_invitations IS
    'Team invitations for onboarding new members to agencies';

COMMENT ON COLUMN user_management.team_invitations.id IS
    'Unique identifier for the invitation';

COMMENT ON COLUMN user_management.team_invitations.tenant_id IS
    'Reference to the tenant (agency) the user is invited to join';

COMMENT ON COLUMN user_management.team_invitations.email IS
    'Email address of the invited user';

COMMENT ON COLUMN user_management.team_invitations.role IS
    'Role slug to be assigned when invitation is accepted';

COMMENT ON COLUMN user_management.team_invitations.invited_by IS
    'User who created the invitation';

COMMENT ON COLUMN user_management.team_invitations.token IS
    'Cryptographically secure token for invitation acceptance (512-bit)';

COMMENT ON COLUMN user_management.team_invitations.status IS
    'Current status of the invitation (pending, accepted, revoked, expired)';

COMMENT ON COLUMN user_management.team_invitations.expires_at IS
    'Expiration timestamp (7 days from creation)';

COMMENT ON COLUMN user_management.team_invitations.accepted_at IS
    'Timestamp when invitation was accepted';

COMMENT ON COLUMN user_management.team_invitations.revoked_at IS
    'Timestamp when invitation was revoked';

COMMENT ON COLUMN user_management.team_invitations.revoked_by IS
    'User who revoked the invitation';

-- +goose Down
-- Drop indexes
DROP INDEX IF EXISTS user_management.idx_team_invitations_created_at;
DROP INDEX IF EXISTS user_management.idx_team_invitations_invited_by;
DROP INDEX IF EXISTS user_management.idx_team_invitations_expires_at;
DROP INDEX IF EXISTS user_management.idx_team_invitations_status;
DROP INDEX IF EXISTS user_management.idx_team_invitations_email_tenant;
DROP INDEX IF EXISTS user_management.idx_team_invitations_token;
DROP INDEX IF EXISTS user_management.idx_team_invitations_tenant_id;

-- Drop table
DROP TABLE IF EXISTS user_management.team_invitations;

-- +goose Up
-- Migration: Add password reset tokens table
-- Purpose: Enable secure password reset flow via email tokens
-- Date: 2026-01-25
-- Related: docs/implementation/user/auth/FORGOT_PASSWORD_IMPLEMENTATION_PLAN.md

-- Create password reset tokens table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    attempts INT DEFAULT 0,
    max_attempts INT DEFAULT 10,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for token hash lookup (primary lookup during validation)
-- Using hash index for exact match lookups
CREATE INDEX IF NOT EXISTS idx_password_reset_token_hash
ON user_management.password_reset_tokens(token_hash);

-- Index for user ID lookup (finding existing tokens for a user)
CREATE INDEX IF NOT EXISTS idx_password_reset_user_id
ON user_management.password_reset_tokens(user_id)
WHERE used_at IS NULL;

-- Index for expiration cleanup
CREATE INDEX IF NOT EXISTS idx_password_reset_expires_at
ON user_management.password_reset_tokens(expires_at)
WHERE used_at IS NULL;

-- Index for rate limiting queries (recent tokens by email)
CREATE INDEX IF NOT EXISTS idx_password_reset_email_created
ON user_management.password_reset_tokens(email, created_at DESC);

-- Index for tenant scoping
CREATE INDEX IF NOT EXISTS idx_password_reset_tenant_id
ON user_management.password_reset_tokens(tenant_id);

-- Composite index for finding active tokens by user
CREATE INDEX IF NOT EXISTS idx_password_reset_user_active
ON user_management.password_reset_tokens(user_id, expires_at DESC)
WHERE used_at IS NULL;

-- Table and column comments
COMMENT ON TABLE user_management.password_reset_tokens IS 'Password reset tokens for forgot password flow';
COMMENT ON COLUMN user_management.password_reset_tokens.id IS 'Unique identifier for the reset token record';
COMMENT ON COLUMN user_management.password_reset_tokens.tenant_id IS 'Associated tenant';
COMMENT ON COLUMN user_management.password_reset_tokens.user_id IS 'User requesting password reset';
COMMENT ON COLUMN user_management.password_reset_tokens.token_hash IS 'bcrypt hash of the reset token (never store plain token)';
COMMENT ON COLUMN user_management.password_reset_tokens.email IS 'Email address at time of request';
COMMENT ON COLUMN user_management.password_reset_tokens.expires_at IS 'Expiration timestamp (1 hour from creation)';
COMMENT ON COLUMN user_management.password_reset_tokens.used_at IS 'Timestamp when token was successfully used';
COMMENT ON COLUMN user_management.password_reset_tokens.attempts IS 'Number of failed validation attempts';
COMMENT ON COLUMN user_management.password_reset_tokens.max_attempts IS 'Maximum allowed validation attempts (default: 10)';
COMMENT ON COLUMN user_management.password_reset_tokens.ip_address IS 'IP address of request origin';
COMMENT ON COLUMN user_management.password_reset_tokens.user_agent IS 'User agent of request origin';

-- +goose Down
-- Rollback: Remove password reset tokens table
DROP TABLE IF EXISTS user_management.password_reset_tokens CASCADE;

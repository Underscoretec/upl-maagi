-- +goose Up
-- +goose StatementBegin
-- Migration: Add activation_codes table to user_management schema
-- Purpose: Support async user provisioning with activation codes
-- Date: 2025-09-29

-- Create activation_codes table in user_management schema
CREATE TABLE user_management.activation_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    tenant_id UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 0,

    -- Activation code fields
    user_email VARCHAR(255) NOT NULL,
    code_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    metadata JSONB DEFAULT '{}',

    -- Constraints
    CONSTRAINT chk_activation_codes_status
        CHECK (status IN ('active', 'used', 'expired', 'revoked', 'suspended')),
    CONSTRAINT chk_activation_codes_attempt_count
        CHECK (attempt_count >= 0)
);

-- Create indexes for performance
CREATE INDEX idx_activation_codes_user_email ON user_management.activation_codes(user_email);
CREATE INDEX idx_activation_codes_tenant_id ON user_management.activation_codes(tenant_id);
CREATE INDEX idx_activation_codes_expires_at ON user_management.activation_codes(expires_at);
CREATE UNIQUE INDEX idx_activation_codes_code_hash ON user_management.activation_codes(code_hash);
CREATE INDEX idx_activation_codes_status ON user_management.activation_codes(status);

-- Add table comment
COMMENT ON TABLE user_management.activation_codes IS 'Secure activation codes for user account activation and password setup';
COMMENT ON COLUMN user_management.activation_codes.user_email IS 'Email address of the user to be activated';
COMMENT ON COLUMN user_management.activation_codes.code_hash IS 'SHA-256 hash of the activation code (never store plain text)';
COMMENT ON COLUMN user_management.activation_codes.expires_at IS 'Expiration timestamp for the activation code';
COMMENT ON COLUMN user_management.activation_codes.used_at IS 'Timestamp when the code was successfully used';
COMMENT ON COLUMN user_management.activation_codes.status IS 'Current status of the activation code';
COMMENT ON COLUMN user_management.activation_codes.attempt_count IS 'Number of failed activation attempts';
COMMENT ON COLUMN user_management.activation_codes.metadata IS 'Additional metadata for the activation code';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_management.activation_codes;
-- +goose StatementEnd
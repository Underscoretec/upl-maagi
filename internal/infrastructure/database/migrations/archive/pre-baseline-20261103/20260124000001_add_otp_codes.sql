-- +goose Up
-- Migration: Add OTP codes table for SMS-based authentication
-- Purpose: Enable phone-based authentication via SMS OTP as part of Unified Auth UX
-- Date: 2026-01-24
-- Related: docs/implementation/user/auth/UNIFIED_AUTH_UX_IMPLEMENTATION_PLAN.md

-- Create OTP codes table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.otp_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    phone_number VARCHAR(20) NOT NULL,
    code VARCHAR(6) NOT NULL,
    session_id VARCHAR(128) NOT NULL UNIQUE,
    purpose VARCHAR(20) NOT NULL DEFAULT 'login',
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    attempts INT DEFAULT 0,
    max_attempts INT DEFAULT 5,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraint: code must be 6 digits
    CONSTRAINT chk_otp_code_format CHECK (code ~ '^\d{6}$'),
    -- Constraint: purpose must be valid
    CONSTRAINT chk_otp_purpose CHECK (purpose IN ('login', 'verification', 'password_reset'))
);

-- Index for session ID lookup (primary lookup during verification)
CREATE INDEX IF NOT EXISTS idx_otp_session_id
ON user_management.otp_codes(session_id)
WHERE used_at IS NULL;

-- Index for phone + code lookup during verification
CREATE INDEX IF NOT EXISTS idx_otp_phone_code
ON user_management.otp_codes(phone_number, code)
WHERE used_at IS NULL;

-- Index for cleanup of expired codes
CREATE INDEX IF NOT EXISTS idx_otp_expires_at
ON user_management.otp_codes(expires_at)
WHERE used_at IS NULL;

-- Index for rate limiting queries (recent OTPs by phone)
CREATE INDEX IF NOT EXISTS idx_otp_phone_created
ON user_management.otp_codes(phone_number, created_at DESC);

-- Index for tenant scoping
CREATE INDEX IF NOT EXISTS idx_otp_tenant_id
ON user_management.otp_codes(tenant_id)
WHERE tenant_id IS NOT NULL;

-- Table and column comments
COMMENT ON TABLE user_management.otp_codes IS 'SMS OTP codes for phone-based authentication (Unified Auth UX)';
COMMENT ON COLUMN user_management.otp_codes.id IS 'Unique identifier for the OTP record';
COMMENT ON COLUMN user_management.otp_codes.tenant_id IS 'Associated tenant (nullable for new signups)';
COMMENT ON COLUMN user_management.otp_codes.phone_number IS 'Phone number in E.164 format';
COMMENT ON COLUMN user_management.otp_codes.code IS '6-digit numeric OTP code';
COMMENT ON COLUMN user_management.otp_codes.session_id IS 'Unique session identifier returned to client';
COMMENT ON COLUMN user_management.otp_codes.purpose IS 'OTP purpose: login, verification, password_reset';
COMMENT ON COLUMN user_management.otp_codes.expires_at IS 'Expiration timestamp (10 minutes from creation)';
COMMENT ON COLUMN user_management.otp_codes.used_at IS 'Timestamp when OTP was successfully used';
COMMENT ON COLUMN user_management.otp_codes.attempts IS 'Number of failed verification attempts';
COMMENT ON COLUMN user_management.otp_codes.max_attempts IS 'Maximum allowed verification attempts (default: 5)';
COMMENT ON COLUMN user_management.otp_codes.ip_address IS 'IP address of request origin';
COMMENT ON COLUMN user_management.otp_codes.user_agent IS 'User agent of request origin';

-- +goose Down
-- Rollback: Remove OTP codes table
DROP TABLE IF EXISTS user_management.otp_codes CASCADE;

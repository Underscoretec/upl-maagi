-- +goose Up
-- +goose StatementBegin

-- Migration: WebAuthn/Passkey Support
-- Purpose: Add passkey credentials and sessions tables for passwordless authentication
-- Date: 2025-11-27

-- Passkey credentials table - stores WebAuthn credentials for users
CREATE TABLE IF NOT EXISTS auth.passkey_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- WebAuthn credential data (following go-webauthn library structure)
    credential_id BYTEA NOT NULL,
    public_key BYTEA NOT NULL,
    attestation_type VARCHAR(50) NOT NULL DEFAULT 'none',
    transport JSONB DEFAULT '[]'::jsonb,

    -- Counter for detecting cloned authenticators (security feature)
    sign_count INTEGER NOT NULL DEFAULT 0,

    -- Authenticator metadata
    aaguid BYTEA,
    clone_warning BOOLEAN NOT NULL DEFAULT FALSE,

    -- User-friendly identification
    name VARCHAR(255),

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP WITH TIME ZONE,
    created_by UUID,
    updated_by UUID,

    -- Soft delete
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    -- Constraints
    CONSTRAINT uq_passkey_credential_id UNIQUE (credential_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_user_id
    ON auth.passkey_credentials(user_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_tenant_id
    ON auth.passkey_credentials(tenant_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_credential_id
    ON auth.passkey_credentials(credential_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_active
    ON auth.passkey_credentials(user_id, is_active) WHERE is_active = TRUE;

-- Comments for documentation
COMMENT ON TABLE auth.passkey_credentials IS 'Stores WebAuthn/Passkey credentials for passwordless authentication';
COMMENT ON COLUMN auth.passkey_credentials.credential_id IS 'Raw credential ID from WebAuthn registration (base64url encoded in API)';
COMMENT ON COLUMN auth.passkey_credentials.public_key IS 'COSE-encoded public key for signature verification';
COMMENT ON COLUMN auth.passkey_credentials.sign_count IS 'Counter value for clone detection - increases on each use';
COMMENT ON COLUMN auth.passkey_credentials.aaguid IS 'Authenticator Attestation GUID for device identification';
COMMENT ON COLUMN auth.passkey_credentials.clone_warning IS 'Flag indicating possible cloned authenticator detected';
COMMENT ON COLUMN auth.passkey_credentials.transport IS 'Array of supported transports (internal, usb, ble, nfc, hybrid)';

-- Passkey sessions table - temporary storage for WebAuthn challenges
-- Sessions are short-lived (5 minutes) and cleaned up after use
CREATE TABLE IF NOT EXISTS auth.passkey_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- User context (nullable during registration for new users)
    user_id UUID REFERENCES user_management.users(id) ON DELETE CASCADE,
    email VARCHAR(255),  -- Used during invitation acceptance registration
    tenant_id UUID REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Challenge data (base64url encoded string from WebAuthn library)
    challenge TEXT NOT NULL,
    session_data JSONB NOT NULL,  -- Serialized webauthn.SessionData for verification

    -- Operation type
    operation VARCHAR(20) NOT NULL CHECK (operation IN ('registration', 'login')),

    -- Context for invitation acceptance flow
    invitation_token VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),

    -- Expiration (short-lived for security)
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT uq_passkey_session_challenge UNIQUE (challenge)
);

-- Indexes for cleanup and lookup
CREATE INDEX IF NOT EXISTS idx_passkey_sessions_expires_at
    ON auth.passkey_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_passkey_sessions_email
    ON auth.passkey_sessions(email) WHERE email IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_passkey_sessions_invitation_token
    ON auth.passkey_sessions(invitation_token) WHERE invitation_token IS NOT NULL;

-- Comments for documentation
COMMENT ON TABLE auth.passkey_sessions IS 'Temporary storage for WebAuthn registration/login challenges (5 minute TTL)';
COMMENT ON COLUMN auth.passkey_sessions.session_data IS 'Serialized go-webauthn SessionData for challenge verification';
COMMENT ON COLUMN auth.passkey_sessions.invitation_token IS 'Links session to invitation acceptance flow';

-- Cleanup function for expired sessions (called by scheduler or on-demand)
CREATE OR REPLACE FUNCTION auth.cleanup_expired_passkey_sessions()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM auth.passkey_sessions
    WHERE expires_at < CURRENT_TIMESTAMP;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION auth.cleanup_expired_passkey_sessions IS 'Removes expired passkey sessions, returns count of deleted rows';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP FUNCTION IF EXISTS auth.cleanup_expired_passkey_sessions();
DROP TABLE IF EXISTS auth.passkey_sessions;
DROP TABLE IF EXISTS auth.passkey_credentials;

-- +goose StatementEnd

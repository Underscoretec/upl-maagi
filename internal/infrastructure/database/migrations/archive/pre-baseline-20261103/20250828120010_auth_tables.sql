-- +goose Up
-- +goose StatementBegin
-- Create auth schema tables

-- Sessions table (matching GORM Session domain model with Entity)
CREATE TABLE auth.sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    user_id UUID NOT NULL,
    session_id VARCHAR(255) UNIQUE NOT NULL,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    user_agent TEXT,
    ip_address VARCHAR(255),
    last_used_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID
);

-- Refresh tokens table
CREATE TABLE auth.refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    session_id UUID REFERENCES auth.sessions(id) ON DELETE CASCADE,
    
    -- Token information
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    
    -- Validity
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    
    -- Security
    is_active BOOLEAN DEFAULT TRUE,
    revoked_at TIMESTAMP WITH TIME ZONE,
    
    -- Chain tracking (for rotation)
    previous_token_id UUID REFERENCES auth.refresh_tokens(id),
    next_token_id UUID REFERENCES auth.refresh_tokens(id)
);

-- Password reset tokens
CREATE TABLE auth.password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    
    -- Token information
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    
    -- Validity
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    
    -- Request information
    request_ip INET,
    request_user_agent TEXT,
    
    -- Usage
    is_used BOOLEAN DEFAULT FALSE
);

-- Email verification tokens
CREATE TABLE auth.email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    
    -- Token information
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    
    -- Validity
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    verified_at TIMESTAMP WITH TIME ZONE,
    
    -- Usage
    is_used BOOLEAN DEFAULT FALSE
);

-- Two-factor authentication
CREATE TABLE auth.two_factor_auth (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL,
    
    -- Secret (encrypted)
    secret_encrypted TEXT NOT NULL,
    
    -- Backup codes (encrypted)
    backup_codes_encrypted TEXT,
    
    -- Status
    is_enabled BOOLEAN DEFAULT FALSE,
    enabled_at TIMESTAMP WITH TIME ZONE,
    
    -- Recovery
    recovery_email VARCHAR(255),
    recovery_phone VARCHAR(50),
    
    -- Last use
    last_used_at TIMESTAMP WITH TIME ZONE,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Login attempts (for rate limiting and security)
CREATE TABLE auth.login_attempts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Attempt information
    email VARCHAR(255),
    user_id UUID,
    ip_address INET NOT NULL,
    user_agent TEXT,
    
    -- Result
    success BOOLEAN NOT NULL,
    failure_reason VARCHAR(255),
    
    -- Timestamp
    attempted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- API keys (for service accounts)
CREATE TABLE auth.api_keys (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID,
    tenant_id UUID NOT NULL,
    
    -- Key information
    key_hash VARCHAR(255) UNIQUE NOT NULL,
    key_prefix VARCHAR(20) NOT NULL, -- For identification (first few chars)
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Permissions
    scopes JSONB DEFAULT '[]',
    
    -- Validity
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    last_used_at TIMESTAMP WITH TIME ZONE,
    
    -- Security
    is_active BOOLEAN DEFAULT TRUE,
    revoked_at TIMESTAMP WITH TIME ZONE,
    revoked_reason VARCHAR(255),
    
    -- Rate limiting
    rate_limit_requests INTEGER DEFAULT 1000,
    rate_limit_window VARCHAR(20) DEFAULT '1h',
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- OAuth providers configuration
CREATE TABLE auth.oauth_providers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Provider information
    provider_name VARCHAR(50) UNIQUE NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    
    -- Configuration
    client_id VARCHAR(255) NOT NULL,
    client_secret_encrypted TEXT NOT NULL,
    authorization_url TEXT NOT NULL,
    token_url TEXT NOT NULL,
    user_info_url TEXT,
    
    -- Scopes
    default_scopes JSONB DEFAULT '[]',
    
    -- Status
    is_enabled BOOLEAN DEFAULT TRUE,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- OAuth accounts (linked social accounts)
CREATE TABLE auth.oauth_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    provider_id UUID NOT NULL REFERENCES auth.oauth_providers(id),
    
    -- Provider account information
    provider_user_id VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    
    -- Tokens (encrypted)
    access_token_encrypted TEXT,
    refresh_token_encrypted TEXT,
    token_expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Profile
    profile_data JSONB DEFAULT '{}',
    
    -- Timestamps
    linked_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_login_at TIMESTAMP WITH TIME ZONE,
    
    UNIQUE(provider_id, provider_user_id)
);

-- Create indexes
CREATE INDEX idx_sessions_user_id ON auth.sessions(user_id);
CREATE INDEX idx_sessions_session_id ON auth.sessions(session_id);
CREATE INDEX idx_sessions_expires ON auth.sessions(expires_at);
CREATE INDEX idx_sessions_active ON auth.sessions(is_active, expires_at);

CREATE INDEX idx_refresh_tokens_user ON auth.refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_session ON auth.refresh_tokens(session_id);
CREATE INDEX idx_refresh_tokens_hash ON auth.refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_active ON auth.refresh_tokens(is_active, expires_at);

CREATE INDEX idx_password_reset_user ON auth.password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_hash ON auth.password_reset_tokens(token_hash);
CREATE INDEX idx_password_reset_expires ON auth.password_reset_tokens(expires_at);

CREATE INDEX idx_email_verification_user ON auth.email_verification_tokens(user_id);
CREATE INDEX idx_email_verification_hash ON auth.email_verification_tokens(token_hash);
CREATE INDEX idx_email_verification_email ON auth.email_verification_tokens(email);

CREATE INDEX idx_two_factor_user ON auth.two_factor_auth(user_id);
CREATE INDEX idx_two_factor_enabled ON auth.two_factor_auth(is_enabled);

CREATE INDEX idx_login_attempts_email ON auth.login_attempts(email) WHERE email IS NOT NULL;
CREATE INDEX idx_login_attempts_ip ON auth.login_attempts(ip_address);
CREATE INDEX idx_login_attempts_time ON auth.login_attempts(attempted_at);
CREATE INDEX idx_login_attempts_user ON auth.login_attempts(user_id) WHERE user_id IS NOT NULL;

CREATE INDEX idx_api_keys_tenant ON auth.api_keys(tenant_id);
CREATE INDEX idx_api_keys_user ON auth.api_keys(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_api_keys_hash ON auth.api_keys(key_hash);
CREATE INDEX idx_api_keys_prefix ON auth.api_keys(key_prefix);
CREATE INDEX idx_api_keys_active ON auth.api_keys(is_active, expires_at);

CREATE INDEX idx_oauth_providers_name ON auth.oauth_providers(provider_name);
CREATE INDEX idx_oauth_providers_enabled ON auth.oauth_providers(is_enabled);

CREATE INDEX idx_oauth_accounts_user ON auth.oauth_accounts(user_id);
CREATE INDEX idx_oauth_accounts_provider ON auth.oauth_accounts(provider_id);
CREATE INDEX idx_oauth_accounts_provider_user ON auth.oauth_accounts(provider_id, provider_user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS auth.oauth_accounts;
DROP TABLE IF EXISTS auth.oauth_providers;
DROP TABLE IF EXISTS auth.api_keys;
DROP TABLE IF EXISTS auth.login_attempts;
DROP TABLE IF EXISTS auth.two_factor_auth;
DROP TABLE IF EXISTS auth.email_verification_tokens;
DROP TABLE IF EXISTS auth.password_reset_tokens;
DROP TABLE IF EXISTS auth.refresh_tokens;
DROP TABLE IF EXISTS auth.sessions;
-- +goose StatementEnd
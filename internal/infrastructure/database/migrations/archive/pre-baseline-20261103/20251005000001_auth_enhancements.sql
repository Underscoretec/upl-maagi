-- Migration: Auth Enhancements for Agency Onboarding
-- Purpose: Add magic link authentication support for passwordless login
-- Date: 2025-10-05

-- +goose Up
-- Create magic_links table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.magic_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(512) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP,
    user_agent TEXT,
    ip_address VARCHAR(45),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,

    -- Indexes for performance
    CONSTRAINT fk_magic_links_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE
);

-- Indexes for magic links table
CREATE INDEX IF NOT EXISTS idx_magic_links_tenant_id ON user_management.magic_links(tenant_id);
CREATE INDEX IF NOT EXISTS idx_magic_links_email ON user_management.magic_links(email);
CREATE INDEX IF NOT EXISTS idx_magic_links_expires_at ON user_management.magic_links(expires_at);
CREATE INDEX IF NOT EXISTS idx_magic_links_used_at ON user_management.magic_links(used_at);
CREATE INDEX IF NOT EXISTS idx_magic_links_email_tenant ON user_management.magic_links(email, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_magic_links_token ON user_management.magic_links(token);

-- Add comments for documentation
COMMENT ON TABLE user_management.magic_links IS 'Stores magic link tokens for passwordless authentication';
COMMENT ON COLUMN user_management.magic_links.id IS 'Primary key for magic link';
COMMENT ON COLUMN user_management.magic_links.tenant_id IS 'Tenant ID for multi-tenant isolation';
COMMENT ON COLUMN user_management.magic_links.email IS 'Email address for which the magic link was generated';
COMMENT ON COLUMN user_management.magic_links.token IS 'Cryptographically secure unique token';
COMMENT ON COLUMN user_management.magic_links.expires_at IS 'Expiration timestamp (15 minutes from creation)';
COMMENT ON COLUMN user_management.magic_links.used_at IS 'Timestamp when the magic link was used (null if unused)';
COMMENT ON COLUMN user_management.magic_links.user_agent IS 'User agent string for audit trail';
COMMENT ON COLUMN user_management.magic_links.ip_address IS 'IP address for audit trail';

-- +goose Down
-- Drop magic links table and indexes
DROP INDEX IF EXISTS user_management.idx_magic_links_email_tenant;
DROP INDEX IF EXISTS user_management.idx_magic_links_used_at;
DROP INDEX IF EXISTS user_management.idx_magic_links_expires_at;
DROP INDEX IF EXISTS user_management.idx_magic_links_email;
DROP INDEX IF EXISTS user_management.idx_magic_links_tenant_id;
DROP INDEX IF EXISTS user_management.idx_magic_links_token;
DROP TABLE IF EXISTS user_management.magic_links;

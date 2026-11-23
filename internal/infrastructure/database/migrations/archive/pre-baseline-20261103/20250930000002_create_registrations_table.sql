-- Migration: Create registrations table for self-service registration tracking
-- Purpose: Enable self-service agency registration with full audit trail
-- Date: 2025-09-30

-- +goose Up
CREATE TABLE IF NOT EXISTS tenant.registrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'expired')),
    request_data JSONB NOT NULL,
    result_data JSONB,
    ip_address INET,
    user_agent TEXT,
    fraud_score INTEGER DEFAULT 0,
    block_reason TEXT,
    tenant_id UUID REFERENCES tenant.organizations(id),
    admin_user_id UUID,
    activation_code TEXT,
    failure_reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_registrations_status ON tenant.registrations(status);
CREATE INDEX IF NOT EXISTS idx_registrations_created_at ON tenant.registrations(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_registrations_ip_address ON tenant.registrations(ip_address, created_at);
CREATE INDEX IF NOT EXISTS idx_registrations_expires_at ON tenant.registrations(expires_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_registrations_tenant_id ON tenant.registrations(tenant_id);
CREATE INDEX IF NOT EXISTS idx_registrations_admin_email ON tenant.registrations USING GIN ((request_data->'admin_email'));

-- Comments for documentation
COMMENT ON TABLE tenant.registrations IS 'Self-service registration tracking and audit trail';
COMMENT ON COLUMN tenant.registrations.status IS 'Current status: pending, processing, completed, failed, expired';
COMMENT ON COLUMN tenant.registrations.request_data IS 'Full registration request data in JSONB format';
COMMENT ON COLUMN tenant.registrations.result_data IS 'Processing result data (tenant_id, errors, etc.)';
COMMENT ON COLUMN tenant.registrations.fraud_score IS 'Calculated fraud risk score (0-100)';
COMMENT ON COLUMN tenant.registrations.activation_code IS 'Secure activation code sent to admin email';

-- +goose Down
DROP INDEX IF EXISTS tenant.idx_registrations_admin_email;
DROP INDEX IF EXISTS tenant.idx_registrations_tenant_id;
DROP INDEX IF EXISTS tenant.idx_registrations_expires_at;
DROP INDEX IF EXISTS tenant.idx_registrations_ip_address;
DROP INDEX IF EXISTS tenant.idx_registrations_created_at;
DROP INDEX IF EXISTS tenant.idx_registrations_status;
DROP TABLE IF EXISTS tenant.registrations;
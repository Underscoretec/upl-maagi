-- ============================================================================
-- Agency Onboarding Database Migrations
-- ============================================================================
-- Description: Database schema for agency onboarding feature including
--              authentication (magic links, passkeys), team management,
--              and bulk import functionality
-- Version: 1.0
-- Date: 2025-10-04
-- ============================================================================

-- ============================================================================
-- MIGRATION 1: Onboarding Schema & Authentication
-- File: 20251005000001_onboarding_schema.sql
-- ============================================================================

-- Create onboarding schema
CREATE SCHEMA IF NOT EXISTS onboarding_management;

-- Add schema comment
COMMENT ON SCHEMA onboarding_management IS 'Schema for agency onboarding, authentication, and setup workflows';

-- ----------------------------------------------------------------------------
-- Magic Links Table
-- ----------------------------------------------------------------------------
CREATE TABLE onboarding_management.magic_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(512) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    used_at TIMESTAMP,
    user_agent TEXT,
    ip_address INET,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for magic links
CREATE INDEX idx_magic_link_token ON onboarding_management.magic_links(token);
CREATE INDEX idx_magic_link_email ON onboarding_management.magic_links(email);
CREATE INDEX idx_magic_link_tenant ON onboarding_management.magic_links(tenant_id);
CREATE INDEX idx_magic_link_expires ON onboarding_management.magic_links(expires_at) WHERE used_at IS NULL;

-- Comments
COMMENT ON TABLE onboarding_management.magic_links IS 'Magic link tokens for passwordless authentication';
COMMENT ON COLUMN onboarding_management.magic_links.token IS 'Secure random token for magic link authentication';
COMMENT ON COLUMN onboarding_management.magic_links.expires_at IS 'Magic link expiration time (15 minutes from creation)';
COMMENT ON COLUMN onboarding_management.magic_links.used_at IS 'Timestamp when magic link was used (null if unused)';

-- ----------------------------------------------------------------------------
-- Passkeys Table (WebAuthn)
-- ----------------------------------------------------------------------------
CREATE TABLE onboarding_management.passkeys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    credential_id TEXT UNIQUE NOT NULL,
    public_key TEXT NOT NULL,
    counter BIGINT DEFAULT 0,
    device_name VARCHAR(255),
    device_type VARCHAR(100), -- 'platform' or 'cross-platform'
    transports TEXT[], -- ['usb', 'nfc', 'ble', 'internal']
    aaguid UUID,
    backup_eligible BOOLEAN DEFAULT false,
    backup_state BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    last_used_at TIMESTAMP,
    revoked_at TIMESTAMP
);

-- Indexes for passkeys
CREATE INDEX idx_passkey_user ON onboarding_management.passkeys(user_id);
CREATE INDEX idx_passkey_credential ON onboarding_management.passkeys(credential_id);
CREATE INDEX idx_passkey_active ON onboarding_management.passkeys(user_id) WHERE revoked_at IS NULL;

-- Comments
COMMENT ON TABLE onboarding_management.passkeys IS 'WebAuthn passkey credentials for passwordless authentication';
COMMENT ON COLUMN onboarding_management.passkeys.credential_id IS 'WebAuthn credential ID (base64url encoded)';
COMMENT ON COLUMN onboarding_management.passkeys.public_key IS 'COSE-encoded public key';
COMMENT ON COLUMN onboarding_management.passkeys.counter IS 'Signature counter for replay protection';
COMMENT ON COLUMN onboarding_management.passkeys.aaguid IS 'Authenticator Attestation GUID';

-- ----------------------------------------------------------------------------
-- Setup Preferences Table
-- ----------------------------------------------------------------------------
CREATE TABLE onboarding_management.setup_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    team_size VARCHAR(50) CHECK (team_size IN ('solo', '2-10', '10+')),
    has_migration_data BOOLEAN DEFAULT false,
    previous_system VARCHAR(100),
    estimated_owners INT CHECK (estimated_owners >= 0),
    estimated_properties INT CHECK (estimated_properties >= 0),
    estimated_leases INT CHECK (estimated_leases >= 0),
    onboarding_path VARCHAR(100), -- 'team_first', 'solo_first', 'migration_focus', 'team_first_with_import'
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id)
);

-- Indexes for setup preferences
CREATE INDEX idx_setup_pref_user ON onboarding_management.setup_preferences(user_id);
CREATE INDEX idx_setup_pref_tenant ON onboarding_management.setup_preferences(tenant_id);
CREATE INDEX idx_setup_pref_path ON onboarding_management.setup_preferences(onboarding_path);

-- Comments
COMMENT ON TABLE onboarding_management.setup_preferences IS 'User onboarding preferences and path determination';
COMMENT ON COLUMN onboarding_management.setup_preferences.team_size IS 'User team size: solo, 2-10, or 10+';
COMMENT ON COLUMN onboarding_management.setup_preferences.onboarding_path IS 'Recommended onboarding path based on preferences';

-- ----------------------------------------------------------------------------
-- Onboarding State Table
-- ----------------------------------------------------------------------------
CREATE TABLE onboarding_management.onboarding_states (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    current_step VARCHAR(100) NOT NULL,
    completed_steps JSONB DEFAULT '[]',
    progress_percentage INT DEFAULT 0 CHECK (progress_percentage BETWEEN 0 AND 100),
    metadata JSONB DEFAULT '{}',
    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id)
);

-- Indexes for onboarding state
CREATE INDEX idx_onboarding_state_user ON onboarding_management.onboarding_states(user_id);
CREATE INDEX idx_onboarding_state_step ON onboarding_management.onboarding_states(current_step);
CREATE INDEX idx_onboarding_incomplete ON onboarding_management.onboarding_states(user_id) WHERE completed_at IS NULL;

-- Comments
COMMENT ON TABLE onboarding_management.onboarding_states IS 'User onboarding progress and state tracking';
COMMENT ON COLUMN onboarding_management.onboarding_states.current_step IS 'Current onboarding step (welcome, auth, basics, etc.)';
COMMENT ON COLUMN onboarding_management.onboarding_states.completed_steps IS 'JSON array of completed step names';
COMMENT ON COLUMN onboarding_management.onboarding_states.progress_percentage IS 'Overall onboarding completion percentage (0-100)';

-- ============================================================================
-- MIGRATION 2: Tenant Onboarding Fields
-- File: 20251005000002_tenant_onboarding_fields.sql
-- ============================================================================

-- Add onboarding-related fields to tenants table
ALTER TABLE tenant_management.tenants
ADD COLUMN IF NOT EXISTS agency_name VARCHAR(255),
ADD COLUMN IF NOT EXISTS subscription_plan VARCHAR(100) DEFAULT 'professional',
ADD COLUMN IF NOT EXISTS plan_features JSONB DEFAULT '{}',
ADD COLUMN IF NOT EXISTS setup_completed_at TIMESTAMP,
ADD COLUMN IF NOT EXISTS onboarding_metadata JSONB DEFAULT '{}';

-- Comments
COMMENT ON COLUMN tenant_management.tenants.agency_name IS 'Public-facing agency name';
COMMENT ON COLUMN tenant_management.tenants.subscription_plan IS 'Selected subscription plan (starter, professional, enterprise)';
COMMENT ON COLUMN tenant_management.tenants.plan_features IS 'Plan-specific features and limits';
COMMENT ON COLUMN tenant_management.tenants.setup_completed_at IS 'Timestamp when initial setup was completed';

-- ============================================================================
-- MIGRATION 3: Team Invitations
-- File: 20251005000003_team_invitations.sql
-- ============================================================================

-- Team invitations table
CREATE TABLE user_management.team_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    role_id UUID REFERENCES user_management.roles(id) ON DELETE SET NULL,
    inviter_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    token VARCHAR(512) UNIQUE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'expired', 'revoked')),
    first_name VARCHAR(100),
    custom_message TEXT,
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    revoked_at TIMESTAMP,
    revoked_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for team invitations
CREATE INDEX idx_team_invitation_token ON user_management.team_invitations(token);
CREATE INDEX idx_team_invitation_email ON user_management.team_invitations(email);
CREATE INDEX idx_team_invitation_tenant ON user_management.team_invitations(tenant_id);
CREATE INDEX idx_team_invitation_status ON user_management.team_invitations(status);
CREATE INDEX idx_team_invitation_inviter ON user_management.team_invitations(inviter_id);
CREATE INDEX idx_team_invitation_pending ON user_management.team_invitations(tenant_id, status) WHERE status = 'pending';

-- Comments
COMMENT ON TABLE user_management.team_invitations IS 'Team member invitations for collaborative onboarding';
COMMENT ON COLUMN user_management.team_invitations.token IS 'Secure random token for invitation acceptance';
COMMENT ON COLUMN user_management.team_invitations.status IS 'Invitation status: pending, accepted, expired, or revoked';
COMMENT ON COLUMN user_management.team_invitations.custom_message IS 'Optional custom message from inviter';

-- ============================================================================
-- MIGRATION 4: Bulk Import Schema
-- File: 20251005000004_bulk_import_schema.sql
-- ============================================================================

-- Create import management schema
CREATE SCHEMA IF NOT EXISTS import_management;

COMMENT ON SCHEMA import_management IS 'Schema for bulk CSV import functionality';

-- ----------------------------------------------------------------------------
-- Import Jobs Table
-- ----------------------------------------------------------------------------
CREATE TABLE import_management.import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    type VARCHAR(100) NOT NULL DEFAULT 'bulk_onboarding', -- 'bulk_onboarding', 'incremental', 'migration'
    status VARCHAR(50) NOT NULL DEFAULT 'validating' CHECK (status IN ('validating', 'validated', 'importing', 'completed', 'failed', 'cancelled')),

    -- File information
    file_info JSONB NOT NULL, -- { owners: {name, size, rows}, properties: {...} }
    validation_id VARCHAR(100) UNIQUE,

    -- Validation results
    validation_results JSONB, -- { summary: {...}, issues: [...] }
    validation_completed_at TIMESTAMP,

    -- Import progress
    progress INT DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    total_records INT DEFAULT 0,
    imported_records INT DEFAULT 0,
    failed_records INT DEFAULT 0,

    -- Import results
    imported_data JSONB, -- { owners: 25, properties: 48, leases: 42, tenants: 38 }
    error_log JSONB, -- Array of error objects

    -- Timing
    created_at TIMESTAMP DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_seconds INT,

    -- Metadata
    metadata JSONB DEFAULT '{}',

    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for import jobs
CREATE INDEX idx_import_job_user ON import_management.import_jobs(user_id);
CREATE INDEX idx_import_job_tenant ON import_management.import_jobs(tenant_id);
CREATE INDEX idx_import_job_status ON import_management.import_jobs(status);
CREATE INDEX idx_import_job_validation ON import_management.import_jobs(validation_id);
CREATE INDEX idx_import_job_created ON import_management.import_jobs(created_at DESC);
CREATE INDEX idx_import_job_active ON import_management.import_jobs(status) WHERE status IN ('validating', 'validated', 'importing');

-- Comments
COMMENT ON TABLE import_management.import_jobs IS 'Bulk CSV import job tracking and status';
COMMENT ON COLUMN import_management.import_jobs.type IS 'Import type: bulk_onboarding, incremental, or migration';
COMMENT ON COLUMN import_management.import_jobs.status IS 'Current job status: validating, validated, importing, completed, failed, or cancelled';
COMMENT ON COLUMN import_management.import_jobs.file_info IS 'Metadata about uploaded files (names, sizes, row counts)';
COMMENT ON COLUMN import_management.import_jobs.validation_results IS 'CSV validation results including errors and warnings';
COMMENT ON COLUMN import_management.import_jobs.imported_data IS 'Summary of successfully imported records by entity type';

-- ----------------------------------------------------------------------------
-- Import Validation Cache Table
-- ----------------------------------------------------------------------------
CREATE TABLE import_management.validation_cache (
    validation_id VARCHAR(100) PRIMARY KEY,
    import_job_id UUID NOT NULL REFERENCES import_management.import_jobs(id) ON DELETE CASCADE,
    file_data JSONB NOT NULL, -- Cached parsed CSV data for import execution
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for validation cache
CREATE INDEX idx_validation_cache_job ON import_management.validation_cache(import_job_id);
CREATE INDEX idx_validation_cache_expires ON import_management.validation_cache(expires_at);

-- Comments
COMMENT ON TABLE import_management.validation_cache IS 'Temporary cache of validated CSV data for import execution';
COMMENT ON COLUMN import_management.validation_cache.file_data IS 'Parsed and validated CSV data ready for import';
COMMENT ON COLUMN import_management.validation_cache.expires_at IS 'Cache expiration (1 hour after validation)';

-- ----------------------------------------------------------------------------
-- Import Templates Table
-- ----------------------------------------------------------------------------
CREATE TABLE import_management.import_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100) NOT NULL, -- 'owner', 'property', 'lease', 'tenant'
    version VARCHAR(20) NOT NULL DEFAULT '1.0',
    csv_headers TEXT[] NOT NULL,
    required_fields TEXT[] NOT NULL,
    optional_fields TEXT[],
    field_descriptions JSONB, -- { field_name: { description, example, validation_rules } }
    example_data JSONB, -- Array of example rows
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (entity_type, version)
);

-- Indexes for templates
CREATE INDEX idx_import_template_entity ON import_management.import_templates(entity_type);
CREATE INDEX idx_import_template_active ON import_management.import_templates(entity_type, is_active) WHERE is_active = true;

-- Comments
COMMENT ON TABLE import_management.import_templates IS 'CSV import template definitions and schemas';
COMMENT ON COLUMN import_management.import_templates.csv_headers IS 'CSV column headers for this entity type';
COMMENT ON COLUMN import_management.import_templates.field_descriptions IS 'Detailed field documentation for users';

-- ============================================================================
-- MIGRATION 5: Enhanced User Activity Tracking
-- File: 20251005000005_user_activity_enhancements.sql
-- ============================================================================

-- Enhance user_activity table for team collaboration tracking
ALTER TABLE user_management.user_activity
ADD COLUMN IF NOT EXISTS activity_category VARCHAR(100),
ADD COLUMN IF NOT EXISTS related_user_id UUID REFERENCES user_management.users(id),
ADD COLUMN IF NOT EXISTS related_entity_type VARCHAR(100),
ADD COLUMN IF NOT EXISTS related_entity_id UUID,
ADD COLUMN IF NOT EXISTS activity_metadata JSONB DEFAULT '{}';

-- Indexes for enhanced activity tracking
CREATE INDEX IF NOT EXISTS idx_user_activity_category ON user_management.user_activity(activity_category);
CREATE INDEX IF NOT EXISTS idx_user_activity_related_user ON user_management.user_activity(related_user_id);
CREATE INDEX IF NOT EXISTS idx_user_activity_entity ON user_management.user_activity(related_entity_type, related_entity_id);
CREATE INDEX IF NOT EXISTS idx_user_activity_recent ON user_management.user_activity(tenant_id, created_at DESC);

-- Comments
COMMENT ON COLUMN user_management.user_activity.activity_category IS 'Activity category: onboarding, team_management, import, property, etc.';
COMMENT ON COLUMN user_management.user_activity.related_user_id IS 'Related user for team collaboration activities';
COMMENT ON COLUMN user_management.user_activity.related_entity_type IS 'Type of related entity (property, lease, etc.)';
COMMENT ON COLUMN user_management.user_activity.related_entity_id IS 'ID of related entity';

-- ============================================================================
-- MIGRATION 6: Onboarding Analytics Views
-- File: 20251005000006_onboarding_analytics_views.sql
-- ============================================================================

-- View: Onboarding completion funnel
CREATE OR REPLACE VIEW onboarding_management.onboarding_funnel AS
SELECT
    t.id AS tenant_id,
    t.agency_name,
    COUNT(DISTINCT u.id) AS total_users,
    COUNT(DISTINCT CASE WHEN os.current_step = 'welcome' THEN u.id END) AS at_welcome,
    COUNT(DISTINCT CASE WHEN os.current_step = 'auth' THEN u.id END) AS at_auth,
    COUNT(DISTINCT CASE WHEN os.current_step = 'basics' THEN u.id END) AS at_basics,
    COUNT(DISTINCT CASE WHEN os.current_step = 'plan_selection' THEN u.id END) AS at_plan,
    COUNT(DISTINCT CASE WHEN os.current_step = 'team_size' THEN u.id END) AS at_team,
    COUNT(DISTINCT CASE WHEN os.completed_at IS NOT NULL THEN u.id END) AS completed,
    ROUND(100.0 * COUNT(DISTINCT CASE WHEN os.completed_at IS NOT NULL THEN u.id END) / NULLIF(COUNT(DISTINCT u.id), 0), 2) AS completion_rate
FROM tenant_management.tenants t
LEFT JOIN user_management.users u ON u.tenant_id = t.id
LEFT JOIN onboarding_management.onboarding_states os ON os.user_id = u.id
GROUP BY t.id, t.agency_name;

COMMENT ON VIEW onboarding_management.onboarding_funnel IS 'Onboarding completion funnel by tenant';

-- View: Import job statistics
CREATE OR REPLACE VIEW import_management.import_statistics AS
SELECT
    tenant_id,
    COUNT(*) AS total_jobs,
    COUNT(CASE WHEN status = 'completed' THEN 1 END) AS completed_jobs,
    COUNT(CASE WHEN status = 'failed' THEN 1 END) AS failed_jobs,
    ROUND(AVG(CASE WHEN status = 'completed' THEN duration_seconds END), 2) AS avg_duration_seconds,
    SUM((imported_data->>'owners')::INT) AS total_owners_imported,
    SUM((imported_data->>'properties')::INT) AS total_properties_imported,
    SUM((imported_data->>'leases')::INT) AS total_leases_imported,
    MAX(created_at) AS last_import_date
FROM import_management.import_jobs
GROUP BY tenant_id;

COMMENT ON VIEW import_management.import_statistics IS 'Import job statistics by tenant';

-- View: Team invitation metrics
CREATE OR REPLACE VIEW user_management.team_invitation_metrics AS
SELECT
    tenant_id,
    COUNT(*) AS total_invitations,
    COUNT(CASE WHEN status = 'pending' THEN 1 END) AS pending_invitations,
    COUNT(CASE WHEN status = 'accepted' THEN 1 END) AS accepted_invitations,
    COUNT(CASE WHEN status = 'expired' THEN 1 END) AS expired_invitations,
    COUNT(CASE WHEN status = 'revoked' THEN 1 END) AS revoked_invitations,
    ROUND(100.0 * COUNT(CASE WHEN status = 'accepted' THEN 1 END) / NULLIF(COUNT(*), 0), 2) AS acceptance_rate,
    AVG(EXTRACT(EPOCH FROM (accepted_at - created_at)) / 3600) AS avg_acceptance_time_hours
FROM user_management.team_invitations
GROUP BY tenant_id;

COMMENT ON VIEW user_management.team_invitation_metrics IS 'Team invitation metrics and acceptance rates';

-- ============================================================================
-- MIGRATION 7: Cleanup Functions
-- File: 20251005000007_cleanup_functions.sql
-- ============================================================================

-- Function: Clean up expired magic links
CREATE OR REPLACE FUNCTION onboarding_management.cleanup_expired_magic_links()
RETURNS INT AS $$
DECLARE
    deleted_count INT;
BEGIN
    DELETE FROM onboarding_management.magic_links
    WHERE expires_at < NOW() - INTERVAL '24 hours';

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION onboarding_management.cleanup_expired_magic_links() IS 'Delete magic links expired more than 24 hours ago';

-- Function: Clean up expired validation cache
CREATE OR REPLACE FUNCTION import_management.cleanup_validation_cache()
RETURNS INT AS $$
DECLARE
    deleted_count INT;
BEGIN
    DELETE FROM import_management.validation_cache
    WHERE expires_at < NOW();

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION import_management.cleanup_validation_cache() IS 'Delete expired validation cache entries';

-- Function: Expire pending team invitations
CREATE OR REPLACE FUNCTION user_management.expire_team_invitations()
RETURNS INT AS $$
DECLARE
    updated_count INT;
BEGIN
    UPDATE user_management.team_invitations
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'pending'
    AND expires_at < NOW();

    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION user_management.expire_team_invitations() IS 'Mark expired pending invitations as expired';

-- ============================================================================
-- MIGRATION 8: Triggers for Automatic Updates
-- File: 20251005000008_onboarding_triggers.sql
-- ============================================================================

-- Trigger: Update onboarding_states.updated_at
CREATE OR REPLACE FUNCTION onboarding_management.update_onboarding_state_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();

    -- Auto-calculate progress percentage
    IF NEW.completed_steps IS NOT NULL THEN
        NEW.progress_percentage = (jsonb_array_length(NEW.completed_steps) * 100) / 6; -- 6 total steps
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_onboarding_state_timestamp
    BEFORE UPDATE ON onboarding_management.onboarding_states
    FOR EACH ROW
    EXECUTE FUNCTION onboarding_management.update_onboarding_state_timestamp();

-- Trigger: Update import_jobs.duration on completion
CREATE OR REPLACE FUNCTION import_management.calculate_import_duration()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status IN ('completed', 'failed', 'cancelled') AND OLD.status NOT IN ('completed', 'failed', 'cancelled') THEN
        NEW.completed_at = NOW();
        IF NEW.started_at IS NOT NULL THEN
            NEW.duration_seconds = EXTRACT(EPOCH FROM (NEW.completed_at - NEW.started_at))::INT;
        END IF;
    END IF;

    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_calculate_import_duration
    BEFORE UPDATE ON import_management.import_jobs
    FOR EACH ROW
    EXECUTE FUNCTION import_management.calculate_import_duration();

-- ============================================================================
-- MIGRATION 9: Default Subscription Plans
-- File: 20251005000009_subscription_plans_data.sql
-- ============================================================================

-- Insert default plan features
DO $$
BEGIN
    -- Update existing tenants with default plan features if null
    UPDATE tenant_management.tenants
    SET plan_features = jsonb_build_object(
        'max_properties', CASE
            WHEN subscription_plan = 'starter' THEN 50
            WHEN subscription_plan = 'professional' THEN 500
            WHEN subscription_plan = 'enterprise' THEN -1
            ELSE 500
        END,
        'max_team_members', CASE
            WHEN subscription_plan = 'starter' THEN 5
            WHEN subscription_plan = 'professional' THEN -1
            WHEN subscription_plan = 'enterprise' THEN -1
            ELSE -1
        END,
        'advanced_reporting', CASE
            WHEN subscription_plan IN ('professional', 'enterprise') THEN true
            ELSE false
        END,
        'api_access', CASE
            WHEN subscription_plan = 'enterprise' THEN true
            ELSE false
        END,
        'priority_support', CASE
            WHEN subscription_plan = 'enterprise' THEN true
            ELSE false
        END
    )
    WHERE plan_features = '{}'::jsonb OR plan_features IS NULL;
END $$;

-- ============================================================================
-- MIGRATION 10: Import Template Seed Data
-- File: 20251005000010_import_templates_seed.sql
-- ============================================================================

-- Seed owner import template
INSERT INTO import_management.import_templates (
    name, entity_type, version, csv_headers, required_fields, optional_fields, field_descriptions, example_data
) VALUES (
    'Owner Import Template v1.0',
    'owner',
    '1.0',
    ARRAY['first_name', 'last_name', 'email', 'phone', 'address', 'city', 'state', 'zip', 'notes'],
    ARRAY['first_name', 'last_name', 'email'],
    ARRAY['phone', 'address', 'city', 'state', 'zip', 'notes'],
    jsonb_build_object(
        'first_name', jsonb_build_object('description', 'Owner first name', 'example', 'John', 'validation', 'Required, max 100 characters'),
        'last_name', jsonb_build_object('description', 'Owner last name', 'example', 'Doe', 'validation', 'Required, max 100 characters'),
        'email', jsonb_build_object('description', 'Owner email address', 'example', 'john.doe@example.com', 'validation', 'Required, valid email format'),
        'phone', jsonb_build_object('description', 'Owner phone number', 'example', '+1-555-0100', 'validation', 'Optional, international format'),
        'address', jsonb_build_object('description', 'Street address', 'example', '123 Main St', 'validation', 'Optional'),
        'city', jsonb_build_object('description', 'City', 'example', 'Boston', 'validation', 'Optional'),
        'state', jsonb_build_object('description', 'State/Province', 'example', 'MA', 'validation', 'Optional, 2-letter code'),
        'zip', jsonb_build_object('description', 'Postal code', 'example', '02101', 'validation', 'Optional'),
        'notes', jsonb_build_object('description', 'Additional notes', 'example', 'VIP client', 'validation', 'Optional')
    ),
    jsonb_build_array(
        jsonb_build_object('first_name', 'Sarah', 'last_name', 'Johnson', 'email', 'sarah.j@example.com', 'phone', '+1-555-0100', 'city', 'Boston', 'state', 'MA', 'zip', '02101', 'notes', 'VIP client'),
        jsonb_build_object('first_name', 'Michael', 'last_name', 'Chen', 'email', 'm.chen@example.com', 'phone', '+1-555-0101', 'city', 'Boston', 'state', 'MA', 'zip', '02102')
    )
) ON CONFLICT (entity_type, version) DO NOTHING;

-- Seed property import template
INSERT INTO import_management.import_templates (
    name, entity_type, version, csv_headers, required_fields, optional_fields, field_descriptions, example_data
) VALUES (
    'Property Import Template v1.0',
    'property',
    '1.0',
    ARRAY['address', 'owner_email', 'bedrooms', 'bathrooms', 'type', 'rent', 'available_date', 'notes'],
    ARRAY['address', 'owner_email', 'type'],
    ARRAY['bedrooms', 'bathrooms', 'rent', 'available_date', 'notes'],
    jsonb_build_object(
        'address', jsonb_build_object('description', 'Full property address', 'example', '123 Main St Apt 4B', 'validation', 'Required, unique'),
        'owner_email', jsonb_build_object('description', 'Owner email (must exist in owners)', 'example', 'sarah.j@example.com', 'validation', 'Required, must match owner'),
        'bedrooms', jsonb_build_object('description', 'Number of bedrooms', 'example', '2', 'validation', 'Optional, integer >= 0'),
        'bathrooms', jsonb_build_object('description', 'Number of bathrooms', 'example', '1', 'validation', 'Optional, decimal >= 0'),
        'type', jsonb_build_object('description', 'Property type', 'example', 'apartment', 'validation', 'Required, values: apartment, house, condo, townhouse'),
        'rent', jsonb_build_object('description', 'Monthly rent amount', 'example', '2000', 'validation', 'Optional, decimal >= 0'),
        'available_date', jsonb_build_object('description', 'Available date (YYYY-MM-DD)', 'example', '2025-01-01', 'validation', 'Optional, valid date'),
        'notes', jsonb_build_object('description', 'Additional notes', 'example', 'Recently renovated', 'validation', 'Optional')
    ),
    jsonb_build_array(
        jsonb_build_object('address', '123 Main St Apt 4B', 'owner_email', 'sarah.j@example.com', 'bedrooms', '2', 'bathrooms', '1', 'type', 'apartment', 'rent', '2000', 'available_date', '2025-01-01', 'notes', 'Recently renovated'),
        jsonb_build_object('address', '789 Oak Ave', 'owner_email', 'm.chen@example.com', 'bedrooms', '3', 'bathrooms', '2', 'type', 'house', 'rent', '3500', 'available_date', '2025-02-01')
    )
) ON CONFLICT (entity_type, version) DO NOTHING;

-- ============================================================================
-- MIGRATION 11: Performance Optimization Indexes
-- File: 20251005000011_performance_indexes.sql
-- ============================================================================

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_onboarding_state_tenant_incomplete
    ON onboarding_management.onboarding_states(tenant_id, completed_at)
    WHERE completed_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_import_job_tenant_status_created
    ON import_management.import_jobs(tenant_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_team_invitation_tenant_pending
    ON user_management.team_invitations(tenant_id, expires_at)
    WHERE status = 'pending';

-- Partial indexes for active records
CREATE INDEX IF NOT EXISTS idx_magic_link_active
    ON onboarding_management.magic_links(email, created_at DESC)
    WHERE used_at IS NULL AND expires_at > NOW();

CREATE INDEX IF NOT EXISTS idx_passkey_user_active
    ON onboarding_management.passkeys(user_id, last_used_at DESC)
    WHERE revoked_at IS NULL;

-- ============================================================================
-- ROLLBACK SCRIPT
-- File: 20251005999999_rollback_onboarding.sql
-- ============================================================================
-- WARNING: This will remove all onboarding-related data!
-- Only use in development/testing environments

-- Uncomment to execute rollback:
/*
-- Drop triggers
DROP TRIGGER IF EXISTS trg_update_onboarding_state_timestamp ON onboarding_management.onboarding_states;
DROP TRIGGER IF EXISTS trg_calculate_import_duration ON import_management.import_jobs;

-- Drop functions
DROP FUNCTION IF EXISTS onboarding_management.cleanup_expired_magic_links();
DROP FUNCTION IF EXISTS import_management.cleanup_validation_cache();
DROP FUNCTION IF EXISTS user_management.expire_team_invitations();
DROP FUNCTION IF EXISTS onboarding_management.update_onboarding_state_timestamp();
DROP FUNCTION IF EXISTS import_management.calculate_import_duration();

-- Drop views
DROP VIEW IF EXISTS onboarding_management.onboarding_funnel;
DROP VIEW IF EXISTS import_management.import_statistics;
DROP VIEW IF EXISTS user_management.team_invitation_metrics;

-- Drop tables (in reverse dependency order)
DROP TABLE IF EXISTS import_management.validation_cache;
DROP TABLE IF EXISTS import_management.import_templates;
DROP TABLE IF EXISTS import_management.import_jobs;
DROP TABLE IF EXISTS user_management.team_invitations;
DROP TABLE IF EXISTS onboarding_management.onboarding_states;
DROP TABLE IF EXISTS onboarding_management.setup_preferences;
DROP TABLE IF EXISTS onboarding_management.passkeys;
DROP TABLE IF EXISTS onboarding_management.magic_links;

-- Drop schemas
DROP SCHEMA IF EXISTS import_management CASCADE;
DROP SCHEMA IF EXISTS onboarding_management CASCADE;

-- Remove tenant fields
ALTER TABLE tenant_management.tenants
DROP COLUMN IF EXISTS agency_name,
DROP COLUMN IF EXISTS subscription_plan,
DROP COLUMN IF EXISTS plan_features,
DROP COLUMN IF EXISTS setup_completed_at,
DROP COLUMN IF EXISTS onboarding_metadata;

-- Remove user_activity enhancements
ALTER TABLE user_management.user_activity
DROP COLUMN IF EXISTS activity_category,
DROP COLUMN IF EXISTS related_user_id,
DROP COLUMN IF EXISTS related_entity_type,
DROP COLUMN IF EXISTS related_entity_id,
DROP COLUMN IF EXISTS activity_metadata;
*/

-- ============================================================================
-- END OF MIGRATIONS
-- ============================================================================

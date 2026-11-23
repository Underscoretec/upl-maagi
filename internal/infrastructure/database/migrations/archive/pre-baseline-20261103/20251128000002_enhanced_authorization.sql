-- Migration: Enhanced authorization infrastructure
-- Purpose: Add permission caching, authorization audit logging, and tenant policy overrides
-- Date: 2025-11-28
-- Related: RBAC/PBAC Alternatives Proposal - Alternative 4

-- +goose Up
-- +goose StatementBegin

-- ============================================================================
-- Permission Cache (in user_management schema - where auth tables already live)
-- ============================================================================

-- Permission cache using UNLOGGED table (fast, no WAL overhead)
-- Lives in user_management alongside users, roles, permissions tables
-- UNLOGGED tables are faster because they don't write to WAL, but data
-- is lost on crash (which is fine for a cache)
CREATE UNLOGGED TABLE IF NOT EXISTS user_management.permission_cache (
    user_id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    permissions JSONB NOT NULL,  -- Flattened permission list: [{"resource": "users", "action": "read", "scope": "tenant"}, ...]
    ui_profile VARCHAR(50) NOT NULL,  -- User's UI profile for frontend routing
    role_slugs TEXT[] NOT NULL,  -- Array of role slugs for quick lookup
    is_platform_admin BOOLEAN DEFAULT false,  -- Whether user is a platform admin (system tenant)
    expires_at TIMESTAMP NOT NULL,  -- Cache expiration time
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index for tenant-based cache invalidation
CREATE INDEX IF NOT EXISTS idx_perm_cache_tenant ON user_management.permission_cache(tenant_id);

-- Index for cache cleanup (expired entries)
CREATE INDEX IF NOT EXISTS idx_perm_cache_expires ON user_management.permission_cache(expires_at);

COMMENT ON TABLE user_management.permission_cache IS
    'UNLOGGED cache for user permissions. Rebuilt on cache miss or invalidation. Data lost on crash is acceptable.';

COMMENT ON COLUMN user_management.permission_cache.permissions IS
    'Flattened JSONB array of permissions: [{"resource": "users", "action": "read", "scope": "tenant"}, ...]';

COMMENT ON COLUMN user_management.permission_cache.ui_profile IS
    'User''s UI profile (ADMIN_DASHBOARD, AGENCY_DASHBOARD, etc.) for frontend routing decisions';

COMMENT ON COLUMN user_management.permission_cache.is_platform_admin IS
    'True if user belongs to system tenant with platform admin role - gets cross-tenant access';

-- ============================================================================
-- Authorization Audit Log (in existing audit_management schema)
-- ============================================================================

-- Uses existing audit_management schema for consistency with other audit logs
-- Tracks authorization decisions for security auditing and debugging
CREATE TABLE IF NOT EXISTS audit_management.authorization_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    resource VARCHAR(100) NOT NULL,  -- Resource type (users, properties, payments, etc.)
    action VARCHAR(50) NOT NULL,  -- Action (read, write, create, delete, etc.)
    resource_id UUID,  -- Specific resource instance (optional)
    decision VARCHAR(10) NOT NULL,  -- 'allow' or 'deny'
    reason VARCHAR(100),  -- Why the decision was made (platform_admin, role_match, tenant_mismatch, etc.)
    request_path VARCHAR(255),  -- HTTP request path for debugging
    request_method VARCHAR(10),  -- HTTP method (GET, POST, etc.)
    duration_ms INT,  -- How long the authorization check took
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index for user-specific audit queries
CREATE INDEX IF NOT EXISTS idx_authz_decisions_user ON audit_management.authorization_decisions(user_id);

-- Index for tenant-specific audit queries
CREATE INDEX IF NOT EXISTS idx_authz_decisions_tenant ON audit_management.authorization_decisions(tenant_id);

-- Index for time-based queries and cleanup
CREATE INDEX IF NOT EXISTS idx_authz_decisions_created ON audit_management.authorization_decisions(created_at);

-- Composite index for resource-action queries
CREATE INDEX IF NOT EXISTS idx_authz_decisions_resource_action ON audit_management.authorization_decisions(resource, action, created_at DESC);

COMMENT ON TABLE audit_management.authorization_decisions IS
    'Audit log of authorization decisions for security analysis and debugging';

COMMENT ON COLUMN audit_management.authorization_decisions.reason IS
    'Authorization decision reason: platform_admin, role_match, scope_match, tenant_mismatch, no_permission, etc.';

-- ============================================================================
-- Tenant Policy Overrides (in user_management schema)
-- ============================================================================

-- Allows tenants to customize default permissions with allow/deny overrides
-- These take precedence over standard role-based checks
CREATE TABLE IF NOT EXISTS user_management.tenant_policy_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    resource VARCHAR(100) NOT NULL,  -- Resource type
    action VARCHAR(50) NOT NULL,  -- Action
    effect VARCHAR(10) NOT NULL CHECK (effect IN ('allow', 'deny')),  -- Override effect
    conditions JSONB,  -- Optional conditions for the override (future ABAC support)
    priority INT DEFAULT 10,  -- Higher priority overrides lower (system: 1, tenant: 10+)
    is_active BOOLEAN DEFAULT true,  -- Whether override is currently active
    created_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, resource, action)
);

-- Index for tenant policy lookups
CREATE INDEX IF NOT EXISTS idx_tenant_policy_overrides_tenant ON user_management.tenant_policy_overrides(tenant_id) WHERE is_active = true;

COMMENT ON TABLE user_management.tenant_policy_overrides IS
    'Tenant-specific permission overrides that take precedence over role-based checks';

COMMENT ON COLUMN user_management.tenant_policy_overrides.conditions IS
    'Future ABAC support: JSON conditions like {"department_id": "123"} or {"time_range": {"start": "09:00", "end": "17:00"}}';

-- ============================================================================
-- Outbox Pattern for Cache Invalidation Events
-- ============================================================================

-- Function to insert invalidation event into messaging.event_outbox
-- Uses MAAGI's existing outbox pattern for reliable event delivery
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $$
DECLARE
    affected_user_id UUID;
    affected_tenant_id UUID;
    event_payload JSONB;
BEGIN
    -- Determine affected user_id and tenant_id based on the table
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        -- Get tenant_id from user
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.users
        WHERE id = affected_user_id;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        -- For role_permissions changes, we need to invalidate all users with this role
        -- The event handler will expand this to affected users
        affected_user_id := NULL;
        -- Get tenant_id from role
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);
    END IF;

    -- Build event payload
    event_payload := json_build_object(
        'operation', TG_OP,
        'table', TG_TABLE_NAME,
        'user_id', affected_user_id::text,
        'role_id', CASE
            WHEN TG_TABLE_NAME = 'user_roles' THEN COALESCE(NEW.role_id, OLD.role_id)::text
            WHEN TG_TABLE_NAME = 'role_permissions' THEN COALESCE(NEW.role_id, OLD.role_id)::text
            ELSE NULL
        END,
        'timestamp', NOW()
    );

    -- Insert into messaging.event_outbox (MAAGI's standard outbox table)
    -- The OutboxProcessor will poll this table and publish to NATS JetStream
    INSERT INTO messaging.event_outbox (
        id,
        tenant_id,
        aggregate_type,
        aggregate_id,
        event_type,
        event_version,
        payload,
        metadata,
        created_at,
        published_at,
        published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID), -- System tenant if unknown
        'Authorization',
        COALESCE(affected_user_id, gen_random_uuid()),
        'cache.invalidate',
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,  -- Will be set when published
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION user_management.queue_cache_invalidation() IS
    'Trigger function that inserts cache invalidation events into the outbox for NATS publishing';

-- Triggers use outbox pattern instead of direct pg_notify
-- Trigger on user_roles changes (user assigned/unassigned from role)
DROP TRIGGER IF EXISTS trg_user_roles_cache_invalidate ON user_management.user_roles;
CREATE TRIGGER trg_user_roles_cache_invalidate
AFTER INSERT OR UPDATE OR DELETE ON user_management.user_roles
FOR EACH ROW EXECUTE FUNCTION user_management.queue_cache_invalidation();

-- Trigger on role_permissions changes (role granted/revoked permission)
DROP TRIGGER IF EXISTS trg_role_permissions_cache_invalidate ON user_management.role_permissions;
CREATE TRIGGER trg_role_permissions_cache_invalidate
AFTER INSERT OR UPDATE OR DELETE ON user_management.role_permissions
FOR EACH ROW EXECUTE FUNCTION user_management.queue_cache_invalidation();

-- ============================================================================
-- Cleanup Jobs Setup (manual or pg_cron)
-- ============================================================================

-- Note: These cleanup jobs should be run periodically via application scheduler or pg_cron:
--
-- Periodic cleanup of expired cache entries (run hourly):
-- DELETE FROM user_management.permission_cache WHERE expires_at < NOW();
--
-- Periodic cleanup of old audit entries (retain 90 days, run daily):
-- DELETE FROM audit_management.authorization_decisions WHERE created_at < NOW() - INTERVAL '90 days';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop triggers first
DROP TRIGGER IF EXISTS trg_role_permissions_cache_invalidate ON user_management.role_permissions;
DROP TRIGGER IF EXISTS trg_user_roles_cache_invalidate ON user_management.user_roles;

-- Drop function
DROP FUNCTION IF EXISTS user_management.queue_cache_invalidation();

-- Drop indexes
DROP INDEX IF EXISTS audit_management.idx_authz_decisions_resource_action;
DROP INDEX IF EXISTS audit_management.idx_authz_decisions_created;
DROP INDEX IF EXISTS audit_management.idx_authz_decisions_tenant;
DROP INDEX IF EXISTS audit_management.idx_authz_decisions_user;
DROP INDEX IF EXISTS user_management.idx_tenant_policy_overrides_tenant;
DROP INDEX IF EXISTS user_management.idx_perm_cache_expires;
DROP INDEX IF EXISTS user_management.idx_perm_cache_tenant;

-- Drop tables
DROP TABLE IF EXISTS user_management.tenant_policy_overrides;
DROP TABLE IF EXISTS audit_management.authorization_decisions;
DROP TABLE IF EXISTS user_management.permission_cache;

-- +goose StatementEnd

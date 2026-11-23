-- +goose Up
-- Migration: Fix role financial permissions for account ledger access
-- Purpose: Ensure all agency-level roles have proper financial permissions
--          so admin, agency manager, and finance manager users can access
--          the account ledger endpoints (/accounts/renters, /accounts/owners)
-- Date: 2026-02-11

-- +goose StatementBegin

-- ============================================================================
-- STEP 1: Ensure wildcard financial permission exists
-- The YAML role templates reference "financial:*" but it may not exist in DB
-- ============================================================================

INSERT INTO user_management.permissions (id, slug, name, description, category, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    'financial:*',
    'Financial Full Access',
    'Full access to all financial operations',
    'financial_management',
    NOW(),
    NOW()
)
ON CONFLICT (slug) DO NOTHING;

-- Also ensure reports:view exists (used by financial reporting endpoints)
INSERT INTO user_management.permissions (id, slug, name, description, category, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    'reports:view',
    'View Reports',
    'View system reports and analytics',
    'reporting',
    NOW(),
    NOW()
)
ON CONFLICT (slug) DO NOTHING;

-- ============================================================================
-- STEP 2: Grant financial permissions to agency-level roles (ALL TENANTS)
-- This is the critical fix - ensures agency_owner, agency_admin,
-- agency_manager, and finance_manager have financial:read at minimum
-- ============================================================================

DO $$
DECLARE
    v_role RECORD;
    v_perm_id UUID;
    v_granted_count INT := 0;
BEGIN
    -- ========================================================================
    -- 2a: agency_owner and agency_admin get ALL financial permissions
    -- ========================================================================
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug IN ('agency_owner', 'agency_admin')
    LOOP
        -- Grant financial:create, financial:read, financial:update, financial:delete
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('financial:create', 'financial:read', 'financial:update', 'financial:delete', 'financial:*')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
            v_granted_count := v_granted_count + 1;
        END LOOP;

        -- Grant reports:view
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('reports:view')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;
    END LOOP;

    -- ========================================================================
    -- 2b: agency_manager gets financial:read, financial:write, reports:view
    -- ========================================================================
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'agency_manager'
    LOOP
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('financial:read', 'financial:write', 'financial:create', 'financial:update')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;

        -- Grant reports:view
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('reports:view')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;
    END LOOP;

    -- ========================================================================
    -- 2c: finance_manager gets ALL financial permissions + reports
    -- ========================================================================
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'finance_manager'
    LOOP
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('financial:create', 'financial:read', 'financial:update', 'financial:delete', 'financial:*')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;

        -- Grant reports:view
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('reports:view')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;
    END LOOP;

    -- ========================================================================
    -- 2d: property_owner gets financial:read (for viewing own account info)
    -- ========================================================================
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'property_owner'
    LOOP
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('financial:read')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;
    END LOOP;

    -- ========================================================================
    -- 2e: system_admin (per-tenant) gets all financial permissions
    -- ========================================================================
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'system_admin'
    LOOP
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN ('financial:create', 'financial:read', 'financial:update', 'financial:delete', 'financial:*', 'reports:view', 'system:admin')
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
        END LOOP;
    END LOOP;

    RAISE NOTICE 'Financial permission grants completed';
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: We don't remove permissions on rollback to avoid breaking access
-- The grants are all idempotent (ON CONFLICT DO NOTHING) so re-running is safe
-- +goose StatementEnd

-- Migration: Fix role issues and add missing demo users
-- Purpose:
--   1. Move system_admin role from Demo tenant to System tenant (bug fix)
--   2. Set property_manager organization_level to 4 (was unset)
--   3. Create Legal Manager role (new)
--   4. Create demo users for: Agency Owner, Agency Manager, Maintenance Coordinator,
--      Leasing Agent, Legal Manager
--
-- Date: 2026-03-07

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    v_system_tenant UUID := '00000000-0000-0000-0000-000000000001'; -- MAAGI System Administration
    v_demo_tenant   UUID := '550e8400-e29b-41d4-a716-446655440001'; -- MAAGI Demo Company
    v_admin_id      UUID := '550e8400-e29b-41d4-a716-446655440300'; -- admin@maagi-demo.com

    -- Deterministic IDs for new users (avoids duplicates on re-run via ON CONFLICT)
    v_agency_owner_id   UUID := '550e8400-e29b-41d4-a716-446655440310';
    v_agency_manager_id UUID := '550e8400-e29b-41d4-a716-446655440311';
    v_maint_coord_id    UUID := '550e8400-e29b-41d4-a716-446655440312';
    v_leasing_agent_id  UUID := '550e8400-e29b-41d4-a716-446655440313';
    v_legal_manager_id  UUID := '550e8400-e29b-41d4-a716-446655440314';

    -- bcrypt hash of "password123" (same as existing demo users; must be reset on production)
    v_pw_hash TEXT := '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.';

    v_role_id UUID;
BEGIN
    -- ================================================================
    -- 1. FIX: Move system_admin role to System tenant
    --    It was incorrectly created in the Demo tenant.
    -- ================================================================
    UPDATE user_management.roles
    SET tenant_id = v_system_tenant,
        updated_at = NOW()
    WHERE slug = 'system_admin'
      AND tenant_id = v_demo_tenant;

    -- ================================================================
    -- 2. FIX: Set property_manager organization_level to 4
    --    It was missed in the CASE statement of migration 20250910000007.
    -- ================================================================
    UPDATE user_management.roles
    SET organization_level = 4,
        updated_at = NOW()
    WHERE slug = 'property_manager'
      AND tenant_id = v_demo_tenant;

    -- ================================================================
    -- 3. Create Legal Manager role
    -- ================================================================
    IF NOT EXISTS (
        SELECT 1 FROM user_management.roles
        WHERE slug = 'legal_manager' AND tenant_id = v_demo_tenant
    ) THEN
        INSERT INTO user_management.roles (
            id, tenant_id, name, slug, description, is_system_role,
            category, ui_profile, organization_level, department, metadata,
            version, created_at, updated_at, created_by, updated_by
        ) VALUES (
            gen_random_uuid(), v_demo_tenant,
            'Legal Manager', 'legal_manager',
            'Oversees legal operations, contracts, and compliance',
            false, 'agency', 'agency_dashboard', 2, 'Legal',
            '{}'::jsonb,
            1, NOW(), NOW(), v_admin_id, v_admin_id
        );
    END IF;

    -- ================================================================
    -- 4. Create missing demo users
    -- ================================================================

    -- agencyowner@maagi-demo.com — Agency Owner (AGENCY_DASHBOARD)
    INSERT INTO user_management.users (
        id, tenant_id, email, password_hash, first_name, last_name,
        phone, status, preferred_language, metadata,
        version, created_at, updated_at, created_by, updated_by
    ) VALUES (
        v_agency_owner_id, v_demo_tenant, 'agencyowner@maagi-demo.com', v_pw_hash,
        'Moussa', 'Niang', '+221771234580', 'active', 'fr', '{}'::jsonb,
        1, NOW(), NOW(), v_admin_id, v_admin_id
    ) ON CONFLICT (id) DO NOTHING;

    -- agency@maagi-demo.com — Agency Manager (AGENCY_DASHBOARD)
    INSERT INTO user_management.users (
        id, tenant_id, email, password_hash, first_name, last_name,
        phone, status, preferred_language, metadata,
        version, created_at, updated_at, created_by, updated_by
    ) VALUES (
        v_agency_manager_id, v_demo_tenant, 'agency@maagi-demo.com', v_pw_hash,
        'Aissatou', 'Fall', '+221771234581', 'active', 'fr', '{}'::jsonb,
        1, NOW(), NOW(), v_admin_id, v_admin_id
    ) ON CONFLICT (id) DO NOTHING;

    -- maintenance@maagi-demo.com — Maintenance Coordinator (PROPERTY_DASHBOARD)
    INSERT INTO user_management.users (
        id, tenant_id, email, password_hash, first_name, last_name,
        phone, status, preferred_language, metadata,
        version, created_at, updated_at, created_by, updated_by
    ) VALUES (
        v_maint_coord_id, v_demo_tenant, 'maintenance@maagi-demo.com', v_pw_hash,
        'Cheikh', 'Mbaye', '+221771234582', 'active', 'fr', '{}'::jsonb,
        1, NOW(), NOW(), v_admin_id, v_admin_id
    ) ON CONFLICT (id) DO NOTHING;

    -- leasing@maagi-demo.com — Leasing Agent (AGENCY_DASHBOARD)
    INSERT INTO user_management.users (
        id, tenant_id, email, password_hash, first_name, last_name,
        phone, status, preferred_language, metadata,
        version, created_at, updated_at, created_by, updated_by
    ) VALUES (
        v_leasing_agent_id, v_demo_tenant, 'leasing@maagi-demo.com', v_pw_hash,
        'Mariama', 'Sy', '+221771234583', 'active', 'fr', '{}'::jsonb,
        1, NOW(), NOW(), v_admin_id, v_admin_id
    ) ON CONFLICT (id) DO NOTHING;

    -- legal@maagi-demo.com — Legal Manager (AGENCY_DASHBOARD)
    INSERT INTO user_management.users (
        id, tenant_id, email, password_hash, first_name, last_name,
        phone, status, preferred_language, metadata,
        version, created_at, updated_at, created_by, updated_by
    ) VALUES (
        v_legal_manager_id, v_demo_tenant, 'legal@maagi-demo.com', v_pw_hash,
        'Abdoulaye', 'Diallo', '+221771234584', 'active', 'fr', '{}'::jsonb,
        1, NOW(), NOW(), v_admin_id, v_admin_id
    ) ON CONFLICT (id) DO NOTHING;

    -- ================================================================
    -- 5. Assign roles to new users
    -- ================================================================

    -- agencyowner@maagi-demo.com → Agency Owner
    SELECT id INTO v_role_id FROM user_management.roles
    WHERE slug = 'agency_owner' AND tenant_id = v_demo_tenant LIMIT 1;
    IF v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_agency_owner_id, v_role_id, NOW(), v_admin_id)
        ON CONFLICT DO NOTHING;
        UPDATE user_management.users SET primary_role_id = v_role_id
        WHERE id = v_agency_owner_id AND primary_role_id IS NULL;
    END IF;

    -- agency@maagi-demo.com → Agency Manager
    SELECT id INTO v_role_id FROM user_management.roles
    WHERE slug = 'agency_manager' AND tenant_id = v_demo_tenant LIMIT 1;
    IF v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_agency_manager_id, v_role_id, NOW(), v_admin_id)
        ON CONFLICT DO NOTHING;
        UPDATE user_management.users SET primary_role_id = v_role_id
        WHERE id = v_agency_manager_id AND primary_role_id IS NULL;
    END IF;

    -- maintenance@maagi-demo.com → Maintenance Coordinator
    SELECT id INTO v_role_id FROM user_management.roles
    WHERE slug = 'maintenance_coordinator' AND tenant_id = v_demo_tenant LIMIT 1;
    IF v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_maint_coord_id, v_role_id, NOW(), v_admin_id)
        ON CONFLICT DO NOTHING;
        UPDATE user_management.users SET primary_role_id = v_role_id
        WHERE id = v_maint_coord_id AND primary_role_id IS NULL;
    END IF;

    -- leasing@maagi-demo.com → Leasing Agent
    SELECT id INTO v_role_id FROM user_management.roles
    WHERE slug = 'leasing_agent' AND tenant_id = v_demo_tenant LIMIT 1;
    IF v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_leasing_agent_id, v_role_id, NOW(), v_admin_id)
        ON CONFLICT DO NOTHING;
        UPDATE user_management.users SET primary_role_id = v_role_id
        WHERE id = v_leasing_agent_id AND primary_role_id IS NULL;
    END IF;

    -- legal@maagi-demo.com → Legal Manager
    SELECT id INTO v_role_id FROM user_management.roles
    WHERE slug = 'legal_manager' AND tenant_id = v_demo_tenant LIMIT 1;
    IF v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_legal_manager_id, v_role_id, NOW(), v_admin_id)
        ON CONFLICT DO NOTHING;
        UPDATE user_management.users SET primary_role_id = v_role_id
        WHERE id = v_legal_manager_id AND primary_role_id IS NULL;
    END IF;

    RAISE NOTICE 'Migration complete: role fixes applied, 5 demo users created';
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
DECLARE
    v_demo_tenant   UUID := '550e8400-e29b-41d4-a716-446655440001';
    v_system_tenant UUID := '00000000-0000-0000-0000-000000000001';
BEGIN
    -- Remove user_roles for the new users
    DELETE FROM user_management.user_roles
    WHERE user_id IN (
        '550e8400-e29b-41d4-a716-446655440310',
        '550e8400-e29b-41d4-a716-446655440311',
        '550e8400-e29b-41d4-a716-446655440312',
        '550e8400-e29b-41d4-a716-446655440313',
        '550e8400-e29b-41d4-a716-446655440314'
    );

    -- Remove users
    DELETE FROM user_management.users
    WHERE id IN (
        '550e8400-e29b-41d4-a716-446655440310',
        '550e8400-e29b-41d4-a716-446655440311',
        '550e8400-e29b-41d4-a716-446655440312',
        '550e8400-e29b-41d4-a716-446655440313',
        '550e8400-e29b-41d4-a716-446655440314'
    );

    -- Remove Legal Manager role
    DELETE FROM user_management.roles
    WHERE slug = 'legal_manager' AND tenant_id = v_demo_tenant;

    -- Revert property_manager org level (set back to NULL/default)
    UPDATE user_management.roles
    SET organization_level = NULL,
        updated_at = NOW()
    WHERE slug = 'property_manager'
      AND tenant_id = v_demo_tenant;

    -- Move system_admin role back to Demo tenant
    UPDATE user_management.roles
    SET tenant_id = v_demo_tenant,
        updated_at = NOW()
    WHERE slug = 'system_admin'
      AND tenant_id = v_system_tenant;
END $$;
-- +goose StatementEnd

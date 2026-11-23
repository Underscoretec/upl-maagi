-- +goose Up
-- Migration: Fix admin user tenant assignment and create proper role hierarchy
-- Purpose: Align user tenants with role semantics and create Agency Administrator role
-- Date: 2025-10-21
--
-- Changes:
-- 1. Create Agency Administrator role for MAAGI Demo Company
-- 2. Create sysadmin@maagi.com user in system tenant
-- 3. Assign Platform Administrator role to sysadmin@maagi.com
-- 4. Remove Platform Administrator role from admin@maagi-demo.com
-- 5. Assign Agency Administrator role to admin@maagi-demo.com

-- =============================================================================
-- STEP 1: Get or Create Agency Administrator Role for MAAGI Demo Company
-- =============================================================================

-- Note: agency_admin role already exists for this tenant from previous migrations
-- We'll use the existing role instead of creating a new one
-- The existing role ID is: 2d6b1684-bb49-4d72-b79b-a7bcf2964db6

-- +goose StatementBegin
-- Update the existing agency_admin role to ensure it has the correct settings
UPDATE user_management.roles
SET
    name = 'Agency Administrator',
    description = 'Full administrative access for agency operations, user management, and business settings',
    ui_profile = 'agency_dashboard',
    organization_level = 2,
    updated_at = NOW()
WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'
  AND slug = 'agency_admin';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE user_management.roles IS 'Stores role definitions with tenant ownership and system role flags';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN user_management.roles.tenant_id IS 'Tenant that owns this role definition (system tenant for shared roles)';
-- +goose StatementEnd

-- =============================================================================
-- STEP 2: Assign Permissions to Agency Administrator Role
-- =============================================================================

-- Assign all user management permissions
-- Get the agency_admin role ID for MAAGI Demo Company
-- +goose StatementBegin
DO $$
DECLARE
    v_role_id UUID;
BEGIN
    -- Get the existing agency_admin role ID
    SELECT id INTO v_role_id
    FROM user_management.roles
    WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'
      AND slug = 'agency_admin'
    LIMIT 1;

    -- Assign all user management permissions
    INSERT INTO user_management.role_permissions (role_id, permission_id)
    SELECT v_role_id, p.id
    FROM user_management.permissions p
    WHERE p.slug IN ('users:create', 'users:read', 'users:update', 'users:delete')
    ON CONFLICT (role_id, permission_id) DO NOTHING;

    -- Assign all property management permissions
    INSERT INTO user_management.role_permissions (role_id, permission_id)
    SELECT v_role_id, p.id
    FROM user_management.permissions p
    WHERE p.slug IN ('properties:create', 'properties:read', 'properties:update', 'properties:delete')
    ON CONFLICT (role_id, permission_id) DO NOTHING;

    -- Assign all listing permissions
    INSERT INTO user_management.role_permissions (role_id, permission_id)
    SELECT v_role_id, p.id
    FROM user_management.permissions p
    WHERE p.slug IN ('listings:create', 'listings:read', 'listings:update', 'listings:delete')
    ON CONFLICT (role_id, permission_id) DO NOTHING;

    -- Assign all financial management permissions
    INSERT INTO user_management.role_permissions (role_id, permission_id)
    SELECT v_role_id, p.id
    FROM user_management.permissions p
    WHERE p.slug IN ('financial:create', 'financial:read', 'financial:update', 'financial:delete')
    ON CONFLICT (role_id, permission_id) DO NOTHING;
END $$;
-- +goose StatementEnd

-- =============================================================================
-- STEP 3: Create sysadmin@maagi.com User in System Tenant
-- =============================================================================

-- +goose StatementBegin
INSERT INTO user_management.users (
    id,
    tenant_id,
    email,
    password_hash,
    first_name,
    last_name,
    phone,
    status,
    preferred_language,
    metadata,
    email_verified_at,
    version,
    created_at,
    updated_at,
    created_by,
    updated_by
) VALUES (
    'b0000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000001', -- System tenant
    'sysadmin@maagi.com',
    '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', -- password123
    'System',
    'Administrator',
    '+221771111111',
    'active',
    'en',
    '{"role": "Platform Administrator", "description": "MAAGI platform system administrator"}',
    NOW(),
    1,
    NOW(),
    NOW(),
    '00000000-0000-0000-0000-000000000000',
    '00000000-0000-0000-0000-000000000000'
) ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE user_management.users IS 'Stores user accounts with tenant membership and authentication details';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN user_management.users.tenant_id IS 'Tenant this user belongs to (defines data access scope)';
-- +goose StatementEnd

-- =============================================================================
-- STEP 4: Assign Platform Administrator Role to sysadmin@maagi.com
-- =============================================================================

-- +goose StatementBegin
INSERT INTO user_management.user_roles (
    user_id,
    role_id,
    assigned_at,
    assigned_by
) VALUES (
    'b0000000-0000-0000-0000-000000000001', -- sysadmin@maagi.com
    'a0000000-0000-0000-0000-000000000001', -- Platform Administrator role
    NOW(),
    '00000000-0000-0000-0000-000000000000'
) ON CONFLICT (user_id, role_id) DO NOTHING;
-- +goose StatementEnd

-- =============================================================================
-- STEP 5: Remove Platform Administrator Role from admin@maagi-demo.com
-- =============================================================================

-- +goose StatementBegin
DELETE FROM user_management.user_roles
WHERE user_id = '550e8400-e29b-41d4-a716-446655440300' -- admin@maagi-demo.com
  AND role_id = 'a0000000-0000-0000-0000-000000000001'; -- Platform Administrator
-- +goose StatementEnd

-- =============================================================================
-- STEP 6: Assign Agency Administrator Role to admin@maagi-demo.com
-- =============================================================================

-- +goose StatementBegin
DO $$
DECLARE
    v_role_id UUID;
BEGIN
    -- Get the agency_admin role ID for MAAGI Demo Company
    SELECT id INTO v_role_id
    FROM user_management.roles
    WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'
      AND slug = 'agency_admin'
    LIMIT 1;

    -- Assign the role to admin@maagi-demo.com
    INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
    VALUES (
        '550e8400-e29b-41d4-a716-446655440300',
        v_role_id,
        NOW(),
        '00000000-0000-0000-0000-000000000000'
    )
    ON CONFLICT (user_id, role_id) DO NOTHING;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE user_management.users
SET
    metadata = jsonb_set(
        COALESCE(metadata, '{}')::jsonb,
        '{role}',
        '"Agency Administrator"'
    ),
    updated_at = NOW()
WHERE email = 'admin@maagi-demo.com';
-- +goose StatementEnd

-- =============================================================================
-- STEP 7: Add Validation Comments and Documentation
-- =============================================================================

-- +goose StatementBegin
COMMENT ON COLUMN user_management.roles.is_system_role IS 'TRUE if owned by system tenant and can be assigned across tenants';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE user_management.user_roles IS 'Junction table assigning roles to users - validate tenant alignment';
-- +goose StatementEnd

-- +goose StatementBegin
-- Create a validation function to ensure proper user-role assignments
CREATE OR REPLACE FUNCTION user_management.validate_user_role_assignment()
RETURNS TRIGGER AS $$
DECLARE
    v_user_tenant_id UUID;
    v_role_tenant_id UUID;
    v_is_system_role BOOLEAN;
    v_role_category VARCHAR(50);
BEGIN
    -- Get user's tenant
    SELECT tenant_id INTO v_user_tenant_id
    FROM user_management.users
    WHERE id = NEW.user_id;

    -- Get role's tenant and system flag
    SELECT tenant_id, is_system_role, category
    INTO v_role_tenant_id, v_is_system_role, v_role_category
    FROM user_management.roles
    WHERE id = NEW.role_id;

    -- Validation Rule 1: System roles should only go to system tenant users
    IF v_is_system_role = TRUE AND v_role_category = 'system' THEN
        IF v_user_tenant_id != '00000000-0000-0000-0000-000000000001' THEN
            RAISE WARNING 'System role assigned to non-system tenant user. User: %, Role: %',
                NEW.user_id, NEW.role_id;
            -- Note: Using WARNING instead of EXCEPTION to allow flexibility during migration
        END IF;
    END IF;

    -- Validation Rule 2: Regular tenant roles should match user tenant
    IF v_is_system_role = FALSE OR v_is_system_role IS NULL THEN
        IF v_role_tenant_id != v_user_tenant_id THEN
            RAISE WARNING 'Tenant role assigned to user from different tenant. User tenant: %, Role tenant: %',
                v_user_tenant_id, v_role_tenant_id;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create trigger to validate role assignments
DROP TRIGGER IF EXISTS trg_validate_user_role_assignment ON user_management.user_roles;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER trg_validate_user_role_assignment
    BEFORE INSERT OR UPDATE ON user_management.user_roles
    FOR EACH ROW
    EXECUTE FUNCTION user_management.validate_user_role_assignment();
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON FUNCTION user_management.validate_user_role_assignment() IS 'Validates that user-role assignments follow tenant alignment rules';
-- +goose StatementEnd

-- =============================================================================
-- VERIFICATION QUERIES (for manual testing after migration)
-- =============================================================================

-- These queries can be run manually to verify the migration succeeded:
--
-- 1. Verify sysadmin@maagi.com exists in system tenant:
-- SELECT u.email, u.tenant_id, o.name as organization
-- FROM user_management.users u
-- JOIN tenant.organizations o ON u.tenant_id = o.id
-- WHERE u.email = 'sysadmin@maagi.com';
--
-- 2. Verify admin@maagi-demo.com has Agency Administrator role:
-- SELECT u.email, r.name as role_name, r.category, r.tenant_id
-- FROM user_management.users u
-- JOIN user_management.user_roles ur ON u.id = ur.user_id
-- JOIN user_management.roles r ON ur.role_id = r.id
-- WHERE u.email = 'admin@maagi-demo.com';
--
-- 3. Verify sysadmin@maagi.com has Platform Administrator role:
-- SELECT u.email, r.name as role_name, r.category, r.is_system_role
-- FROM user_management.users u
-- JOIN user_management.user_roles ur ON u.id = ur.user_id
-- JOIN user_management.roles r ON ur.role_id = r.id
-- WHERE u.email = 'sysadmin@maagi.com';
--
-- 4. Verify Agency Administrator role has correct permissions:
-- SELECT r.name as role_name, p.slug as permission_slug, p.category
-- FROM user_management.roles r
-- JOIN user_management.role_permissions rp ON r.id = rp.role_id
-- JOIN user_management.permissions p ON rp.permission_id = p.id
-- WHERE r.slug = 'agency_admin'
-- ORDER BY p.category, p.slug;

-- +goose Down
-- +goose StatementBegin
-- Drop validation trigger and function
DROP TRIGGER IF EXISTS trg_validate_user_role_assignment ON user_management.user_roles;
-- +goose StatementEnd

-- +goose StatementBegin
DROP FUNCTION IF EXISTS user_management.validate_user_role_assignment();
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE
    v_role_id UUID;
BEGIN
    -- Get the agency_admin role ID
    SELECT id INTO v_role_id
    FROM user_management.roles
    WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'
      AND slug = 'agency_admin'
    LIMIT 1;

    -- Revert admin@maagi-demo.com from Agency Administrator
    DELETE FROM user_management.user_roles
    WHERE user_id = '550e8400-e29b-41d4-a716-446655440300'
      AND role_id = v_role_id;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
VALUES (
    '550e8400-e29b-41d4-a716-446655440300',
    'a0000000-0000-0000-0000-000000000001',
    NOW(),
    '00000000-0000-0000-0000-000000000000'
) ON CONFLICT (user_id, role_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove sysadmin user
DELETE FROM user_management.user_roles
WHERE user_id = 'b0000000-0000-0000-0000-000000000001';
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM user_management.users
WHERE id = 'b0000000-0000-0000-0000-000000000001';
-- +goose StatementEnd

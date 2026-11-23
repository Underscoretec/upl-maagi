-- Migration: Create System Admin Role and Permissions
-- Purpose: Set up system-level role for platform administrators with cross-tenant access
-- Date: 2025-09-30

-- +goose Up
-- +goose StatementBegin

-- Step 1: Create system-level permissions for platform administration
INSERT INTO user_management.permissions (
    id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    tenant_id,
    name,
    slug,
    description,
    category,
    scope
) VALUES
    -- Tenant Management Permissions
    (
        'a0000000-0000-0000-0000-000000000100',
        NOW(),
        NOW(),
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000001',
        'Manage Tenants',
        'tenants:manage',
        'Create, update, and manage all tenants',
        'system_admin',
        'all'
    ),
    -- Cross-Tenant Access Permissions
    (
        'a0000000-0000-0000-0000-000000000101',
        NOW(),
        NOW(),
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000001',
        'Manage Cross-Tenant Access',
        'cross_tenant_access:manage',
        'Grant and revoke cross-tenant access for system administrators',
        'system_admin',
        'all'
    ),
    -- System Configuration Permissions
    (
        'a0000000-0000-0000-0000-000000000102',
        NOW(),
        NOW(),
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000001',
        'System Configuration',
        'system:configure',
        'Configure system-wide settings and features',
        'system_admin',
        'all'
    ),
    -- System User Management
    (
        'a0000000-0000-0000-0000-000000000103',
        NOW(),
        NOW(),
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000001',
        'Manage System Administrators',
        'system_users:manage',
        'Create and manage system administrator accounts',
        'system_admin',
        'all'
    ),
    -- Platform Monitoring
    (
        'a0000000-0000-0000-0000-000000000104',
        NOW(),
        NOW(),
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000000',
        '00000000-0000-0000-0000-000000000001',
        'Platform Monitoring',
        'platform:monitor',
        'Access platform metrics, logs, and monitoring tools',
        'system_admin',
        'all'
    )
ON CONFLICT (id) DO NOTHING;

-- Step 2: Create Platform Administrator role in system tenant
INSERT INTO user_management.roles (
    id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    tenant_id,
    version,
    name,
    slug,
    description,
    is_system_role,
    category,
    ui_profile,
    organization_level,
    metadata
) VALUES (
    'a0000000-0000-0000-0000-000000000001',
    NOW(),
    NOW(),
    '00000000-0000-0000-0000-000000000000',
    '00000000-0000-0000-0000-000000000000',
    '00000000-0000-0000-0000-000000000001',
    0,
    'Platform Administrator',
    'platform_admin',
    'Full platform administration with cross-tenant access capabilities',
    true,
    'system',
    'admin_dashboard',
    1,
    '{}'::jsonb
)
ON CONFLICT (id) DO NOTHING;

-- Step 3: Assign permissions to Platform Administrator role
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT
    'a0000000-0000-0000-0000-000000000001',
    id
FROM user_management.permissions
WHERE tenant_id = '00000000-0000-0000-0000-000000000001'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Step 4: Update admin@maagi-demo.com user to use the new system role
-- First, remove old agency tenant role assignment
DELETE FROM user_management.user_roles
WHERE user_id = '550e8400-e29b-41d4-a716-446655440300'
  AND role_id = '550e8400-e29b-41d4-a716-446655440200';

-- Then, assign the new Platform Administrator role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
VALUES (
    '550e8400-e29b-41d4-a716-446655440300',
    'a0000000-0000-0000-0000-000000000001',
    NOW(),
    '00000000-0000-0000-0000-000000000000'
)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Remove role assignment
DELETE FROM user_management.user_roles
WHERE user_id = '550e8400-e29b-41d4-a716-446655440300'
  AND role_id = 'a0000000-0000-0000-0000-000000000001';

-- Restore old role assignment
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
VALUES (
    '550e8400-e29b-41d4-a716-446655440300',
    '550e8400-e29b-41d4-a716-446655440200',
    NOW(),
    '00000000-0000-0000-0000-000000000000'
)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Remove role permissions
DELETE FROM user_management.role_permissions
WHERE role_id = 'a0000000-0000-0000-0000-000000000001';

-- Remove role
DELETE FROM user_management.roles
WHERE id = 'a0000000-0000-0000-0000-000000000001';

-- Remove permissions
DELETE FROM user_management.permissions
WHERE id IN (
    'a0000000-0000-0000-0000-000000000100',
    'a0000000-0000-0000-0000-000000000101',
    'a0000000-0000-0000-0000-000000000102',
    'a0000000-0000-0000-0000-000000000103',
    'a0000000-0000-0000-0000-000000000104'
);

-- +goose StatementEnd


-- +goose Up
-- Migration: Add tenants.read permission
-- Purpose: Add read-only access permission for tenant information to enable non-sensitive tenant overview access
-- Date: 2025-10-02

-- +goose StatementBegin
-- Insert tenants.read permission if it doesn't already exist
INSERT INTO user_management.permissions (id, name, slug, description, category, scope, created_at, updated_at)
SELECT
    gen_random_uuid(),
    'View Tenants',
    'tenants:read',
    'View tenant information',
    'system',
    'all',
    NOW(),
    NOW()
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.permissions
    WHERE slug = 'tenants:read'
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign tenants.read permission to System Admin role
DO $$
DECLARE
    v_permission_id UUID;
    v_role_id UUID;
BEGIN
    -- Get the tenants.read permission ID
    SELECT id INTO v_permission_id
    FROM user_management.permissions
    WHERE slug = 'tenants:read';

    -- Get the System Admin role ID (slug: 'platform_admin')
    SELECT id INTO v_role_id
    FROM user_management.roles
    WHERE slug = 'platform_admin';

    -- Insert role-permission mapping if both exist and mapping doesn't exist
    IF v_permission_id IS NOT NULL AND v_role_id IS NOT NULL THEN
        INSERT INTO user_management.role_permissions (role_id, permission_id)
        SELECT v_role_id, v_permission_id
        WHERE NOT EXISTS (
            SELECT 1 FROM user_management.role_permissions
            WHERE role_id = v_role_id AND permission_id = v_permission_id
        );
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN user_management.permissions.name IS 'Permission identifier in resource.action format (e.g., tenants.read, tenants.manage)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove role-permission mapping for tenants.read
DELETE FROM user_management.role_permissions
WHERE permission_id IN (
    SELECT id FROM user_management.permissions WHERE slug = 'tenants:read'
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove tenants.read permission
DELETE FROM user_management.permissions WHERE slug = 'tenants:read';
-- +goose StatementEnd

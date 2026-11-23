-- Migration: Fix owner users primary_role_id
-- Purpose: Ensure all property owner users have their primary_role_id set correctly
-- Date: 2025-10-22
-- +goose Up

-- Update users who have property_owner role but no primary_role_id set
UPDATE user_management.users u
SET primary_role_id = (
    SELECT r.id
    FROM user_management.user_roles ur
    JOIN user_management.roles r ON ur.role_id = r.id
    WHERE ur.user_id = u.id
    AND r.slug = 'property_owner'
    LIMIT 1
)
WHERE u.primary_role_id IS NULL
AND EXISTS (
    SELECT 1
    FROM user_management.user_roles ur
    JOIN user_management.roles r ON ur.role_id = r.id
    WHERE ur.user_id = u.id
    AND r.slug = 'property_owner'
);

-- Add comment for documentation
COMMENT ON COLUMN user_management.users.primary_role_id IS 'Primary role ID determines the UI profile/dashboard shown to the user on login. Must match one of the roles assigned in user_roles table.';

-- +goose Down

-- Rollback: Set primary_role_id back to NULL for property owners
-- Note: This is a destructive operation and should only be used in development
UPDATE user_management.users u
SET primary_role_id = NULL
WHERE EXISTS (
    SELECT 1
    FROM user_management.user_roles ur
    JOIN user_management.roles r ON ur.role_id = r.id
    WHERE ur.user_id = u.id
    AND r.slug = 'property_owner'
    AND u.primary_role_id = r.id
);

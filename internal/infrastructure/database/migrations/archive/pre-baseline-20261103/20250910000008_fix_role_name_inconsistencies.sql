-- +goose Up
-- +goose StatementBegin

-- ====================================================================
-- ROLE NAME INCONSISTENCIES FIX
-- Date: 2025-09-10
-- Description: Fix role name and slug inconsistencies as requested:
--              1. "System Administrator" → "System Admin" (keeping slug system_admin)
--              2. slug "agency_administrator" → "agency_admin"
-- ====================================================================

-- Step 1: Update System Administrator role name to System Admin
UPDATE user_management.roles 
SET name = 'System Admin',
    updated_at = now()
WHERE slug = 'system_admin' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 2: Update agency_administrator slug to agency_admin and ensure consistent naming
UPDATE user_management.roles 
SET slug = 'agency_admin',
    name = 'Agency Admin',
    updated_at = now()
WHERE slug = 'agency_administrator' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 3: Update any user_roles references to the new agency_admin slug
-- (This handles the case where user_roles table references the old slug)
UPDATE user_management.user_roles 
SET role_id = (
    SELECT id FROM user_management.roles 
    WHERE slug = 'agency_admin' 
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid 
    LIMIT 1
)
WHERE role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug = 'agency_administrator'
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
);

-- Step 4: Update any primary_role_id references to the new agency_admin slug
UPDATE user_management.users 
SET primary_role_id = (
    SELECT id FROM user_management.roles 
    WHERE slug = 'agency_admin' 
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid 
    LIMIT 1
),
updated_at = now()
WHERE primary_role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug = 'agency_administrator'
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
);

-- Step 5: Clean up any duplicate agency_administrator roles that might exist
DELETE FROM user_management.roles 
WHERE slug = 'agency_administrator' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
AND id NOT IN (
    SELECT DISTINCT role_id FROM user_management.user_roles
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Restore original naming

-- Restore System Administrator name
UPDATE user_management.roles 
SET name = 'System Administrator',
    updated_at = now()
WHERE slug = 'system_admin' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Restore agency_administrator slug
UPDATE user_management.roles 
SET slug = 'agency_administrator',
    name = 'Agency Administrator',
    updated_at = now()
WHERE slug = 'agency_admin' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- +goose StatementEnd
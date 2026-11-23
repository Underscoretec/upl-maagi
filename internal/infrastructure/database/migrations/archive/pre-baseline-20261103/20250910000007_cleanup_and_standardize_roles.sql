-- +goose Up
-- +goose StatementBegin

-- ====================================================================
-- ROLE CLEANUP AND STANDARDIZATION
-- Date: 2025-09-10
-- Description: Clean up redundant roles and standardize names per proposal
--              Remove: redundant "System Administrator" (system_administrator)
--              Update: "tenant" -> "renter", "Agency Administrator" -> "Agency Admin"
--              Add: missing "Agency Owner" role
-- ====================================================================

-- Step 1: Migrate users who only have system_administrator to system_admin
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT DISTINCT 
    ur.user_id,
    r_system_admin.id,
    ur.assigned_at,
    ur.assigned_by
FROM user_management.user_roles ur
JOIN user_management.roles r_system_administrator ON ur.role_id = r_system_administrator.id
JOIN user_management.roles r_system_admin ON r_system_admin.slug = 'system_admin' 
    AND r_system_admin.tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
WHERE r_system_administrator.slug = 'system_administrator'
    AND r_system_administrator.tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
    AND NOT EXISTS (
        SELECT 1 FROM user_management.user_roles ur2
        JOIN user_management.roles r2 ON ur2.role_id = r2.id
        WHERE ur2.user_id = ur.user_id 
            AND r2.slug = 'system_admin'
            AND r2.tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
    )
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Step 1b: Remove all system_administrator role assignments
DELETE FROM user_management.user_roles 
WHERE role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug = 'system_administrator'
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
);

-- Step 2: Update primary role assignments from redundant role
UPDATE user_management.users 
SET primary_role_id = (
    SELECT id FROM user_management.roles 
    WHERE slug = 'system_admin' 
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
    LIMIT 1
),
updated_at = now()
WHERE primary_role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug = 'system_administrator'
    AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid
);

-- Step 3: Remove redundant "System Administrator" role
DELETE FROM user_management.roles 
WHERE slug = 'system_administrator' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 4: Update "System Admin" to be "System Administrator" (correct name per proposal)
UPDATE user_management.roles 
SET name = 'System Administrator',
    description = 'Full platform control',
    updated_at = now()
WHERE slug = 'system_admin' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 5: Update "tenant" role to "renter" per proposal
UPDATE user_management.roles 
SET name = 'Renter',
    slug = 'renter',
    description = 'Property renter and residential tenant access',
    ui_profile = 'renter_portal',
    metadata = '{"legacy_user_type": "tenant"}'::jsonb,
    updated_at = now()
WHERE slug = 'tenant' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 6: Update "Agency Administrator" to "Agency Admin" per proposal
UPDATE user_management.roles 
SET name = 'Agency Admin',
    description = 'Agency administration and management',
    updated_at = now()
WHERE slug = 'agency_administrator' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 7: Add missing "Agency Owner" role (critical for hierarchy)
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata, 
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Agency Owner', 
    'agency_owner', 
    'Strategic oversight, full agency control', 
    true,
    'agency',
    'agency_dashboard',
    1,
    'Executive',
    '{}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Step 8: Update role hierarchy to reflect proper organization levels per proposal
-- System Administrator (level 0) -> Agency Owner (level 1) -> Agency Admin (level 2)
UPDATE user_management.roles 
SET organization_level = CASE slug
    WHEN 'system_admin' THEN 0          -- Platform level
    WHEN 'agency_owner' THEN 1          -- Organization level  
    WHEN 'agency_administrator' THEN 2  -- Department level
    WHEN 'agency_manager' THEN 3        -- Individual level
    WHEN 'property_agent' THEN 4        -- Individual level
    WHEN 'property_owner' THEN 5        -- External level
    WHEN 'renter' THEN 6                -- External level
    ELSE organization_level
END,
updated_at = now()
WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Step 9: Add Finance Manager role if it doesn't exist (mentioned in migration plan)
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata, 
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Finance Manager', 
    'finance_manager', 
    'Oversees all financial operations', 
    true,
    'agency',
    'financial_dashboard',
    2,
    'Finance',
    '{}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Step 10: Ensure all roles have proper UI profiles per proposal
UPDATE user_management.roles 
SET ui_profile = CASE slug
    WHEN 'system_admin' THEN 'admin_dashboard'
    WHEN 'agency_owner' THEN 'agency_dashboard'  
    WHEN 'agency_administrator' THEN 'agency_dashboard'
    WHEN 'agency_manager' THEN 'agency_dashboard'
    WHEN 'property_agent' THEN 'property_dashboard'
    WHEN 'property_owner' THEN 'owner_portal'
    WHEN 'renter' THEN 'renter_portal'
    WHEN 'finance_manager' THEN 'financial_dashboard'
    ELSE ui_profile
END,
updated_at = now()
WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Restore original role structure

-- Restore "tenant" role name and slug
UPDATE user_management.roles 
SET name = 'Tenant',
    slug = 'tenant',
    description = 'Property renter and tenant access',
    ui_profile = 'renter_portal',
    metadata = '{"legacy_user_type": "tenant"}'::jsonb,
    updated_at = now()
WHERE slug = 'renter' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Restore "Agency Administrator" name
UPDATE user_management.roles 
SET name = 'Agency Administrator',
    updated_at = now()
WHERE slug = 'agency_administrator' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Remove Agency Owner role
DELETE FROM user_management.roles 
WHERE slug = 'agency_owner' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- Restore System Admin name
UPDATE user_management.roles 
SET name = 'System Admin',
    updated_at = now()
WHERE slug = 'system_admin' 
AND tenant_id = '550e8400-e29b-41d4-a716-446655440001'::uuid;

-- +goose StatementEnd
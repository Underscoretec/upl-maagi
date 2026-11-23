-- +goose Up
-- +goose StatementBegin

-- ====================================================================
-- USERTYPE TO ROLE MIGRATION
-- Date: 2025-09-10
-- Description: Migrates existing users from UserType system to unified roles
--              Creates default roles if they don't exist and assigns them to users
-- ====================================================================

-- Step 1: Create default roles if they don't exist (using existing permission format)
-- We'll create roles that match the existing UserType functionality

-- System Administrator Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata, 
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid, -- Default tenant
    'System Administrator', 
    'system_administrator', 
    'Full system access and administration', 
    true,
    'system',
    'admin_dashboard',
    1,
    'Administration',
    '{"legacy_user_type": "system_admin"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Agency Administrator Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata,
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Agency Administrator', 
    'agency_administrator', 
    'Agency administration and management', 
    false,
    'agency',
    'agency_dashboard',
    2,
    'Management',
    '{"legacy_user_type": "agency_admin"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Agency Manager Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata,
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Agency Manager', 
    'agency_manager', 
    'Agency operations management', 
    false,
    'agency',
    'agency_dashboard',
    3,
    'Operations',
    '{"legacy_user_type": "agency_manager"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Property Agent Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata,
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Property Agent', 
    'property_agent', 
    'Property leasing and management agent', 
    false,
    'agency',
    'property_dashboard',
    4,
    'Leasing',
    '{"legacy_user_type": "agent"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Property Owner Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata,
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Property Owner', 
    'property_owner', 
    'Property ownership and portfolio management', 
    false,
    'external',
    'owner_portal',
    5,
    'Ownership',
    '{"legacy_user_type": "owner"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Tenant/Renter Role
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata,
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Tenant', 
    'tenant', 
    'Property renter and tenant access', 
    false,
    'external',
    'renter_portal',
    6,
    'Tenancy',
    '{"legacy_user_type": "tenant"}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;

-- Step 2: Assign roles to existing users based on their user_type
-- This creates the user_roles relationships

-- System Admins
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'system_admin' 
  AND r.slug = 'system_administrator'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Agency Admins
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'agency_admin' 
  AND r.slug = 'agency_administrator'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Agency Managers
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'agency_manager' 
  AND r.slug = 'agency_manager'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Agents
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'agent' 
  AND r.slug = 'property_agent'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Owners
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'owner' 
  AND r.slug = 'property_owner'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Tenants
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'tenant' 
  AND r.slug = 'tenant'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Finance Managers (custom user type)
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
SELECT 
    u.id as user_id,
    r.id as role_id,
    now() as assigned_at,
    u.created_by as assigned_by
FROM user_management.users u
CROSS JOIN user_management.roles r
WHERE u.user_type = 'finance_manager' 
  AND r.slug = 'finance_manager'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.user_roles ur 
    WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- Step 3: Set primary roles for all users based on their user_type
UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'system_admin' 
  AND r.slug = 'system_administrator'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'agency_admin' 
  AND r.slug = 'agency_administrator'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'agency_manager' 
  AND r.slug = 'agency_manager'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'agent' 
  AND r.slug = 'property_agent'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'owner' 
  AND r.slug = 'property_owner'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'tenant' 
  AND r.slug = 'tenant'
  AND users.primary_role_id IS NULL;

UPDATE user_management.users 
SET primary_role_id = r.id,
    updated_at = now()
FROM user_management.roles r
WHERE users.user_type = 'finance_manager' 
  AND r.slug = 'finance_manager'
  AND users.primary_role_id IS NULL;

-- Step 4: Create a backup of user_type values in metadata for safety
UPDATE user_management.users 
SET metadata = COALESCE(metadata, '{}'::jsonb) || jsonb_build_object('legacy_user_type', user_type),
    updated_at = now()
WHERE metadata IS NULL 
   OR NOT metadata ? 'legacy_user_type';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Remove the role assignments and primary role settings
-- But keep the roles themselves as they might be used by other users

-- Remove primary role assignments that were set by this migration
UPDATE user_management.users 
SET primary_role_id = NULL,
    updated_at = now()
WHERE primary_role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug IN ('system_administrator', 'agency_administrator', 'agency_manager', 'property_agent', 'property_owner', 'tenant')
);

-- Remove user-role assignments created by this migration
DELETE FROM user_management.user_roles 
WHERE role_id IN (
    SELECT id FROM user_management.roles 
    WHERE slug IN ('system_administrator', 'agency_administrator', 'agency_manager', 'property_agent', 'property_owner', 'tenant')
    AND metadata ? 'legacy_user_type'
);

-- Remove the metadata backup
UPDATE user_management.users 
SET metadata = metadata - 'legacy_user_type',
    updated_at = now()
WHERE metadata ? 'legacy_user_type';

-- Optionally remove the roles created by this migration (only if they have the legacy metadata)
DELETE FROM user_management.roles 
WHERE slug IN ('system_administrator', 'agency_administrator', 'agency_manager', 'property_agent', 'property_owner', 'tenant')
  AND metadata ? 'legacy_user_type';

-- +goose StatementEnd
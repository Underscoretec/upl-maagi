-- +goose Up
-- +goose StatementBegin
-- =====================================================
-- Add Tenant Role Migration
-- =====================================================
-- This migration adds the missing 'Tenant' role for renter users
-- and assigns it to the existing tenant01@maagi-demo.com user
-- =====================================================

-- Insert the missing Tenant role
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, created_at, updated_at, created_by, updated_by) VALUES
('550e8400-e29b-41d4-a716-446655440204', '550e8400-e29b-41d4-a716-446655440001', 'Tenant', 'tenant', 'Renter/tenant user who can view their lease information and submit maintenance requests', false, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (id) DO NOTHING;

-- Assign the Tenant role to tenant01@maagi-demo.com user
DO $$
DECLARE
    v_user_id UUID;
    v_role_id UUID := '550e8400-e29b-41d4-a716-446655440204';
BEGIN
    -- Get the user ID for tenant01@maagi-demo.com
    SELECT id INTO v_user_id 
    FROM user_management.users 
    WHERE email = 'tenant01@maagi-demo.com';
    
    -- If user exists, assign the tenant role
    IF v_user_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_user_id, v_role_id, NOW(), '550e8400-e29b-41d4-a716-446655440001')
        ON CONFLICT (user_id, role_id) DO NOTHING;
        
        RAISE NOTICE 'Assigned Tenant role to user: %', v_user_id;
    ELSE
        RAISE NOTICE 'User tenant01@maagi-demo.com not found';
    END IF;
END $$;

-- Grant basic permissions to Tenant role
-- Tenants need access to view their own lease information and submit maintenance requests
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by) 
SELECT '550e8400-e29b-41d4-a716-446655440204', id, NOW(), '550e8400-e29b-41d4-a716-446655440001'
FROM user_management.permissions 
WHERE slug IN (
    'properties:read',  -- Read property information for their rental
    'listings:read',    -- Read listing information 
    'maintenance:create', -- Submit maintenance requests
    'maintenance:read'    -- View their maintenance requests
)
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove role assignments for tenant role
DELETE FROM user_management.user_roles 
WHERE role_id = '550e8400-e29b-41d4-a716-446655440204';

-- Remove permissions for tenant role
DELETE FROM user_management.role_permissions 
WHERE role_id = '550e8400-e29b-41d4-a716-446655440204';

-- Remove the tenant role
DELETE FROM user_management.roles 
WHERE id = '550e8400-e29b-41d4-a716-446655440204';
-- +goose StatementEnd
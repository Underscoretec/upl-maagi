-- Finance Manager Role Creation Script
-- This script creates a dedicated Finance Manager role with comprehensive
-- financial permissions for the MAAGI property management system.
-- 
-- NOTE: This is a verification script. The Finance Manager role and permissions
-- are already included in the main seed data migration (20250828120011_seed_comprehensive_data.sql)

-- Create Finance Manager Role (if not exists)
INSERT INTO identity.roles (
    id, 
    tenant_id, 
    name, 
    slug, 
    description, 
    is_system_role, 
    created_at, 
    updated_at, 
    created_by, 
    updated_by
) VALUES (
    '550e8400-e29b-41d4-a716-446655440210',  -- Use existing Finance Manager role ID
    '550e8400-e29b-41d4-a716-446655440001',  -- Default tenant ID
    'Finance Manager',
    'finance_manager',
    'Manage all financial operations including invoices, payments, revenue, commissions, and financial reporting',
    false,
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001',
    '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (id) DO NOTHING;

-- Assign Financial Permissions to Finance Manager Role (using existing permission IDs)
INSERT INTO identity.role_permissions (role_id, permission_id, granted_at) 
SELECT '550e8400-e29b-41d4-a716-446655440210', id, NOW()
FROM identity.permissions 
WHERE slug IN (
    -- Invoice Management
    'invoices:create', 'invoices:read', 'invoices:update', 'invoices:delete', 
    'invoices:send', 'invoices:approve',
    
    -- Payment Management  
    'payments:process', 'payments:read', 'payments:refund', 'payments:reconcile',
    
    -- Revenue Management
    'revenue:manage', 'revenue:reports', 'revenue:projections',
    
    -- Commission Management
    'commissions:calculate', 'commissions:approve', 'commissions:pay',
    
    -- Tax Management
    'tax:manage', 'tax:reports', 'tax:file',
    
    -- Financial Reporting and Analytics
    'financial:reports', 'financial:export', 'financial:analytics', 'financial:audit',
    
    -- Budget Management
    'budgets:manage', 'budgets:approve',
    
    -- Expense Management
    'expenses:manage', 'expenses:approve',
    
    -- General Financial CRUD
    'financial:create', 'financial:read', 'financial:update', 'financial:delete',
    
    -- Supporting permissions for related data
    'properties:read', 'listings:read', 'users:read', 'reports:view', 'documents:read'
)
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Create a Finance Manager user account (if not exists)
INSERT INTO identity.users (
    id,
    tenant_id,
    email,
    password_hash,
    first_name,
    last_name,
    phone,
    user_type,
    status,
    email_verified_at,
    preferred_language,
    metadata,
    version,
    created_at,
    updated_at,
    created_by,
    updated_by
) VALUES (
    '550e8400-e29b-41d4-a716-446655440231',  -- Unique ID for finance manager user
    '550e8400-e29b-41d4-a716-446655440001',  -- Default tenant
    'finance@maagi-demo.com',
    '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.',  -- password: password123
    'Finance',
    'Manager',
    '+221771234570',
    'agency_manager',  -- Using agency_manager as user type
    'active',
    NOW(),
    'fr',
    '{"department": "finance", "employee_id": "FIN001"}',
    0,
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001',
    '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (id) DO NOTHING;

-- Assign Finance Manager role to the user
INSERT INTO identity.user_roles (user_id, role_id, assigned_at, assigned_by) VALUES
('550e8400-e29b-41d4-a716-446655440231', '550e8400-e29b-41d4-a716-446655440210', NOW(), '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Query to verify the Finance Manager role and its permissions
SELECT 
    r.name as role_name,
    r.slug as role_slug,
    COUNT(rp.permission_id) as permission_count
FROM identity.roles r 
LEFT JOIN identity.role_permissions rp ON r.id = rp.role_id 
WHERE r.slug = 'finance_manager' 
GROUP BY r.id, r.name, r.slug;

-- Query to verify the Finance Manager user
SELECT 
    u.email,
    u.first_name,
    u.last_name,
    u.user_type,
    u.status
FROM identity.users u 
WHERE u.email = 'finance@maagi-demo.com';
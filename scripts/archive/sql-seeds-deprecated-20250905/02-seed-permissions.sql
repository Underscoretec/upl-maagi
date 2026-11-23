-- MAAGI Permissions Seeding
-- This script seeds the permissions table with all required permissions for the system

-- Insert permissions (using deterministic UUIDs for consistency)
INSERT INTO user_management.permissions (id, created_at, updated_at, created_by, updated_by, tenant_id, name, resource, action, description, scope) VALUES 
-- User management permissions
('550e8400-e29b-41d4-a716-446655440100', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'users.create', 'users', 'create', 'Create new users', 'tenant'),
('550e8400-e29b-41d4-a716-446655440101', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'users.read', 'users', 'read', 'View user information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440102', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'users.update', 'users', 'update', 'Update user information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440103', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'users.delete', 'users', 'delete', 'Delete users', 'tenant'),

-- Property management permissions  
('550e8400-e29b-41d4-a716-446655440110', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'properties.create', 'properties', 'create', 'Create new properties', 'tenant'),
('550e8400-e29b-41d4-a716-446655440111', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'properties.read', 'properties', 'read', 'View property information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440112', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'properties.update', 'properties', 'update', 'Update property information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440113', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'properties.delete', 'properties', 'delete', 'Delete properties', 'tenant'),

-- Listing management permissions
('550e8400-e29b-41d4-a716-446655440120', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'listings.create', 'listings', 'create', 'Create property listings', 'tenant'),
('550e8400-e29b-41d4-a716-446655440121', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'listings.read', 'listings', 'read', 'View property listings', 'tenant'),
('550e8400-e29b-41d4-a716-446655440122', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'listings.update', 'listings', 'update', 'Update property listings', 'tenant'),
('550e8400-e29b-41d4-a716-446655440123', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'listings.delete', 'listings', 'delete', 'Delete property listings', 'tenant'),

-- Financial management permissions
('550e8400-e29b-41d4-a716-446655440130', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'financial.create', 'financial', 'create', 'Create financial records', 'tenant'),
('550e8400-e29b-41d4-a716-446655440131', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'financial.read', 'financial', 'read', 'View financial information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440132', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'financial.update', 'financial', 'update', 'Update financial records', 'tenant'),
('550e8400-e29b-41d4-a716-446655440133', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'financial.delete', 'financial', 'delete', 'Delete financial records', 'tenant'),

-- Role management permissions
('550e8400-e29b-41d4-a716-446655440140', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'roles.create', 'roles', 'create', 'Create new roles', 'tenant'),
('550e8400-e29b-41d4-a716-446655440141', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'roles.read', 'roles', 'read', 'View role information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440142', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'roles.update', 'roles', 'update', 'Update role information', 'tenant'),
('550e8400-e29b-41d4-a716-446655440143', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'roles.delete', 'roles', 'delete', 'Delete roles', 'tenant'),

-- System permissions
('550e8400-e29b-41d4-a716-446655440150', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'system.admin', 'system', 'admin', 'Full system administration access', 'tenant'),
('550e8400-e29b-41d4-a716-446655440151', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'reports.view', 'reports', 'view', 'View system reports', 'tenant'),

-- Maintenance permissions
('550e8400-e29b-41d4-a716-446655440160', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'maintenance.create', 'maintenance', 'create', 'Create maintenance requests', 'tenant'),
('550e8400-e29b-41d4-a716-446655440161', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'maintenance.read', 'maintenance', 'read', 'View maintenance requests', 'tenant'),
('550e8400-e29b-41d4-a716-446655440162', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'maintenance.update', 'maintenance', 'update', 'Update maintenance requests', 'tenant'),

-- Documents permissions
('550e8400-e29b-41d4-a716-446655440170', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'documents.upload', 'documents', 'upload', 'Upload documents', 'tenant'),
('550e8400-e29b-41d4-a716-446655440171', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'documents.read', 'documents', 'read', 'View documents', 'tenant'),
('550e8400-e29b-41d4-a716-446655440172', NOW(), NOW(), '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'documents.delete', 'documents', 'delete', 'Delete documents', 'tenant')
ON CONFLICT (id) DO NOTHING;

-- Create indexes for better permission lookup performance
CREATE INDEX IF NOT EXISTS idx_permissions_resource_action ON user_management.permissions(resource, action);
CREATE INDEX IF NOT EXISTS idx_permissions_tenant ON user_management.permissions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_permissions_name ON user_management.permissions(name);
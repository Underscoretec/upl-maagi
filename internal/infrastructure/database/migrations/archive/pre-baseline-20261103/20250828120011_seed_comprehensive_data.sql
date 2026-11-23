-- +goose Up
-- +goose StatementBegin
-- MAAGI Comprehensive Seed Data Migration
-- Based on original scripts: 02-seed-permissions.sql, 04-seed-tenant-and-roles.sql, 05-seed-users.sql

-- First, update the permissions table structure to match the original seed data
-- The current migration created permissions with (name, slug, description, category)
-- But the original seed data expects (id, name, resource, action, description, scope, tenant_id)

-- Clear any existing permissions first
DELETE FROM user_management.role_permissions;
DELETE FROM user_management.permissions;

-- Insert comprehensive permissions matching original structure
INSERT INTO user_management.permissions (id, name, slug, description, category, created_at, updated_at) VALUES 
-- User management permissions
('550e8400-e29b-41d4-a716-446655440100', 'Create Users', 'users:create', 'Create new users', 'user_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440101', 'Read Users', 'users:read', 'View user information', 'user_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440102', 'Update Users', 'users:update', 'Update user information', 'user_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440103', 'Delete Users', 'users:delete', 'Delete users', 'user_management', NOW(), NOW()),

-- Property management permissions  
('550e8400-e29b-41d4-a716-446655440110', 'Create Properties', 'properties:create', 'Create new properties', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440111', 'Read Properties', 'properties:read', 'View property information', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440112', 'Update Properties', 'properties:update', 'Update property information', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440113', 'Delete Properties', 'properties:delete', 'Delete properties', 'property_management', NOW(), NOW()),

-- Listing management permissions
('550e8400-e29b-41d4-a716-446655440120', 'Create Listings', 'listings:create', 'Create property listings', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440121', 'Read Listings', 'listings:read', 'View property listings', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440122', 'Update Listings', 'listings:update', 'Update property listings', 'property_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440123', 'Delete Listings', 'listings:delete', 'Delete property listings', 'property_management', NOW(), NOW()),

-- Financial management permissions
('550e8400-e29b-41d4-a716-446655440130', 'Create Financial', 'financial:create', 'Create financial records', 'financial_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440131', 'Read Financial', 'financial:read', 'View financial information', 'financial_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440132', 'Update Financial', 'financial:update', 'Update financial records', 'financial_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440133', 'Delete Financial', 'financial:delete', 'Delete financial records', 'financial_management', NOW(), NOW()),

-- Role management permissions
('550e8400-e29b-41d4-a716-446655440140', 'Create Roles', 'roles:create', 'Create new roles', 'role_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440141', 'Read Roles', 'roles:read', 'View role information', 'role_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440142', 'Update Roles', 'roles:update', 'Update role information', 'role_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440143', 'Delete Roles', 'roles:delete', 'Delete roles', 'role_management', NOW(), NOW()),

-- System permissions
('550e8400-e29b-41d4-a716-446655440150', 'System Admin', 'system:admin', 'Full system administration access', 'system', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440151', 'View Reports', 'reports:view', 'View system reports', 'system', NOW(), NOW()),

-- Maintenance permissions
('550e8400-e29b-41d4-a716-446655440160', 'Create Maintenance', 'maintenance:create', 'Create maintenance requests', 'maintenance_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440161', 'Read Maintenance', 'maintenance:read', 'View maintenance requests', 'maintenance_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440162', 'Update Maintenance', 'maintenance:update', 'Update maintenance requests', 'maintenance_management', NOW(), NOW()),

-- Documents permissions
('550e8400-e29b-41d4-a716-446655440170', 'Upload Documents', 'documents:upload', 'Upload documents', 'document_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440171', 'Read Documents', 'documents:read', 'View documents', 'document_management', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440172', 'Delete Documents', 'documents:delete', 'Delete documents', 'document_management', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create demo tenant
INSERT INTO tenant.organizations (id, tenant_id, name, slug, description, status, settings, created_at, updated_at, created_by, updated_by) VALUES
('550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company', 'maagi-demo', 'Demo organization for testing MAAGI system features', 'active', 
'{"currency": "XOF", "timezone": "Africa/Dakar", "language": "fr", "date_format": "DD/MM/YYYY", "number_format": "fr-ML", "features": {"financial_module": true, "property_management": true, "maintenance_tracking": true, "document_management": true}}', 
NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Clear any existing roles first
DELETE FROM user_management.user_roles;
DELETE FROM user_management.role_permissions;
DELETE FROM user_management.roles;

-- Create comprehensive role system
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, created_at, updated_at, created_by, updated_by) VALUES
-- System roles (tenant_id = NULL for system-wide)
('550e8400-e29b-41d4-a716-446655440200', '550e8400-e29b-41d4-a716-446655440001', 'System Admin', 'system_admin', 'Full system access and administration privileges', false, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440201', '550e8400-e29b-41d4-a716-446655440001', 'Property Manager', 'property_manager', 'Manage properties and listings', false, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440202', '550e8400-e29b-41d4-a716-446655440001', 'Property Owner', 'property_owner', 'View own properties and related information', false, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440203', '550e8400-e29b-41d4-a716-446655440001', 'Real Estate Agent', 'agent', 'Create and manage property listings', false, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign permissions to System Admin Role (all permissions)
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by) 
SELECT '550e8400-e29b-41d4-a716-446655440200', id, NOW(), '550e8400-e29b-41d4-a716-446655440001'
FROM user_management.permissions
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign permissions to Property Manager Role
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by) 
SELECT '550e8400-e29b-41d4-a716-446655440201', id, NOW(), '550e8400-e29b-41d4-a716-446655440001'
FROM user_management.permissions 
WHERE slug IN ('properties:create', 'properties:read', 'properties:update', 'listings:create', 'listings:read', 'listings:update', 'maintenance:create', 'maintenance:read', 'maintenance:update', 'documents:upload', 'documents:read', 'financial:create', 'financial:read', 'financial:update', 'reports:view')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign permissions to Property Owner Role
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
SELECT '550e8400-e29b-41d4-a716-446655440202', id, NOW(), '550e8400-e29b-41d4-a716-446655440001'
FROM user_management.permissions
WHERE slug IN ('properties:read', 'listings:read', 'maintenance:create', 'maintenance:read', 'financial:read', 'reports:view', 'documents:read')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign permissions to Agent Role
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
SELECT '550e8400-e29b-41d4-a716-446655440203', id, NOW(), '550e8400-e29b-41d4-a716-446655440001'
FROM user_management.permissions
WHERE slug IN ('properties:read', 'listings:create', 'listings:read', 'listings:update', 'maintenance:read', 'documents:upload', 'documents:read', 'financial:create', 'financial:read')
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create comprehensive users (matching GORM User domain model fields)
INSERT INTO user_management.users (id, tenant_id, email, password_hash, first_name, last_name, phone, user_type, status, last_login_at, email_verified_at, preferred_language, metadata, version, created_at, updated_at, created_by, updated_by) VALUES
-- System Admin User
('550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 'admin@maagi-demo.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Admin', 'User', '+221771234567', 'system_admin', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

-- Property Manager User  
('550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 'manager@maagi-demo.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Property', 'Manager', '+221771234568', 'agency_admin', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

-- Property Owners
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440001', 'amadou.diop@example.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Amadou', 'Diop', '+221771234569', 'owner', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440001', 'fatou.sall@example.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Fatou', 'Sall', '+221771234570', 'owner', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440001', 'ousmane.ba@example.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Ousmane', 'Ba', '+221771234571', 'owner', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

-- Real Estate Agents
('550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 'ibrahima.ndiaye@maagi-demo.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Ibrahima', 'Ndiaye', '+221771234572', 'agent', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),

('550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440001', 'awa.cisse@maagi-demo.com', '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.', 'Awa', 'Cisse', '+221771234573', 'agent', 'active', NOW(), NOW(), 'fr', '{}', 0, NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (email) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign roles to users
-- Admin user gets system_admin role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by) VALUES 
('550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440200', NOW(), '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Manager user gets property_manager role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by) VALUES
('550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440201', NOW(), '550e8400-e29b-41d4-a716-446655440001') 
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Owner users get property_owner role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by) VALUES
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440202', NOW(), '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440202', NOW(), '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440202', NOW(), '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Agent users get agent role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by) VALUES
('550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440203', NOW(), '550e8400-e29b-41d4-a716-446655440001'),
('550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440203', NOW(), '550e8400-e29b-41d4-a716-446655440001')
ON CONFLICT (user_id, role_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create owner records based on property owner users
INSERT INTO owner.owners (id, tenant_id, first_name, last_name, email, phone, owner_type, status, created_at, updated_at, created_by, updated_by) VALUES
-- Amadou Diop (Property Owner)
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440001', 'Amadou', 'Diop', 'amadou.diop@example.com', '+221771234569', 'individual', 'active', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300'),

-- Fatou Sall (Property Owner)  
('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440001', 'Fatou', 'Sall', 'fatou.sall@example.com', '+221771234570', 'individual', 'active', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300'),

-- Ousmane Ba (Property Owner)
('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440001', 'Ousmane', 'Ba', 'ousmane.ba@example.com', '+221771234571', 'individual', 'active', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300'),

-- Additional demo company owner for testing
('11111111-2222-3333-4444-555555555555', '550e8400-e29b-41d4-a716-446655440001', 'Amadou', 'Test Owner', 'amadou.test@example.com', '+221771234999', 'individual', 'active', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300')
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM owner.owners;
DELETE FROM user_management.user_roles;
DELETE FROM user_management.role_permissions;
DELETE FROM user_management.users WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001';
DELETE FROM user_management.roles WHERE tenant_id = '550e8400-e29b-41d4-a716-446655440001';
DELETE FROM tenant.organizations WHERE id = '550e8400-e29b-41d4-a716-446655440001';
DELETE FROM user_management.permissions;
-- +goose StatementEnd
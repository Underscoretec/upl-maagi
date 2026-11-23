-- MAAGI Tenant and Roles Seeding
-- This script creates the demo tenant and associated roles

-- Create demo tenant in tenant schema
INSERT INTO tenant.organizations (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, domain, status, settings, company_info) VALUES 
('550e8400-e29b-41d4-a716-446655440001', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'MAAGI Demo Company', 
'demo', 
'active',
'{"currency": "XOF", "timezone": "Africa/Dakar", "language": "fr", "date_format": "DD/MM/YYYY", "number_format": "fr-ML", "features": {"financial_module": true, "property_management": true, "maintenance_tracking": true, "document_management": true}}'::jsonb,
'{"business_license": "BL-2024-001", "tax_id": "TAX-SN-001", "address": {"street": "123 Avenue Leopold Sedar Senghor", "city": "Dakar", "state": "", "postal_code": "", "country": "Senegal", "district": "Plateau"}, "phone": {"country_code": "+221", "number": "771234567"}, "email": {"address": "info@maagi-demo.com"}}'::jsonb)
ON CONFLICT (id) DO NOTHING;

-- Create System Admin Role
INSERT INTO user_management.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, is_system) VALUES
('550e8400-e29b-41d4-a716-446655440200', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'system_admin', 'Full system access and administration privileges', false)
ON CONFLICT (id) DO NOTHING;

-- Create Property Manager Role  
INSERT INTO user_management.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, is_system) VALUES
('550e8400-e29b-41d4-a716-446655440201', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'property_manager', 'Manage properties and listings', false)
ON CONFLICT (id) DO NOTHING;

-- Create Property Owner Role
INSERT INTO user_management.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, is_system) VALUES
('550e8400-e29b-41d4-a716-446655440202', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'property_owner', 'View own properties and related information', false)
ON CONFLICT (id) DO NOTHING;

-- Create Agent Role
INSERT INTO user_management.roles (id, created_at, updated_at, created_by, updated_by, tenant_id, version, name, description, is_system) VALUES
('550e8400-e29b-41d4-a716-446655440203', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'agent', 'Create and manage property listings', false)
ON CONFLICT (id) DO NOTHING;

-- Assign permissions to System Admin Role (all permissions)
-- Ensure permissions table is populated first
DO $$
BEGIN
    IF (SELECT COUNT(*) FROM user_management.permissions) > 0 THEN
        INSERT INTO user_management.role_permissions (role_id, permission_id) 
        SELECT '550e8400-e29b-41d4-a716-446655440200', id FROM user_management.permissions
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END IF;
END $$;

-- Assign permissions to Property Manager Role
DO $$
BEGIN
    IF (SELECT COUNT(*) FROM user_management.permissions WHERE name IN ('properties.create', 'properties.read', 'properties.update', 'listings.create', 'listings.read', 'listings.update', 'maintenance.create', 'maintenance.read', 'maintenance.update', 'documents.upload', 'documents.read', 'financial.create', 'financial.read', 'financial.update', 'reports.view')) > 0 THEN
        INSERT INTO user_management.role_permissions (role_id, permission_id) 
        SELECT '550e8400-e29b-41d4-a716-446655440201', id FROM user_management.permissions 
        WHERE name IN ('properties.create', 'properties.read', 'properties.update', 'listings.create', 'listings.read', 'listings.update', 'maintenance.create', 'maintenance.read', 'maintenance.update', 'documents.upload', 'documents.read', 'financial.create', 'financial.read', 'financial.update', 'reports.view')
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END IF;
END $$;

-- Assign permissions to Property Owner Role
DO $$
BEGIN
    IF (SELECT COUNT(*) FROM user_management.permissions WHERE name IN ('properties.read', 'listings.read', 'maintenance.create', 'maintenance.read', 'financial.read', 'reports.view', 'documents.read')) > 0 THEN
        INSERT INTO user_management.role_permissions (role_id, permission_id)
        SELECT '550e8400-e29b-41d4-a716-446655440202', id FROM user_management.permissions
        WHERE name IN ('properties.read', 'listings.read', 'maintenance.create', 'maintenance.read', 'financial.read', 'reports.view', 'documents.read')
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END IF;
END $$;

-- Assign permissions to Agent Role
DO $$
BEGIN
    IF (SELECT COUNT(*) FROM user_management.permissions WHERE name IN ('properties.read', 'listings.create', 'listings.read', 'listings.update', 'maintenance.read', 'documents.upload', 'documents.read', 'financial.create', 'financial.read')) > 0 THEN
        INSERT INTO user_management.role_permissions (role_id, permission_id)
        SELECT '550e8400-e29b-41d4-a716-446655440203', id FROM user_management.permissions
        WHERE name IN ('properties.read', 'listings.create', 'listings.read', 'listings.update', 'maintenance.read', 'documents.upload', 'documents.read', 'financial.create', 'financial.read')
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END IF;
END $$;

-- Create indexes for better role lookup performance
CREATE INDEX IF NOT EXISTS idx_roles_tenant_name ON user_management.roles(tenant_id, name);
CREATE INDEX IF NOT EXISTS idx_role_permissions_role ON user_management.role_permissions(role_id);
CREATE INDEX IF NOT EXISTS idx_role_permissions_permission ON user_management.role_permissions(permission_id);
-- +goose Up
-- +goose StatementBegin

-- ====================================================================
-- PHASE 1: Role System Enhancement Migration
-- Date: 2025-09-10
-- Description: Adds enhanced role system with hierarchy and departments
-- ====================================================================

-- Add new columns to roles table for enhanced functionality
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS category VARCHAR(50) DEFAULT 'agency';
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS ui_profile VARCHAR(50) DEFAULT 'agency_dashboard';
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS organization_level INTEGER DEFAULT 3;
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS parent_role_id UUID REFERENCES user_management.roles(id);
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS department VARCHAR(100);
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';

-- Add constraints for category and ui_profile
ALTER TABLE user_management.roles DROP CONSTRAINT IF EXISTS roles_category_check;
ALTER TABLE user_management.roles ADD CONSTRAINT roles_category_check 
    CHECK (category IN ('system', 'agency', 'external', 'service'));

ALTER TABLE user_management.roles DROP CONSTRAINT IF EXISTS roles_ui_profile_check;
ALTER TABLE user_management.roles ADD CONSTRAINT roles_ui_profile_check 
    CHECK (ui_profile IN ('admin_dashboard', 'agency_dashboard', 'financial_dashboard', 
                         'property_dashboard', 'owner_portal', 'renter_portal', 'vendor_portal'));

-- Create departments table for organizational structure
CREATE TABLE IF NOT EXISTS user_management.departments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    description TEXT,
    manager_role_id UUID REFERENCES user_management.roles(id),
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    UNIQUE(tenant_id, slug)
);

-- Create role hierarchy table for permission inheritance
CREATE TABLE IF NOT EXISTS user_management.role_hierarchy (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    parent_role_id UUID NOT NULL REFERENCES user_management.roles(id) ON DELETE CASCADE,
    child_role_id UUID NOT NULL REFERENCES user_management.roles(id) ON DELETE CASCADE,
    inherit_permissions BOOLEAN DEFAULT true,
    permission_overrides JSONB DEFAULT '[]',
    can_manage_child BOOLEAN DEFAULT true,
    max_delegation_depth INTEGER DEFAULT 3,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    UNIQUE(parent_role_id, child_role_id),
    -- Prevent circular references
    CHECK (parent_role_id != child_role_id)
);

-- Add scope and denied columns to role_permissions for granular control
ALTER TABLE user_management.role_permissions ADD COLUMN IF NOT EXISTS scope JSONB DEFAULT '{}';
ALTER TABLE user_management.role_permissions ADD COLUMN IF NOT EXISTS denied BOOLEAN DEFAULT false;

-- Add user_type mapping column temporarily for backward compatibility
ALTER TABLE user_management.users ADD COLUMN IF NOT EXISTS primary_role_id UUID REFERENCES user_management.roles(id);

-- Create indexes for performance optimization
CREATE INDEX IF NOT EXISTS idx_roles_category ON user_management.roles(category);
CREATE INDEX IF NOT EXISTS idx_roles_ui_profile ON user_management.roles(ui_profile);
CREATE INDEX IF NOT EXISTS idx_roles_organization_level ON user_management.roles(organization_level);
CREATE INDEX IF NOT EXISTS idx_roles_parent_role ON user_management.roles(parent_role_id);
CREATE INDEX IF NOT EXISTS idx_roles_department ON user_management.roles(department);

CREATE INDEX IF NOT EXISTS idx_departments_tenant ON user_management.departments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_departments_slug ON user_management.departments(slug);

CREATE INDEX IF NOT EXISTS idx_role_hierarchy_parent ON user_management.role_hierarchy(parent_role_id);
CREATE INDEX IF NOT EXISTS idx_role_hierarchy_child ON user_management.role_hierarchy(child_role_id);

CREATE INDEX IF NOT EXISTS idx_users_primary_role ON user_management.users(primary_role_id);

-- Create audit log table for tracking role changes
CREATE TABLE IF NOT EXISTS user_management.role_audit_log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    user_id UUID NOT NULL,
    action VARCHAR(50) NOT NULL,
    role_id UUID,
    old_value JSONB,
    new_value JSONB,
    performed_by UUID NOT NULL,
    performed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    metadata JSONB DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_role_audit_log_tenant ON user_management.role_audit_log(tenant_id);
CREATE INDEX IF NOT EXISTS idx_role_audit_log_user ON user_management.role_audit_log(user_id);
CREATE INDEX IF NOT EXISTS idx_role_audit_log_performed_at ON user_management.role_audit_log(performed_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove audit log table
DROP TABLE IF EXISTS user_management.role_audit_log;

-- Remove indexes
DROP INDEX IF EXISTS user_management.idx_users_primary_role;
DROP INDEX IF EXISTS user_management.idx_role_hierarchy_child;
DROP INDEX IF EXISTS user_management.idx_role_hierarchy_parent;
DROP INDEX IF EXISTS user_management.idx_departments_slug;
DROP INDEX IF EXISTS user_management.idx_departments_tenant;
DROP INDEX IF EXISTS user_management.idx_roles_department;
DROP INDEX IF EXISTS user_management.idx_roles_parent_role;
DROP INDEX IF EXISTS user_management.idx_roles_organization_level;
DROP INDEX IF EXISTS user_management.idx_roles_ui_profile;
DROP INDEX IF EXISTS user_management.idx_roles_category;

-- Remove columns from users table
ALTER TABLE user_management.users DROP COLUMN IF EXISTS primary_role_id;

-- Remove columns from role_permissions
ALTER TABLE user_management.role_permissions DROP COLUMN IF EXISTS denied;
ALTER TABLE user_management.role_permissions DROP COLUMN IF EXISTS scope;

-- Drop tables
DROP TABLE IF EXISTS user_management.role_hierarchy;
DROP TABLE IF EXISTS user_management.departments;

-- Remove constraints
ALTER TABLE user_management.roles DROP CONSTRAINT IF EXISTS roles_ui_profile_check;
ALTER TABLE user_management.roles DROP CONSTRAINT IF EXISTS roles_category_check;

-- Remove columns from roles table
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS metadata;
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS department;
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS parent_role_id;
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS organization_level;
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS ui_profile;
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS category;

-- +goose StatementEnd
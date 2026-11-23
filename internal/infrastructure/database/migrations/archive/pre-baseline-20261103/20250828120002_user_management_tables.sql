-- +goose Up
-- +goose StatementBegin
-- Create user management schema tables

-- Users table (matching GORM User domain model with AggregateRoot)
CREATE TABLE user_management.users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    phone VARCHAR(50),
    user_type VARCHAR(50) NOT NULL DEFAULT 'agent',
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended', 'deleted')),
    last_login_at TIMESTAMP WITH TIME ZONE,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    preferred_language VARCHAR(10) DEFAULT 'fr',
    metadata JSONB DEFAULT '{}',
    version INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID
);

-- Roles table
CREATE TABLE user_management.roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    is_system_role BOOLEAN DEFAULT FALSE,
    permissions JSONB DEFAULT '[]',
    version INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    
    UNIQUE(tenant_id, slug)
);

-- Permissions table (system-wide permissions catalog)
CREATE TABLE user_management.permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) UNIQUE NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    category VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Role permissions junction table
CREATE TABLE user_management.role_permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    role_id UUID NOT NULL REFERENCES user_management.roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES user_management.permissions(id) ON DELETE CASCADE,
    granted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    granted_by UUID,
    
    UNIQUE(role_id, permission_id)
);

-- User roles junction table
CREATE TABLE user_management.user_roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES user_management.roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    assigned_by UUID,
    expires_at TIMESTAMP WITH TIME ZONE,
    
    UNIQUE(user_id, role_id)
);

-- Create performance indexes
CREATE INDEX idx_users_tenant_id ON user_management.users(tenant_id);
CREATE INDEX idx_users_email ON user_management.users(email);
CREATE INDEX idx_users_status ON user_management.users(status);
CREATE INDEX idx_users_created_at ON user_management.users(created_at);

CREATE INDEX idx_roles_tenant_id ON user_management.roles(tenant_id);
CREATE INDEX idx_roles_slug ON user_management.roles(slug);
CREATE INDEX idx_roles_system ON user_management.roles(is_system_role);

CREATE INDEX idx_permissions_slug ON user_management.permissions(slug);
CREATE INDEX idx_permissions_category ON user_management.permissions(category);

CREATE INDEX idx_role_permissions_role ON user_management.role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission ON user_management.role_permissions(permission_id);

CREATE INDEX idx_user_roles_user ON user_management.user_roles(user_id);
CREATE INDEX idx_user_roles_role ON user_management.user_roles(role_id);
CREATE INDEX idx_user_roles_expires ON user_management.user_roles(expires_at) WHERE expires_at IS NOT NULL;

-- Row level security
ALTER TABLE user_management.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.role_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_roles ENABLE ROW LEVEL SECURITY;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS user_management.user_roles;
DROP TABLE IF EXISTS user_management.role_permissions;
DROP TABLE IF EXISTS user_management.permissions;
DROP TABLE IF EXISTS user_management.roles;
DROP TABLE IF EXISTS user_management.users;
-- +goose StatementEnd
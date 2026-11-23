-- MAAGI Database Docker Initialization Script
-- This script initializes the database with all required schemas, types, and demo data
-- for the MAAGI Real Estate Management System

-- This script is designed to be run automatically by Docker PostgreSQL initialization
-- It will only run if the database is empty (first time setup)

\echo 'Starting MAAGI database initialization...'

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS btree_gin;

\echo 'Extensions created...'

-- Create schemas
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS tenant;
CREATE SCHEMA IF NOT EXISTS user_management;
CREATE SCHEMA IF NOT EXISTS property; 
CREATE SCHEMA IF NOT EXISTS owner;
CREATE SCHEMA IF NOT EXISTS rental;
CREATE SCHEMA IF NOT EXISTS financial;
CREATE SCHEMA IF NOT EXISTS maintenance;
CREATE SCHEMA IF NOT EXISTS notifications;
CREATE SCHEMA IF NOT EXISTS files;
CREATE SCHEMA IF NOT EXISTS reporting;

-- Set search path to include all schemas  
SELECT current_database() as current_db \gset
ALTER DATABASE :"current_db" SET search_path TO public,auth,tenant,user_management,property,owner,rental,financial,maintenance,notifications,files,reporting;

\echo 'Schemas created...'

-- Create custom types
DO $$ BEGIN
    -- Auth domain types
    CREATE TYPE auth.user_status AS ENUM ('active', 'inactive', 'suspended', 'pending_verification');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE auth.user_type AS ENUM ('system_admin', 'agency_admin', 'agent', 'owner', 'tenant', 'client');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE auth.tenant_status AS ENUM ('active', 'suspended', 'inactive', 'trial');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Property domain types
    CREATE TYPE property.property_type AS ENUM ('house', 'apartment', 'land', 'commercial', 'office');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE property.property_condition AS ENUM ('excellent', 'good', 'fair', 'poor', 'needs_renovation');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE property.furnishing_type AS ENUM ('unfurnished', 'semi_furnished', 'fully_furnished');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE property.listing_status AS ENUM ('draft', 'active', 'inactive', 'sold', 'rented', 'expired', 'cancelled');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Financial domain types
    CREATE TYPE financial.invoice_status AS ENUM ('draft', 'sent', 'paid', 'partial_paid', 'overdue', 'cancelled');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE financial.payment_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE financial.payment_method AS ENUM ('mobile_money', 'bank_transfer', 'cash', 'check', 'card');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE financial.commission_status AS ENUM ('pending', 'approved', 'paid', 'cancelled');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE financial.workflow_state AS ENUM ('created', 'validating', 'processing', 'completed', 'failed', 'cancelled', 'expired');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

\echo 'Custom types created...'

-- Create core tables needed for seeding before GORM migration
-- These tables match GORM models but are created early for seeding

-- Create tenants table in tenant schema
CREATE TABLE IF NOT EXISTS tenant.organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    name VARCHAR(255) NOT NULL,
    domain VARCHAR(100) UNIQUE,
    status auth.tenant_status DEFAULT 'active',
    settings JSONB,
    company_info JSONB
);

-- Create permissions table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    name VARCHAR(255) NOT NULL UNIQUE,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    description TEXT,
    scope VARCHAR(50) DEFAULT 'tenant'
);

-- Create roles table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,
    is_system BOOLEAN DEFAULT false
);

-- Create role_permissions junction table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.role_permissions (
    role_id UUID NOT NULL,
    permission_id UUID NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES user_management.roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES user_management.permissions(id) ON DELETE CASCADE
);

-- Create users table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    phone VARCHAR(50),
    user_type auth.user_type DEFAULT 'client',
    status auth.user_status DEFAULT 'active',
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    preferred_language VARCHAR(10) DEFAULT 'en',
    metadata JSONB
);

-- Create user_roles junction table in user_management schema
CREATE TABLE IF NOT EXISTS user_management.user_roles (
    user_id UUID NOT NULL,
    role_id UUID NOT NULL,
    PRIMARY KEY (user_id, role_id),
    FOREIGN KEY (user_id) REFERENCES user_management.users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES user_management.roles(id) ON DELETE CASCADE
);

-- Create sessions table in auth schema
CREATE TABLE IF NOT EXISTS auth.sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    user_id UUID NOT NULL,
    session_id VARCHAR(255) NOT NULL UNIQUE,
    refresh_token TEXT,
    expires_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN DEFAULT true,
    user_agent TEXT,
    ip_address VARCHAR(45),
    last_used_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES user_management.users(id) ON DELETE CASCADE
);

-- Create policies table in auth schema
CREATE TABLE IF NOT EXISTS auth.policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    tenant_id UUID,
    version BIGINT DEFAULT 0,
    name VARCHAR(255) NOT NULL,
    resource VARCHAR(100) NOT NULL,
    effect VARCHAR(20) DEFAULT 'allow',
    conditions JSONB,
    description TEXT
);

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_tenants_domain ON tenant.organizations(domain);
CREATE INDEX IF NOT EXISTS idx_permissions_resource_action ON user_management.permissions(resource, action);
CREATE INDEX IF NOT EXISTS idx_roles_tenant ON user_management.roles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_users_email ON user_management.users(email);
CREATE INDEX IF NOT EXISTS idx_users_tenant ON user_management.users(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON auth.sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_session_id ON auth.sessions(session_id);

\echo 'Core auth tables created...'

-- Note: Other domain tables will be created by GORM migrations when the application starts
-- This script creates the auth foundation needed for seeding

-- Check if we need to seed data (only if no users exist)
DO $$
DECLARE
    table_exists boolean := false;
    user_count integer := 0;
BEGIN
    -- Check if users table exists (created by GORM)
    SELECT EXISTS (
        SELECT FROM information_schema.tables 
        WHERE table_schema = 'user_management' 
        AND table_name = 'users'
    ) INTO table_exists;
    
    -- If table exists, check if it has data
    IF table_exists THEN
        SELECT COUNT(*) INTO user_count FROM user_management.users;
    END IF;
    
    -- Only proceed with seeding if no users exist
    IF user_count = 0 THEN
        RAISE NOTICE 'Tables exist but no users found, database is ready for application startup...';
    END IF;
END $$;

\echo 'MAAGI database initialization completed successfully!'
\echo 'The application will create tables and seed demo data on first startup.'
\echo ''
\echo 'Demo credentials will be:'
\echo '  Admin: admin@maagi-demo.com / password123'  
\echo '  Manager: manager@maagi-demo.com / password123'
\echo '  Agent: ibrahima.ndiaye@maagi-demo.com / password123'
\echo '  Owner: amadou.diop@example.com / password123'
\echo ''
\echo 'API will be available at: http://localhost:8080'
\echo 'Health check: http://localhost:8080/health'
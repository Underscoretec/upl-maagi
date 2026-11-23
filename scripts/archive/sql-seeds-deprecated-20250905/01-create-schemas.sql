-- MAAGI Database Schema Creation
-- This script creates the required schemas for the MAAGI Real Estate Management System

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enable JSONB GIN indexes extension
CREATE EXTENSION IF NOT EXISTS btree_gin;

-- Create schemas
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS property; 
CREATE SCHEMA IF NOT EXISTS financial;
CREATE SCHEMA IF NOT EXISTS notifications;
CREATE SCHEMA IF NOT EXISTS files;
CREATE SCHEMA IF NOT EXISTS rental;
CREATE SCHEMA IF NOT EXISTS tax;

-- Set search path to include all schemas
ALTER DATABASE maagi_dev SET search_path TO public,auth,property,financial,notifications,files,rental,tax;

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

-- Grant permissions on schemas to application role
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        GRANT USAGE ON SCHEMA auth TO maagi_app;
        GRANT USAGE ON SCHEMA property TO maagi_app;
        GRANT USAGE ON SCHEMA financial TO maagi_app;
        GRANT USAGE ON SCHEMA notifications TO maagi_app;
        GRANT USAGE ON SCHEMA files TO maagi_app;
        GRANT USAGE ON SCHEMA rental TO maagi_app;
        GRANT USAGE ON SCHEMA tax TO maagi_app;
        
        GRANT CREATE ON SCHEMA auth TO maagi_app;
        GRANT CREATE ON SCHEMA property TO maagi_app;
        GRANT CREATE ON SCHEMA financial TO maagi_app;
        GRANT CREATE ON SCHEMA notifications TO maagi_app;
        GRANT CREATE ON SCHEMA files TO maagi_app;
        GRANT CREATE ON SCHEMA rental TO maagi_app;
        GRANT CREATE ON SCHEMA tax TO maagi_app;
    END IF;
END $$;

COMMENT ON SCHEMA auth IS 'Authentication and authorization related tables';
COMMENT ON SCHEMA property IS 'Property management related tables';
COMMENT ON SCHEMA financial IS 'Financial transactions and accounting tables';
COMMENT ON SCHEMA notifications IS 'Notification and messaging tables';
COMMENT ON SCHEMA files IS 'File and document management tables';
COMMENT ON SCHEMA rental IS 'Rental lease and tenant management tables';
COMMENT ON SCHEMA tax IS 'West Africa tax management and compliance tables';
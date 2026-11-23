-- MAAGI Tax Module - Database Schema Creation
-- This script creates the tax schema and types for the West Africa tax management system

\echo 'Creating tax module schema and types...';

-- Create tax schema
CREATE SCHEMA IF NOT EXISTS tax;

-- Set search path to include tax schema
ALTER DATABASE maagi_dev SET search_path TO public,auth,property,financial,notifications,files,rental,tax;

-- Create tax domain enums
DO $$ BEGIN
    -- Tax account status
    CREATE TYPE tax.tax_account_status AS ENUM ('active', 'suspended', 'closed', 'under_review');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Payment schedule types
    CREATE TYPE tax.payment_schedule AS ENUM ('monthly', 'quarterly', 'semi_annual', 'annual');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Tax payment status
    CREATE TYPE tax.tax_payment_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded', 'disputed');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Tax payment method
    CREATE TYPE tax.tax_payment_method AS ENUM ('bank_transfer', 'mobile_money', 'cash', 'check', 'online', 'wire_transfer');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Tax installment status
    CREATE TYPE tax.installment_status AS ENUM ('pending', 'overdue', 'paid', 'partial', 'waived', 'cancelled');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Declaration types
    CREATE TYPE tax.declaration_type AS ENUM ('annual', 'quarterly', 'monthly', 'amendment', 'supplementary', 'correction');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Declaration status
    CREATE TYPE tax.declaration_status AS ENUM ('draft', 'submitted', 'under_review', 'accepted', 'rejected', 'amended', 'expired');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Tax notice types
    CREATE TYPE tax.notice_type AS ENUM ('assessment', 'payment_reminder', 'overdue_notice', 'penalty_notice', 'compliance_warning', 'audit_notice', 'exemption_notice');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Notice status
    CREATE TYPE tax.notice_status AS ENUM ('draft', 'sent', 'acknowledged', 'responded', 'resolved', 'expired', 'cancelled');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Compliance status levels
    CREATE TYPE tax.compliance_status AS ENUM ('excellent', 'good', 'fair', 'poor', 'critical', 'non_compliant');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Legal proceeding status
    CREATE TYPE tax.legal_proceeding_status AS ENUM ('initiated', 'pending', 'in_progress', 'settled', 'judgment', 'appealed', 'closed');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    -- Legal proceeding types
    CREATE TYPE tax.legal_proceeding_type AS ENUM ('collection', 'enforcement', 'audit_dispute', 'penalty_appeal', 'exemption_request', 'refund_claim');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Grant permissions on schema to application role
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        GRANT USAGE ON SCHEMA tax TO maagi_app;
        GRANT CREATE ON SCHEMA tax TO maagi_app;
    END IF;
END $$;

-- Grant permissions to maagi_user if it exists
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_user') THEN
        GRANT USAGE ON SCHEMA tax TO maagi_user;
        GRANT CREATE ON SCHEMA tax TO maagi_user;
    END IF;
END $$;

-- Add comment
COMMENT ON SCHEMA tax IS 'West Africa tax management and compliance tables';

\echo 'Tax module schema and types created successfully!';
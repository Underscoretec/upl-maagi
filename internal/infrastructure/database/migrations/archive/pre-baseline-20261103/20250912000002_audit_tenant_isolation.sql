-- Migration: Add tenant isolation security policies for audit events
-- Purpose: Implement Row-Level Security to prevent cross-tenant audit data access
-- Date: 2025-09-12

-- +goose Up
-- +goose StatementBegin

-- Enable Row-Level Security on audit_events table
ALTER TABLE audit_management.audit_events ENABLE ROW LEVEL SECURITY;

-- Create RLS policy for tenant isolation
-- This ensures users can only access audit events for their own tenant
CREATE POLICY tenant_isolation_audit_events ON audit_management.audit_events
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id', true)::UUID);

-- Create policy for service accounts that may need cross-tenant access
-- (e.g., system administrators, monitoring services)
CREATE POLICY system_admin_audit_access ON audit_management.audit_events
    FOR ALL TO CURRENT_USER
    USING (
        current_setting('app.current_user_role', true) = 'system_admin' OR
        current_setting('app.bypass_tenant_isolation', true)::boolean = true
    );

-- Create function to set tenant context for the current session
CREATE OR REPLACE FUNCTION audit_management.set_tenant_context(tenant_uuid UUID)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
BEGIN
    -- Set the tenant ID for the current session
    PERFORM set_config('app.current_tenant_id', tenant_uuid::text, false);
    
    -- Log the context change for audit purposes
    RAISE NOTICE 'Tenant context set to: %', tenant_uuid;
END;
$$;

-- Create function to clear tenant context
CREATE OR REPLACE FUNCTION audit_management.clear_tenant_context()
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
BEGIN
    -- Clear the tenant ID for the current session
    PERFORM set_config('app.current_tenant_id', '', false);
    PERFORM set_config('app.current_user_role', '', false);
    PERFORM set_config('app.bypass_tenant_isolation', 'false', false);
    
    RAISE NOTICE 'Tenant context cleared';
END;
$$;

-- Create helper function to validate tenant access
CREATE OR REPLACE FUNCTION audit_management.validate_tenant_access(check_tenant_id UUID)
RETURNS boolean
LANGUAGE plpgsql
SECURITY DEFINER
AS $$
DECLARE
    current_tenant_id UUID;
    user_role TEXT;
    bypass_isolation BOOLEAN;
BEGIN
    -- Get current session tenant ID
    current_tenant_id := current_setting('app.current_tenant_id', true)::UUID;
    user_role := current_setting('app.current_user_role', true);
    bypass_isolation := current_setting('app.bypass_tenant_isolation', true)::boolean;
    
    -- Allow system admins and bypass users
    IF user_role = 'system_admin' OR bypass_isolation = true THEN
        RETURN true;
    END IF;
    
    -- Check tenant match
    IF current_tenant_id IS NULL THEN
        RAISE EXCEPTION 'No tenant context set for session';
    END IF;
    
    IF current_tenant_id != check_tenant_id THEN
        RAISE EXCEPTION 'Cross-tenant access denied: session=% requested=%', current_tenant_id, check_tenant_id;
    END IF;
    
    RETURN true;
END;
$$;

-- Add comments for documentation
COMMENT ON POLICY tenant_isolation_audit_events ON audit_management.audit_events IS 
    'Ensures audit events are only accessible to users within the same tenant';
    
COMMENT ON POLICY system_admin_audit_access ON audit_management.audit_events IS 
    'Allows system administrators and monitoring services cross-tenant audit access';

COMMENT ON FUNCTION audit_management.set_tenant_context(UUID) IS 
    'Sets the tenant context for the current database session to enable RLS policies';

COMMENT ON FUNCTION audit_management.clear_tenant_context() IS 
    'Clears all tenant context settings for the current session';

COMMENT ON FUNCTION audit_management.validate_tenant_access(UUID) IS 
    'Validates that the current session has access to the specified tenant data';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop functions
DROP FUNCTION IF EXISTS audit_management.validate_tenant_access(UUID);
DROP FUNCTION IF EXISTS audit_management.clear_tenant_context();
DROP FUNCTION IF EXISTS audit_management.set_tenant_context(UUID);

-- Drop RLS policies
DROP POLICY IF EXISTS system_admin_audit_access ON audit_management.audit_events;
DROP POLICY IF EXISTS tenant_isolation_audit_events ON audit_management.audit_events;

-- Disable Row-Level Security
ALTER TABLE audit_management.audit_events DISABLE ROW LEVEL SECURITY;

-- +goose StatementEnd
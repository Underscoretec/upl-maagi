-- Migration: Fix organizations RLS policy to allow tenant creation
-- Purpose: Allow INSERT operations for new organizations while maintaining tenant isolation
-- Date: 2026-02-21
-- Issue: Creating new tenants violates RLS because the organization doesn't exist yet

-- +goose Up

-- The problem: The current policy requires id = current_tenant_id, which fails for new organizations
-- because they don't exist yet and can't match any existing tenant context.
--
-- The solution: Split the policy into separate policies for different operations:
-- 1. INSERT: Allow inserts where tenant_id = id (self-referential, the bootstrap case)
-- 2. SELECT/UPDATE/DELETE: Require id = current_tenant_id OR platform admin access

-- Drop the existing overly-restrictive policy
DROP POLICY IF EXISTS tenant_isolation ON tenant.organizations;
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;

-- Policy 1: Allow INSERT when tenant_id = id (self-referential organization creation)
-- This handles the bootstrap case where an organization is creating itself
CREATE POLICY tenant_creation ON tenant.organizations
    FOR INSERT
    WITH CHECK (tenant_id = id);

-- Policy 2: Normal tenant isolation for SELECT/UPDATE/DELETE
-- Users can only access their own organization (where id matches their tenant context)
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR SELECT
    USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY tenant_update ON tenant.organizations
    FOR UPDATE
    USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID)
    WITH CHECK (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY tenant_delete ON tenant.organizations
    FOR DELETE
    USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Policy 3: Platform administrators can read all organizations (cross-tenant)
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT
    USING (current_setting('app.current_user_role', true) = 'platform_administrator');

-- Add helpful comments
COMMENT ON POLICY tenant_creation ON tenant.organizations IS
    'Allows INSERT when tenant_id = id (self-referential organization creation)';
COMMENT ON POLICY tenant_isolation ON tenant.organizations IS
    'Restricts SELECT to organization matching current tenant context';
COMMENT ON POLICY platform_admin_readonly ON tenant.organizations IS
    'Allows platform administrators to read all organizations';

-- +goose Down

-- Restore the original restrictive policies
DROP POLICY IF EXISTS tenant_creation ON tenant.organizations;
DROP POLICY IF EXISTS tenant_isolation ON tenant.organizations;
DROP POLICY IF EXISTS tenant_update ON tenant.organizations;
DROP POLICY IF EXISTS tenant_delete ON tenant.organizations;
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;

-- Recreate the original policies from migration 20260201160000
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR ALL USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

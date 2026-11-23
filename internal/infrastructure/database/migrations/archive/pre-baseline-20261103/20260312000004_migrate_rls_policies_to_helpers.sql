-- +goose Up
-- Migration: Rewrite RLS policies to use app.current_tenant() helper
-- Purpose: Replace inline NULLIF(current_setting(...))::UUID with the
--          SECURITY DEFINER helper function from migration 000001. This
--          centralizes the tenant context lookup and ensures consistent
--          behavior regardless of the calling role.
-- Phase: 8.4.2 from vault-dynamic-credentials-plan.md
-- Date: 2026-03-12
-- Scope: 5 high-traffic tables (batch 1). Remaining tables in future PRs.

-- owner.owners — tenant_isolation
DROP POLICY IF EXISTS tenant_isolation ON owner.owners;
CREATE POLICY tenant_isolation ON owner.owners
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.properties — tenant_isolation
DROP POLICY IF EXISTS tenant_isolation ON property.properties;
CREATE POLICY tenant_isolation ON property.properties
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.leases — tenant_isolation
DROP POLICY IF EXISTS tenant_isolation ON rental.leases;
CREATE POLICY tenant_isolation ON rental.leases
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.invoices — tenant_isolation
DROP POLICY IF EXISTS tenant_isolation ON financial.invoices;
CREATE POLICY tenant_isolation ON financial.invoices
    FOR ALL USING (tenant_id = app.current_tenant());

-- user_management.users — tenant_isolation + platform_admin_readonly
DROP POLICY IF EXISTS tenant_isolation ON user_management.users;
CREATE POLICY tenant_isolation ON user_management.users
    FOR ALL USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (app.current_user_role() = 'Platform Administrator');

-- +goose Down
-- Revert to inline expressions

DROP POLICY IF EXISTS tenant_isolation ON owner.owners;
CREATE POLICY tenant_isolation ON owner.owners
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.properties;
CREATE POLICY tenant_isolation ON property.properties
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.leases;
CREATE POLICY tenant_isolation ON rental.leases
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.invoices;
CREATE POLICY tenant_isolation ON financial.invoices
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON user_management.users;
CREATE POLICY tenant_isolation ON user_management.users
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'Platform Administrator');

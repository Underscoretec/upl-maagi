-- Migration: Enable Row-Level Security for multi-tenant isolation
-- Purpose: Defense-in-depth tenant isolation at database level
-- Date: 2026-02-01
-- Triggered by: Cross-tenant data leak via unparenthesized OR in GORM queries

-- +goose Up

-- ============================================================================
-- STEP 1: Create non-superuser application role
-- RLS is bypassed for superusers and table owners, so the app must connect
-- as a role that is neither.
-- ============================================================================

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        -- Default development password - CI/CD overrides this for production via ALTER ROLE
        -- See: .github/workflows/deploy-vps*.yml "Configure RLS application role"
        CREATE ROLE maagi_app LOGIN PASSWORD 'maggi_password' NOSUPERUSER NOCREATEDB NOCREATEROLE;
    END IF;
END $$;
-- +goose StatementEnd

-- Grant connect (use dynamic SQL to reference current database)
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO maagi_app', current_database());
END $$;
-- +goose StatementEnd

-- Grant usage on all application schemas
GRANT USAGE ON SCHEMA
    tenant, user_management, auth, owner, property, rental,
    financial, maintenance, tax, files, audit_management,
    messaging, documents_management, import_management,
    reporting, health_management, notifications
TO maagi_app;

-- Grant DML on all existing tables in each schema
-- +goose StatementBegin
DO $$
DECLARE
    schema_name TEXT;
    schemas TEXT[] := ARRAY[
        'tenant', 'user_management', 'auth', 'owner', 'property', 'rental',
        'financial', 'maintenance', 'tax', 'files', 'audit_management',
        'messaging', 'documents_management', 'import_management',
        'reporting', 'health_management', 'notifications'
    ];
BEGIN
    FOREACH schema_name IN ARRAY schemas LOOP
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO maagi_app', schema_name);
        EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO maagi_app', schema_name);
        -- Ensure future tables also get grants
        EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app', schema_name);
        EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO maagi_app', schema_name);
    END LOOP;
END $$;
-- +goose StatementEnd

-- Grant execute on functions (needed for set_tenant_context etc.)
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA audit_management TO maagi_app;

-- ============================================================================
-- STEP 2: Create shared tenant context functions in public schema
-- ============================================================================

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.set_tenant_context(
    p_tenant_id UUID,
    p_user_role TEXT DEFAULT ''
) RETURNS void AS $$
BEGIN
    PERFORM set_config('app.current_tenant_id', p_tenant_id::text, true);  -- true = local to transaction
    IF p_user_role != '' THEN
        PERFORM set_config('app.current_user_role', p_user_role, true);
    END IF;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.clear_tenant_context() RETURNS void AS $$
BEGIN
    PERFORM set_config('app.current_tenant_id', '', true);
    PERFORM set_config('app.current_user_role', '', true);
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION public.set_tenant_context(UUID, TEXT) TO maagi_app;
GRANT EXECUTE ON FUNCTION public.clear_tenant_context() TO maagi_app;

COMMENT ON FUNCTION public.set_tenant_context IS
    'Sets tenant context for RLS policies. Must be called at the start of each request/transaction.';

-- ============================================================================
-- STEP 3: Enable RLS + create policies on Tier 1 tables (direct tenant_id)
-- Using FORCE ROW LEVEL SECURITY to enforce even for table owner
-- ============================================================================

-- Helper: reusable policy expression
-- Tenant match: tenant_id = current_setting('app.current_tenant_id', true)::UUID
-- Platform admin read: current_setting('app.current_user_role', true) = 'platform_administrator'

-- ---------- OWNER SCHEMA ----------

ALTER TABLE owner.owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owners FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owners
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE owner.owner_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_groups FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_groups
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- PROPERTY SCHEMA ----------

ALTER TABLE property.properties ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.properties FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.properties
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.units ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.units FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.units
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.sales_listings ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.sales_listings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.sales_listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.rental_listings ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.rental_listings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.rental_listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.sales_offers ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.sales_offers FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.sales_offers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.rental_applications ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.rental_applications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.rental_applications
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE property.property_viewings ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.property_viewings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.property_viewings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- RENTAL SCHEMA ----------

ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.leases FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.leases
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE rental.renters ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.renters FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.renters
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE rental.prospects ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.prospects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.prospects
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- FINANCIAL SCHEMA ----------

ALTER TABLE financial.invoices ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.invoices FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.invoices
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payments
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.transactions ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.transactions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.transactions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.bank_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.bank_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.expense_categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.expense_categories FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.expense_categories
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.budgets ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.budgets FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.budgets
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- MAINTENANCE SCHEMA ----------

ALTER TABLE maintenance.maintenance_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE maintenance.maintenance_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON maintenance.maintenance_requests
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE maintenance.work_orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE maintenance.work_orders FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON maintenance.work_orders
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE maintenance.contractors ENABLE ROW LEVEL SECURITY;
ALTER TABLE maintenance.contractors FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON maintenance.contractors
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE maintenance.preventive_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE maintenance.preventive_schedules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON maintenance.preventive_schedules
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- TAX SCHEMA ----------

ALTER TABLE tax.property_tax_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.property_tax_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.property_tax_accounts
    FOR ALL USING (
        owner_id IN (
            SELECT id FROM owner.owners
            WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
        )
    );

-- ---------- AUTH SCHEMA ----------

ALTER TABLE auth.sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth.sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON auth.sessions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ---------- IMPORT SCHEMA ----------

ALTER TABLE import_management.import_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_management.import_jobs FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON import_management.import_jobs
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ============================================================================
-- STEP 4: Platform Administrator read-only cross-tenant access
-- Only on administrative/oversight tables, NOT business data
-- ============================================================================

-- tenant.organizations: Platform admin can list all tenants
-- (Drop existing policy first since it was created without system admin access)
DROP POLICY IF EXISTS tenant_isolation_organizations ON tenant.organizations;
ALTER TABLE tenant.organizations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR ALL USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

-- tenant.tenant_settings: Platform admin can view settings
DROP POLICY IF EXISTS tenant_isolation_settings ON tenant.tenant_settings;
ALTER TABLE tenant.tenant_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.tenant_settings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

-- user_management.users: Platform admin can manage users across tenants
-- First add missing policies (RLS was enabled but no policies existed)
CREATE POLICY tenant_isolation ON user_management.users
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_admin_readonly ON user_management.users
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');
ALTER TABLE user_management.users FORCE ROW LEVEL SECURITY;

-- user_management.roles: Platform admin can view roles across tenants
CREATE POLICY tenant_isolation ON user_management.roles
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');
ALTER TABLE user_management.roles FORCE ROW LEVEL SECURITY;

-- audit_management.audit_events: Platform admin can view all audit logs
-- (Drop existing policies and recreate consistently)
DROP POLICY IF EXISTS tenant_isolation_audit_events ON audit_management.audit_events;
DROP POLICY IF EXISTS system_admin_audit_access ON audit_management.audit_events;
ALTER TABLE audit_management.audit_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON audit_management.audit_events
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (current_setting('app.current_user_role', true) = 'platform_administrator');

-- files.files: Fix the no-op COALESCE policy
DROP POLICY IF EXISTS tenant_isolation_files ON files.files;
ALTER TABLE files.files FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON files.files
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- ============================================================================
-- STEP 5: Fix user_management junction tables (RLS enabled but no policies)
-- These don't have tenant_id, so disable RLS (they're protected via FK joins)
-- ============================================================================

ALTER TABLE user_management.role_permissions DISABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_roles DISABLE ROW LEVEL SECURITY;

-- +goose Down

-- Reverse: Disable RLS on all tables, drop policies, drop role

-- Owner schema
DROP POLICY IF EXISTS tenant_isolation ON owner.owners;
ALTER TABLE owner.owners DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_groups;
ALTER TABLE owner.owner_groups DISABLE ROW LEVEL SECURITY;

-- Property schema
DROP POLICY IF EXISTS tenant_isolation ON property.properties;
ALTER TABLE property.properties DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.units;
ALTER TABLE property.units DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.sales_listings;
ALTER TABLE property.sales_listings DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.rental_listings;
ALTER TABLE property.rental_listings DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.sales_offers;
ALTER TABLE property.sales_offers DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.rental_applications;
ALTER TABLE property.rental_applications DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.property_viewings;
ALTER TABLE property.property_viewings DISABLE ROW LEVEL SECURITY;

-- Rental schema
DROP POLICY IF EXISTS tenant_isolation ON rental.leases;
ALTER TABLE rental.leases DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.renters;
ALTER TABLE rental.renters DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.prospects;
ALTER TABLE rental.prospects DISABLE ROW LEVEL SECURITY;

-- Financial schema
DROP POLICY IF EXISTS tenant_isolation ON financial.invoices;
ALTER TABLE financial.invoices DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.payments;
ALTER TABLE financial.payments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.transactions;
ALTER TABLE financial.transactions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.bank_accounts;
ALTER TABLE financial.bank_accounts DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.expense_categories;
ALTER TABLE financial.expense_categories DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.budgets;
ALTER TABLE financial.budgets DISABLE ROW LEVEL SECURITY;

-- Maintenance schema
DROP POLICY IF EXISTS tenant_isolation ON maintenance.maintenance_requests;
ALTER TABLE maintenance.maintenance_requests DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON maintenance.work_orders;
ALTER TABLE maintenance.work_orders DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON maintenance.contractors;
ALTER TABLE maintenance.contractors DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON maintenance.preventive_schedules;
ALTER TABLE maintenance.preventive_schedules DISABLE ROW LEVEL SECURITY;

-- Tax schema
DROP POLICY IF EXISTS tenant_isolation ON tax.property_tax_accounts;
ALTER TABLE tax.property_tax_accounts DISABLE ROW LEVEL SECURITY;

-- Auth schema
DROP POLICY IF EXISTS tenant_isolation ON auth.sessions;
ALTER TABLE auth.sessions DISABLE ROW LEVEL SECURITY;

-- Import schema
DROP POLICY IF EXISTS tenant_isolation ON import_management.import_jobs;
ALTER TABLE import_management.import_jobs DISABLE ROW LEVEL SECURITY;

-- Tenant schema (restore original policies)
DROP POLICY IF EXISTS tenant_isolation ON tenant.organizations;
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
ALTER TABLE tenant.organizations DISABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.organizations ENABLE ROW LEVEL SECURITY;
-- +goose StatementBegin
CREATE POLICY tenant_isolation_organizations ON tenant.organizations
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON tenant.tenant_settings;
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
ALTER TABLE tenant.tenant_settings DISABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.tenant_settings ENABLE ROW LEVEL SECURITY;
-- +goose StatementBegin
CREATE POLICY tenant_isolation_settings ON tenant.tenant_settings
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
-- +goose StatementEnd

-- User management (restore to RLS enabled but no policies)
DROP POLICY IF EXISTS tenant_isolation ON user_management.users;
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.users;
DROP POLICY IF EXISTS tenant_isolation ON user_management.roles;
DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
ALTER TABLE user_management.role_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_roles ENABLE ROW LEVEL SECURITY;

-- Audit management (restore original policies)
DROP POLICY IF EXISTS tenant_isolation ON audit_management.audit_events;
DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
-- +goose StatementBegin
CREATE POLICY tenant_isolation_audit_events ON audit_management.audit_events
    FOR ALL TO CURRENT_USER
    USING (tenant_id = current_setting('app.current_tenant_id', true)::UUID);
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY system_admin_audit_access ON audit_management.audit_events
    FOR ALL TO CURRENT_USER
    USING (
        current_setting('app.current_user_role', true) = 'system_admin' OR
        current_setting('app.bypass_tenant_isolation', true)::boolean = true
    );
-- +goose StatementEnd

-- Files (restore original policy)
DROP POLICY IF EXISTS tenant_isolation ON files.files;
-- +goose StatementBegin
CREATE POLICY tenant_isolation_files ON files.files
    FOR ALL
    USING (tenant_id = COALESCE(
        (current_setting('app.current_tenant_id', true))::uuid,
        tenant_id
    ));
-- +goose StatementEnd

-- Drop functions
DROP FUNCTION IF EXISTS public.set_tenant_context(UUID, TEXT);
DROP FUNCTION IF EXISTS public.clear_tenant_context();

-- Drop app role (revoke first)
-- +goose StatementBegin
DO $$
DECLARE
    schema_name TEXT;
    schemas TEXT[] := ARRAY[
        'tenant', 'user_management', 'auth', 'owner', 'property', 'rental',
        'financial', 'maintenance', 'tax', 'files', 'audit_management',
        'messaging', 'documents_management', 'import_management',
        'reporting', 'health_management', 'notifications'
    ];
BEGIN
    FOREACH schema_name IN ARRAY schemas LOOP
        EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM maagi_app', schema_name);
        EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA %I FROM maagi_app', schema_name);
        EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM maagi_app', schema_name);
    END LOOP;
END $$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('REVOKE CONNECT ON DATABASE %I FROM maagi_app', current_database());
END $$;
-- +goose StatementEnd
DROP ROLE IF EXISTS maagi_app;

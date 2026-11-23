-- +goose Up
-- Migration: RLS Wave 4 — Fix Missing FORCE + Migrate Remaining Policies
-- Purpose: (A) Add FORCE ROW LEVEL SECURITY to 10 tables that have RLS + policy
--          but were missing FORCE. (B) Migrate remaining inline NULLIF(...) policies
--          to use app.current_tenant() helper for consistency.
-- Phase: 9.4 from rls-expansion-plan.md
-- Date: 2026-03-18
--
-- Note: documents_management.brand_settings moved to Wave 3 (had no RLS at all).

-- ========== PART A: Add missing FORCE ROW LEVEL SECURITY ==========

ALTER TABLE rental.lease_amendments FORCE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_transfers FORCE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_party_events FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.agency_accounts FORCE ROW LEVEL SECURITY;
ALTER TABLE documents_management.document_automation_settings FORCE ROW LEVEL SECURITY;
ALTER TABLE engagement.engagements FORCE ROW LEVEL SECURITY;
ALTER TABLE sales.listings FORCE ROW LEVEL SECURITY;
ALTER TABLE sales.offers FORCE ROW LEVEL SECURITY;
ALTER TABLE sales.viewings FORCE ROW LEVEL SECURITY;
ALTER TABLE sales.transactions FORCE ROW LEVEL SECURITY;

-- ========== PART B: Migrate remaining inline policies to app.current_tenant() ==========
-- Phase 8.4.2 migrated 5 tables (owners, properties, leases, invoices, users).
-- This migrates the rest.

-- owner.owner_groups
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_groups;
CREATE POLICY tenant_isolation ON owner.owner_groups
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.units
DROP POLICY IF EXISTS tenant_isolation ON property.units;
CREATE POLICY tenant_isolation ON property.units
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.sales_listings
DROP POLICY IF EXISTS tenant_isolation ON property.sales_listings;
CREATE POLICY tenant_isolation ON property.sales_listings
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.rental_listings
DROP POLICY IF EXISTS tenant_isolation ON property.rental_listings;
CREATE POLICY tenant_isolation ON property.rental_listings
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.sales_offers
DROP POLICY IF EXISTS tenant_isolation ON property.sales_offers;
CREATE POLICY tenant_isolation ON property.sales_offers
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.rental_applications
DROP POLICY IF EXISTS tenant_isolation ON property.rental_applications;
CREATE POLICY tenant_isolation ON property.rental_applications
    FOR ALL USING (tenant_id = app.current_tenant());

-- property.property_viewings
DROP POLICY IF EXISTS tenant_isolation ON property.property_viewings;
CREATE POLICY tenant_isolation ON property.property_viewings
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.renters
DROP POLICY IF EXISTS tenant_isolation ON rental.renters;
CREATE POLICY tenant_isolation ON rental.renters
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.prospects
DROP POLICY IF EXISTS tenant_isolation ON rental.prospects;
CREATE POLICY tenant_isolation ON rental.prospects
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.lease_amendments
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_amendments;
CREATE POLICY tenant_isolation ON rental.lease_amendments
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.lease_transfers
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_transfers;
CREATE POLICY tenant_isolation ON rental.lease_transfers
    FOR ALL USING (tenant_id = app.current_tenant());

-- rental.lease_party_events
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_party_events;
CREATE POLICY tenant_isolation ON rental.lease_party_events
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.payments
DROP POLICY IF EXISTS tenant_isolation ON financial.payments;
CREATE POLICY tenant_isolation ON financial.payments
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.transactions
DROP POLICY IF EXISTS tenant_isolation ON financial.transactions;
CREATE POLICY tenant_isolation ON financial.transactions
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.bank_accounts
DROP POLICY IF EXISTS tenant_isolation ON financial.bank_accounts;
CREATE POLICY tenant_isolation ON financial.bank_accounts
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.expense_categories
DROP POLICY IF EXISTS tenant_isolation ON financial.expense_categories;
CREATE POLICY tenant_isolation ON financial.expense_categories
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.budgets
DROP POLICY IF EXISTS tenant_isolation ON financial.budgets;
CREATE POLICY tenant_isolation ON financial.budgets
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.renter_accounts
DROP POLICY IF EXISTS tenant_isolation ON financial.renter_accounts;
CREATE POLICY tenant_isolation ON financial.renter_accounts
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.owner_accounts
DROP POLICY IF EXISTS tenant_isolation ON financial.owner_accounts;
CREATE POLICY tenant_isolation ON financial.owner_accounts
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.ledger_entries
DROP POLICY IF EXISTS tenant_isolation ON financial.ledger_entries;
CREATE POLICY tenant_isolation ON financial.ledger_entries
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.agency_accounts
DROP POLICY IF EXISTS tenant_isolation ON financial.agency_accounts;
CREATE POLICY tenant_isolation ON financial.agency_accounts
    FOR ALL USING (tenant_id = app.current_tenant());

-- maintenance.maintenance_requests
DROP POLICY IF EXISTS tenant_isolation ON maintenance.maintenance_requests;
CREATE POLICY tenant_isolation ON maintenance.maintenance_requests
    FOR ALL USING (tenant_id = app.current_tenant());

-- maintenance.work_orders
DROP POLICY IF EXISTS tenant_isolation ON maintenance.work_orders;
CREATE POLICY tenant_isolation ON maintenance.work_orders
    FOR ALL USING (tenant_id = app.current_tenant());

-- maintenance.contractors
DROP POLICY IF EXISTS tenant_isolation ON maintenance.contractors;
CREATE POLICY tenant_isolation ON maintenance.contractors
    FOR ALL USING (tenant_id = app.current_tenant());

-- maintenance.preventive_schedules
DROP POLICY IF EXISTS tenant_isolation ON maintenance.preventive_schedules;
CREATE POLICY tenant_isolation ON maintenance.preventive_schedules
    FOR ALL USING (tenant_id = app.current_tenant());

-- tax.property_tax_accounts — special case: uses owner_id subquery
-- Migrate to use app.current_tenant() via owner join
DROP POLICY IF EXISTS tenant_isolation ON tax.property_tax_accounts;
CREATE POLICY tenant_isolation ON tax.property_tax_accounts
    FOR ALL USING (
        owner_id IN (
            SELECT id FROM owner.owners
            WHERE tenant_id = app.current_tenant()
        )
    );

-- auth.sessions
DROP POLICY IF EXISTS tenant_isolation ON auth.sessions;
CREATE POLICY tenant_isolation ON auth.sessions
    FOR ALL USING (tenant_id = app.current_tenant());

-- import_management.import_jobs
DROP POLICY IF EXISTS tenant_isolation ON import_management.import_jobs;
CREATE POLICY tenant_isolation ON import_management.import_jobs
    FOR ALL USING (tenant_id = app.current_tenant());

-- tenant.organizations
DROP POLICY IF EXISTS tenant_isolation ON tenant.organizations;
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR ALL USING (id = app.current_tenant());

DROP POLICY IF EXISTS tenant_update ON tenant.organizations;
CREATE POLICY tenant_update ON tenant.organizations
    FOR UPDATE USING (id = app.current_tenant());

DROP POLICY IF EXISTS tenant_delete ON tenant.organizations;
CREATE POLICY tenant_delete ON tenant.organizations
    FOR DELETE USING (id = app.current_tenant());

-- tenant.tenant_settings
DROP POLICY IF EXISTS tenant_isolation ON tenant.tenant_settings;
CREATE POLICY tenant_isolation ON tenant.tenant_settings
    FOR ALL USING (tenant_id = app.current_tenant());

-- user_management.roles
DROP POLICY IF EXISTS tenant_isolation ON user_management.roles;
CREATE POLICY tenant_isolation ON user_management.roles
    FOR ALL USING (tenant_id = app.current_tenant());

-- audit_management.audit_events
DROP POLICY IF EXISTS tenant_isolation ON audit_management.audit_events;
CREATE POLICY tenant_isolation ON audit_management.audit_events
    FOR ALL USING (tenant_id = app.current_tenant());

-- files.files
DROP POLICY IF EXISTS tenant_isolation ON files.files;
CREATE POLICY tenant_isolation ON files.files
    FOR ALL USING (tenant_id = app.current_tenant());

-- Platform admin policies — migrate from tenant.is_platform_admin() to app.current_user_role()
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (app.current_user_role() = 'Platform Administrator');

-- tenant.organizations also has tenant_update and tenant_delete policies
DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
CREATE POLICY platform_admin_update ON tenant.organizations
    FOR UPDATE USING (app.current_user_role() = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;
CREATE POLICY platform_admin_delete ON tenant.organizations
    FOR DELETE USING (app.current_user_role() = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (app.current_user_role() = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (app.current_user_role() = 'Platform Administrator');

DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (app.current_user_role() = 'Platform Administrator');

-- Engagement and sales — migrate to app.current_tenant()
DROP POLICY IF EXISTS tenant_isolation ON engagement.engagements;
CREATE POLICY tenant_isolation ON engagement.engagements
    FOR ALL USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS tenant_isolation ON sales.listings;
CREATE POLICY tenant_isolation ON sales.listings
    FOR ALL USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS tenant_isolation ON sales.offers;
CREATE POLICY tenant_isolation ON sales.offers
    FOR ALL USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS tenant_isolation ON sales.viewings;
CREATE POLICY tenant_isolation ON sales.viewings
    FOR ALL USING (tenant_id = app.current_tenant());

DROP POLICY IF EXISTS tenant_isolation ON sales.transactions;
CREATE POLICY tenant_isolation ON sales.transactions
    FOR ALL USING (tenant_id = app.current_tenant());

-- Documents management — migrate existing policies
-- brand_settings: RLS created in Wave 3 with app.current_tenant() — no migration needed.

DROP POLICY IF EXISTS tenant_isolation ON documents_management.document_automation_settings;
CREATE POLICY tenant_isolation ON documents_management.document_automation_settings
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

-- Part A: Remove FORCE (revert to non-FORCE state)
-- Note: We can't easily "un-FORCE" without disabling and re-enabling RLS,
-- so we just leave FORCE in place on rollback. The policies revert below.

-- Part B: Revert policies to inline NULLIF(...) expressions

DROP POLICY IF EXISTS tenant_isolation ON owner.owner_groups;
CREATE POLICY tenant_isolation ON owner.owner_groups
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.units;
CREATE POLICY tenant_isolation ON property.units
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.sales_listings;
CREATE POLICY tenant_isolation ON property.sales_listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.rental_listings;
CREATE POLICY tenant_isolation ON property.rental_listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.sales_offers;
CREATE POLICY tenant_isolation ON property.sales_offers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.rental_applications;
CREATE POLICY tenant_isolation ON property.rental_applications
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON property.property_viewings;
CREATE POLICY tenant_isolation ON property.property_viewings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.renters;
CREATE POLICY tenant_isolation ON rental.renters
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.prospects;
CREATE POLICY tenant_isolation ON rental.prospects
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.lease_amendments;
CREATE POLICY tenant_isolation ON rental.lease_amendments
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.lease_transfers;
CREATE POLICY tenant_isolation ON rental.lease_transfers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON rental.lease_party_events;
CREATE POLICY tenant_isolation ON rental.lease_party_events
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.payments;
CREATE POLICY tenant_isolation ON financial.payments
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.transactions;
CREATE POLICY tenant_isolation ON financial.transactions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.bank_accounts;
CREATE POLICY tenant_isolation ON financial.bank_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.expense_categories;
CREATE POLICY tenant_isolation ON financial.expense_categories
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.budgets;
CREATE POLICY tenant_isolation ON financial.budgets
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.renter_accounts;
CREATE POLICY tenant_isolation ON financial.renter_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.owner_accounts;
CREATE POLICY tenant_isolation ON financial.owner_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.ledger_entries;
CREATE POLICY tenant_isolation ON financial.ledger_entries
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.agency_accounts;
CREATE POLICY tenant_isolation ON financial.agency_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON maintenance.maintenance_requests;
CREATE POLICY tenant_isolation ON maintenance.maintenance_requests
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON maintenance.work_orders;
CREATE POLICY tenant_isolation ON maintenance.work_orders
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON maintenance.contractors;
CREATE POLICY tenant_isolation ON maintenance.contractors
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON maintenance.preventive_schedules;
CREATE POLICY tenant_isolation ON maintenance.preventive_schedules
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON tax.property_tax_accounts;
CREATE POLICY tenant_isolation ON tax.property_tax_accounts
    FOR ALL USING (
        owner_id IN (
            SELECT id FROM owner.owners
            WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
        )
    );

DROP POLICY IF EXISTS tenant_isolation ON auth.sessions;
CREATE POLICY tenant_isolation ON auth.sessions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON import_management.import_jobs;
CREATE POLICY tenant_isolation ON import_management.import_jobs
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON tenant.organizations;
CREATE POLICY tenant_isolation ON tenant.organizations
    FOR ALL USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_update ON tenant.organizations;
CREATE POLICY tenant_update ON tenant.organizations
    FOR UPDATE USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_delete ON tenant.organizations;
CREATE POLICY tenant_delete ON tenant.organizations
    FOR DELETE USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON tenant.tenant_settings;
CREATE POLICY tenant_isolation ON tenant.tenant_settings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON user_management.roles;
CREATE POLICY tenant_isolation ON user_management.roles
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON audit_management.audit_events;
CREATE POLICY tenant_isolation ON audit_management.audit_events
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON files.files;
CREATE POLICY tenant_isolation ON files.files
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Platform admin policies — revert to tenant.is_platform_admin()
DROP POLICY IF EXISTS platform_admin_readonly ON tenant.organizations;
CREATE POLICY platform_admin_readonly ON tenant.organizations
    FOR SELECT USING (tenant.is_platform_admin());

DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
CREATE POLICY platform_admin_update ON tenant.organizations
    FOR UPDATE USING (tenant.is_platform_admin());

DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;
CREATE POLICY platform_admin_delete ON tenant.organizations
    FOR DELETE USING (tenant.is_platform_admin());

DROP POLICY IF EXISTS platform_admin_readonly ON tenant.tenant_settings;
CREATE POLICY platform_admin_readonly ON tenant.tenant_settings
    FOR SELECT USING (tenant.is_platform_admin());

DROP POLICY IF EXISTS platform_admin_readonly ON user_management.roles;
CREATE POLICY platform_admin_readonly ON user_management.roles
    FOR SELECT USING (tenant.is_platform_admin());

DROP POLICY IF EXISTS platform_admin_readonly ON audit_management.audit_events;
CREATE POLICY platform_admin_readonly ON audit_management.audit_events
    FOR SELECT USING (tenant.is_platform_admin());

-- Engagement/sales/docs revert
DROP POLICY IF EXISTS tenant_isolation ON engagement.engagements;
CREATE POLICY tenant_isolation ON engagement.engagements
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON sales.listings;
CREATE POLICY tenant_isolation ON sales.listings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON sales.offers;
CREATE POLICY tenant_isolation ON sales.offers
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON sales.viewings;
CREATE POLICY tenant_isolation ON sales.viewings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

DROP POLICY IF EXISTS tenant_isolation ON sales.transactions;
CREATE POLICY tenant_isolation ON sales.transactions
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- brand_settings: owned by Wave 3, not reverted here.

DROP POLICY IF EXISTS tenant_isolation ON documents_management.document_automation_settings;
CREATE POLICY tenant_isolation ON documents_management.document_automation_settings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

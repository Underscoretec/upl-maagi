-- +goose Up
-- Migration: RLS Wave 1 — P0 Sensitive Financial & Document Tables
-- Purpose: Enable RLS + FORCE + tenant_isolation policy on 15 tables with
--          tenant_id that are currently unprotected. Covers owner financial,
--          documents_management, financial, and notifications schemas.
-- Phase: 9.1 from rls-expansion-plan.md
-- Date: 2026-03-18
--
-- FK-only tables excluded (no tenant_id column — deferred to Wave 5):
--   owner.agreement_amendments (FK to management_agreements)
--   owner.agreement_notifications (FK to management_agreements)
--   owner.agreement_metrics (FK to management_agreements)
--   owner.tenant_payment_status (tenant_id is FK to renter_profiles, not multi-tenancy)
--   owner.legal_documents (FK to owners)
--   owner.owner_messages (FK to owners)
--   owner.owner_activities (FK to owners)

-- ========== OWNER SCHEMA (8 tables) ==========

ALTER TABLE owner.owner_statements ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_statements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_statements
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_rental_incomes ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_rental_incomes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_rental_incomes
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_adjustments ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_adjustments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_adjustments
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.payment_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.payment_schedules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.payment_schedules
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.management_agreements ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.management_agreements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.management_agreements
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.agreement_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.agreement_templates FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.agreement_templates
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_group_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_group_members FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_group_members
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.encryption_audit ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.encryption_audit FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.encryption_audit
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== FINANCIAL SCHEMA (4 tables) ==========

ALTER TABLE financial.commissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.commissions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.commissions
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE financial.recurring_invoice_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.recurring_invoice_schedules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.recurring_invoice_schedules
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE financial.invoice_html_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.invoice_html_templates FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.invoice_html_templates
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE financial.revenues ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.revenues FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.revenues
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== DOCUMENTS_MANAGEMENT SCHEMA (2 tables) ==========

ALTER TABLE documents_management.documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE documents_management.documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON documents_management.documents
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE documents_management.templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE documents_management.templates FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON documents_management.templates
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== NOTIFICATIONS SCHEMA (1 table) ==========

ALTER TABLE notifications.notifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE notifications.notifications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON notifications.notifications
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

-- Owner schema
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_statements;
ALTER TABLE owner.owner_statements DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_rental_incomes;
ALTER TABLE owner.owner_rental_incomes DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_adjustments;
ALTER TABLE owner.owner_adjustments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.payment_schedules;
ALTER TABLE owner.payment_schedules DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.management_agreements;
ALTER TABLE owner.management_agreements DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.agreement_templates;
ALTER TABLE owner.agreement_templates DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_group_members;
ALTER TABLE owner.owner_group_members DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.encryption_audit;
ALTER TABLE owner.encryption_audit DISABLE ROW LEVEL SECURITY;

-- Financial schema
DROP POLICY IF EXISTS tenant_isolation ON financial.commissions;
ALTER TABLE financial.commissions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.recurring_invoice_schedules;
ALTER TABLE financial.recurring_invoice_schedules DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.invoice_html_templates;
ALTER TABLE financial.invoice_html_templates DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON financial.revenues;
ALTER TABLE financial.revenues DISABLE ROW LEVEL SECURITY;

-- Documents management schema
DROP POLICY IF EXISTS tenant_isolation ON documents_management.documents;
ALTER TABLE documents_management.documents DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON documents_management.templates;
ALTER TABLE documents_management.templates DISABLE ROW LEVEL SECURITY;

-- Notifications schema
DROP POLICY IF EXISTS tenant_isolation ON notifications.notifications;
ALTER TABLE notifications.notifications DISABLE ROW LEVEL SECURITY;

-- +goose Up
-- Migration: RLS Wave 3 — P2 Auth, Tax, Health, Reporting & Remaining
-- Purpose: Enable RLS + FORCE + tenant_isolation policy on 33 tables covering
--          user_management (auth + permissions), auth, tax (all), property,
--          tenant, health_management, reporting, audit_management, financial,
--          and documents_management schemas.
--
-- FK-only tables excluded (no tenant_id column — deferred to Wave 5):
--   user_management.role_hierarchy (FK to roles via parent_role_id/child_role_id)
--   user_management.user_sessions (FK to users, no tenant_id)
--   reporting.platform_analytics_snapshots (platform-wide aggregate, no tenant_id)
-- Phase: 9.3 from rls-expansion-plan.md
-- Date: 2026-03-18
--
-- Note: user_management auth tables (magic_links, otp_codes, etc.) are accessed
-- via SuperDB for pre-authentication flows. Adding RLS here provides defense-in-depth
-- without breaking those flows (SuperDB bypasses RLS as superuser).

-- ========== USER_MANAGEMENT SCHEMA — Auth + Permissions (8 tables) ==========

ALTER TABLE user_management.activation_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.activation_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.activation_codes
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.magic_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.magic_links FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.magic_links
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.onboarding_progress ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.onboarding_progress FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.onboarding_progress
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.otp_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.otp_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.otp_codes
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.password_reset_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.password_reset_tokens FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.password_reset_tokens
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.tenant_policy_overrides ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.tenant_policy_overrides FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.tenant_policy_overrides
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.permissions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.permissions
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.permission_cache ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.permission_cache FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.permission_cache
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== AUTH SCHEMA (3 tables) ==========

ALTER TABLE auth.api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth.api_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON auth.api_keys
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE auth.passkey_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth.passkey_credentials FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON auth.passkey_credentials
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE auth.passkey_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth.passkey_sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON auth.passkey_sessions
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== TAX SCHEMA (11 tables) ==========

ALTER TABLE tax.tax_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_accounts
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_account_management_periods ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_account_management_periods FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_account_management_periods
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.property_assessments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.property_assessments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.property_assessments
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_declarations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_declarations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_declarations
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_documents
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_exemptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_exemptions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_exemptions
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_installments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_installments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_installments
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_legal_proceedings ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_legal_proceedings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_legal_proceedings
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_payment_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_payment_schedules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_payment_schedules
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_payments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_payments
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE tax.tax_reminders ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_reminders FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_reminders
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== PROPERTY SCHEMA (3 tables) ==========

ALTER TABLE property.property_code_audit ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.property_code_audit FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.property_code_audit
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE property.property_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.property_documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.property_documents
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE property.property_images ENABLE ROW LEVEL SECURITY;
ALTER TABLE property.property_images FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON property.property_images
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== TENANT SCHEMA (1 table) ==========

ALTER TABLE tenant.registrations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant.registrations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant.registrations
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== HEALTH_MANAGEMENT SCHEMA (3 tables) ==========

ALTER TABLE health_management.health_metrics ENABLE ROW LEVEL SECURITY;
ALTER TABLE health_management.health_metrics FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON health_management.health_metrics
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE health_management.service_health_snapshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE health_management.service_health_snapshots FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON health_management.service_health_snapshots
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE health_management.tenant_health_scores ENABLE ROW LEVEL SECURITY;
ALTER TABLE health_management.tenant_health_scores FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON health_management.tenant_health_scores
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== REPORTING SCHEMA (1 table) ==========
-- platform_analytics_snapshots is platform-wide (no tenant_id) — excluded.

ALTER TABLE reporting.tenant_usage_analytics ENABLE ROW LEVEL SECURITY;
ALTER TABLE reporting.tenant_usage_analytics FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON reporting.tenant_usage_analytics
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== AUDIT_MANAGEMENT SCHEMA (1 table) ==========

ALTER TABLE audit_management.authorization_decisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_management.authorization_decisions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON audit_management.authorization_decisions
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== FINANCIAL SCHEMA (1 table) ==========

ALTER TABLE financial.invoice_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.invoice_items FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.invoice_items
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== DOCUMENTS_MANAGEMENT SCHEMA (1 table) ==========

ALTER TABLE documents_management.brand_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE documents_management.brand_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON documents_management.brand_settings
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

-- User management schema
DROP POLICY IF EXISTS tenant_isolation ON user_management.activation_codes;
ALTER TABLE user_management.activation_codes DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.magic_links;
ALTER TABLE user_management.magic_links DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.onboarding_progress;
ALTER TABLE user_management.onboarding_progress DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.otp_codes;
ALTER TABLE user_management.otp_codes DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.password_reset_tokens;
ALTER TABLE user_management.password_reset_tokens DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.tenant_policy_overrides;
ALTER TABLE user_management.tenant_policy_overrides DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.permissions;
ALTER TABLE user_management.permissions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.permission_cache;
ALTER TABLE user_management.permission_cache DISABLE ROW LEVEL SECURITY;

-- Auth schema
DROP POLICY IF EXISTS tenant_isolation ON auth.api_keys;
ALTER TABLE auth.api_keys DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON auth.passkey_credentials;
ALTER TABLE auth.passkey_credentials DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON auth.passkey_sessions;
ALTER TABLE auth.passkey_sessions DISABLE ROW LEVEL SECURITY;

-- Tax schema
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_accounts;
ALTER TABLE tax.tax_accounts DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_account_management_periods;
ALTER TABLE tax.tax_account_management_periods DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.property_assessments;
ALTER TABLE tax.property_assessments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_declarations;
ALTER TABLE tax.tax_declarations DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_documents;
ALTER TABLE tax.tax_documents DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_exemptions;
ALTER TABLE tax.tax_exemptions DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_installments;
ALTER TABLE tax.tax_installments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_legal_proceedings;
ALTER TABLE tax.tax_legal_proceedings DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_payment_schedules;
ALTER TABLE tax.tax_payment_schedules DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_payments;
ALTER TABLE tax.tax_payments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_reminders;
ALTER TABLE tax.tax_reminders DISABLE ROW LEVEL SECURITY;

-- Property schema
DROP POLICY IF EXISTS tenant_isolation ON property.property_code_audit;
ALTER TABLE property.property_code_audit DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.property_documents;
ALTER TABLE property.property_documents DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON property.property_images;
ALTER TABLE property.property_images DISABLE ROW LEVEL SECURITY;

-- Tenant schema
DROP POLICY IF EXISTS tenant_isolation ON tenant.registrations;
ALTER TABLE tenant.registrations DISABLE ROW LEVEL SECURITY;

-- Health management schema
DROP POLICY IF EXISTS tenant_isolation ON health_management.health_metrics;
ALTER TABLE health_management.health_metrics DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON health_management.service_health_snapshots;
ALTER TABLE health_management.service_health_snapshots DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON health_management.tenant_health_scores;
ALTER TABLE health_management.tenant_health_scores DISABLE ROW LEVEL SECURITY;

-- Reporting schema
DROP POLICY IF EXISTS tenant_isolation ON reporting.tenant_usage_analytics;
ALTER TABLE reporting.tenant_usage_analytics DISABLE ROW LEVEL SECURITY;

-- Audit management schema
DROP POLICY IF EXISTS tenant_isolation ON audit_management.authorization_decisions;
ALTER TABLE audit_management.authorization_decisions DISABLE ROW LEVEL SECURITY;

-- Financial schema
DROP POLICY IF EXISTS tenant_isolation ON financial.invoice_items;
ALTER TABLE financial.invoice_items DISABLE ROW LEVEL SECURITY;

-- Documents management schema
DROP POLICY IF EXISTS tenant_isolation ON documents_management.brand_settings;
ALTER TABLE documents_management.brand_settings DISABLE ROW LEVEL SECURITY;

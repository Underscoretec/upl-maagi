-- +goose Up
-- Migration: RLS Wave 2 — P1 Business Data & Messaging
-- Purpose: Enable RLS + FORCE + tenant_isolation policy on remaining tables
--          with tenant_id that are still unprotected after Wave 1.
-- Phase: 9.2 from rls-expansion-plan.md
-- Date: 2026-03-18
--
-- Excluded (no tenant_id or not multi-tenancy):
--   messaging.event_inbox / event_outbox — cross-tenant event bus, SuperDB
--   owner.tenant_payment_status — tenant_id FK points to rental.renters, not organizations
--   messaging.conversation_participants, messages, announcement_acknowledgments,
--   schedule_definitions, schedule_execution_history — no tenant_id column
--   user_management.permissions, permission_cache, role_hierarchy, user_sessions,
--   cross_tenant_*, user_roles, role_permissions — no tenant_id or junction tables
--   reporting.platform_analytics_snapshots — no tenant_id
--   audit_management.audit_events_* partitions — inherit from parent

-- ========== RENTAL SCHEMA ==========

ALTER TABLE rental.renter_activations ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.renter_activations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.renter_activations
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.renter_activation_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.renter_activation_attempts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.renter_activation_attempts
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.renter_activation_notifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.renter_activation_notifications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.renter_activation_notifications
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.bulk_import_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.bulk_import_jobs FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.bulk_import_jobs
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.bulk_import_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.bulk_import_records FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.bulk_import_records
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.bulk_import_validation_reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.bulk_import_validation_reports FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.bulk_import_validation_reports
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.lease_parties ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_parties FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.lease_parties
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.prospect_lifecycle_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.prospect_lifecycle_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.prospect_lifecycle_events
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.vetting_workflows ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.vetting_workflows FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.vetting_workflows
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE rental.rent_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.rent_payments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.rent_payments
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== MESSAGING SCHEMA ==========

ALTER TABLE messaging.announcements ENABLE ROW LEVEL SECURITY;
ALTER TABLE messaging.announcements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON messaging.announcements
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE messaging.conversations ENABLE ROW LEVEL SECURITY;
ALTER TABLE messaging.conversations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON messaging.conversations
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE messaging.message_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE messaging.message_templates FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON messaging.message_templates
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE messaging.tenant_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE messaging.tenant_schedules FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON messaging.tenant_schedules
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== DOCUMENTS_MANAGEMENT SCHEMA ==========

ALTER TABLE documents_management.document_sequences ENABLE ROW LEVEL SECURITY;
ALTER TABLE documents_management.document_sequences FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON documents_management.document_sequences
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== USER_MANAGEMENT SCHEMA ==========

ALTER TABLE user_management.departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.departments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.departments
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.team_invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.team_invitations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.team_invitations
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE user_management.role_audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.role_audit_log FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.role_audit_log
    FOR ALL USING (tenant_id = app.current_tenant());

-- ========== OWNER SCHEMA (tables with real tenant_id FK to organizations) ==========

ALTER TABLE owner.legal_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.legal_documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.legal_documents
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_messages ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_messages FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_messages
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_activities ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_activities FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_activities
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.owner_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_documents
    FOR ALL USING (tenant_id = app.current_tenant());

ALTER TABLE owner.property_owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.property_owners FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.property_owners
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

-- Rental
DROP POLICY IF EXISTS tenant_isolation ON rental.renter_activations;
ALTER TABLE rental.renter_activations DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.renter_activation_attempts;
ALTER TABLE rental.renter_activation_attempts DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.renter_activation_notifications;
ALTER TABLE rental.renter_activation_notifications DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.bulk_import_jobs;
ALTER TABLE rental.bulk_import_jobs DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.bulk_import_records;
ALTER TABLE rental.bulk_import_records DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.bulk_import_validation_reports;
ALTER TABLE rental.bulk_import_validation_reports DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_parties;
ALTER TABLE rental.lease_parties DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.prospect_lifecycle_events;
ALTER TABLE rental.prospect_lifecycle_events DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.vetting_workflows;
ALTER TABLE rental.vetting_workflows DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON rental.rent_payments;
ALTER TABLE rental.rent_payments DISABLE ROW LEVEL SECURITY;

-- Messaging
DROP POLICY IF EXISTS tenant_isolation ON messaging.announcements;
ALTER TABLE messaging.announcements DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON messaging.conversations;
ALTER TABLE messaging.conversations DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON messaging.message_templates;
ALTER TABLE messaging.message_templates DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON messaging.tenant_schedules;
ALTER TABLE messaging.tenant_schedules DISABLE ROW LEVEL SECURITY;

-- Documents management
DROP POLICY IF EXISTS tenant_isolation ON documents_management.document_sequences;
ALTER TABLE documents_management.document_sequences DISABLE ROW LEVEL SECURITY;

-- User management
DROP POLICY IF EXISTS tenant_isolation ON user_management.departments;
ALTER TABLE user_management.departments DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.team_invitations;
ALTER TABLE user_management.team_invitations DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_management.role_audit_log;
ALTER TABLE user_management.role_audit_log DISABLE ROW LEVEL SECURITY;

-- Owner
DROP POLICY IF EXISTS tenant_isolation ON owner.legal_documents;
ALTER TABLE owner.legal_documents DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_messages;
ALTER TABLE owner.owner_messages DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_activities;
ALTER TABLE owner.owner_activities DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_documents;
ALTER TABLE owner.owner_documents DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON owner.property_owners;
ALTER TABLE owner.property_owners DISABLE ROW LEVEL SECURITY;

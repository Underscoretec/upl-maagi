-- +goose Up
-- Migration: Fix RLS policy on documents_management.templates for system templates
-- Purpose: System templates have NULL tenant_id and must be readable by all tenants
--          and writable during startup seeding (RunInSystemContext). The original
--          policy (tenant_id = app.current_tenant()) rejects NULL because
--          NULL = anything is false in SQL.
-- Date: 2026-03-18

-- Replace the strict tenant_isolation policy with one that also allows
-- NULL tenant_id rows (system templates).
DROP POLICY IF EXISTS tenant_isolation ON documents_management.templates;
CREATE POLICY tenant_isolation ON documents_management.templates
    FOR ALL
    USING  (tenant_id = app.current_tenant() OR tenant_id IS NULL)
    WITH CHECK (tenant_id = app.current_tenant() OR tenant_id IS NULL);

-- +goose Down

-- Revert to the strict policy (blocks system templates with NULL tenant_id)
DROP POLICY IF EXISTS tenant_isolation ON documents_management.templates;
CREATE POLICY tenant_isolation ON documents_management.templates
    FOR ALL USING (tenant_id = app.current_tenant());

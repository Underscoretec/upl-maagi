-- +goose Up
-- Migration: align Phase 1 Payment Center tables with the project RLS convention
-- Purpose: The original Phase 1 migrations for financial.disbursement and
--          financial.payment_destination diverged from the project's RLS
--          convention (set by 20260318000001 — RLS Wave 1):
--            • used current_setting('app.current_tenant') instead of the
--              app.current_tenant() helper (and the wrong setting name —
--              the codebase sets 'app.current_tenant_id' with the _id suffix)
--            • missed FORCE ROW LEVEL SECURITY, leaving the table owner
--              (maggi_user) as a silent cross-tenant escape hatch
--          Result: every runtime INSERT failed with
--          "new row violates row-level security policy for table disbursement"
--          while Goose-time inserts succeeded (Goose role bypasses RLS).
--
--          This migration drops the broken policies and replaces them with the
--          idiomatic form: app.current_tenant() helper + FORCE RLS.
-- Date: 2026-05-24

-- financial.disbursement
DROP POLICY IF EXISTS tenant_isolation ON financial.disbursement;
ALTER TABLE financial.disbursement FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.disbursement
    FOR ALL USING (tenant_id = app.current_tenant());

-- financial.payment_destination
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_destination;
ALTER TABLE financial.payment_destination FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_destination
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down
-- Revert to the original (broken) policies so downgrades match what the source
-- migrations 20260525000001/000002 originally created.
DROP POLICY IF EXISTS tenant_isolation ON financial.disbursement;
ALTER TABLE financial.disbursement NO FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.disbursement
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID);

DROP POLICY IF EXISTS tenant_isolation ON financial.payment_destination;
ALTER TABLE financial.payment_destination NO FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_destination
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID);

-- Migration: Enable Row-Level Security on account ledger tables
-- Purpose: Defense-in-depth tenant isolation for renter_accounts, owner_accounts, and ledger_entries
-- Date: 2026-02-11
-- Context: These tables were added in 20260211000001 but missed RLS policies

-- +goose Up

-- ---------- FINANCIAL SCHEMA: Account Ledger Tables ----------

ALTER TABLE financial.renter_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.renter_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.renter_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.owner_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.owner_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.owner_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE financial.ledger_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.ledger_entries FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.ledger_entries
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- +goose Down

DROP POLICY IF EXISTS tenant_isolation ON financial.ledger_entries;
ALTER TABLE financial.ledger_entries DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON financial.owner_accounts;
ALTER TABLE financial.owner_accounts DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON financial.renter_accounts;
ALTER TABLE financial.renter_accounts DISABLE ROW LEVEL SECURITY;

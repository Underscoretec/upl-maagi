-- +goose Up
-- Migration: Add tenant_id column to owner.owner_expenses
-- Purpose: The owner_expenses table was missing a tenant_id column that the Go
--          domain model (OwnerExpense embeds domain.Entity which has TenantID)
--          and repository queries expect. Without it, GetStatementByID fails
--          when loading expense associations because the WHERE clause references
--          tenant_id. This also blocks the rental payment → owner income flow.
-- Date: 2026-03-18

-- Add the column
ALTER TABLE owner.owner_expenses
ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Backfill from the parent statement
UPDATE owner.owner_expenses e
SET tenant_id = s.tenant_id
FROM owner.owner_statements s
WHERE e.statement_id = s.id
  AND e.tenant_id IS NULL;

-- Make NOT NULL after backfill
ALTER TABLE owner.owner_expenses
ALTER COLUMN tenant_id SET NOT NULL;

-- Add index for RLS policy
CREATE INDEX IF NOT EXISTS idx_owner_expenses_tenant_id
ON owner.owner_expenses(tenant_id);

-- Enable RLS (matching the pattern from other owner tables)
ALTER TABLE owner.owner_expenses ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_expenses FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON owner.owner_expenses
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

DROP POLICY IF EXISTS tenant_isolation ON owner.owner_expenses;
ALTER TABLE owner.owner_expenses DISABLE ROW LEVEL SECURITY;
DROP INDEX IF EXISTS owner.idx_owner_expenses_tenant_id;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS tenant_id;

-- Migration: tax.get_tax_account_by_id SECURITY DEFINER function (cross-tenant)
-- Purpose: the installment-due sweeper (ConsolidatedTaxService.ProcessDueInstallments) runs on the
--   background scheduler with NO tenant in scope and must load each installment's tax account to
--   populate the due-event payload (property_id / owner_id / tax_authority / tenant_id).
--   tax.tax_accounts is FORCE ROW LEVEL SECURITY, so under the runtime NOBYPASSRLS role (app_user)
--   with no app.current_tenant_id a direct read returns zero rows. This narrow, audited SECURITY
--   DEFINER function does the cross-tenant lookup; the repo calls it under database.RunInSystemTx.
--   Replaces the prior GORM path, which only worked in prod because maagi_user is a Bypass-RLS
--   superuser. Mirrors tax.list_property_tax_accounts_by_ids (RETURNS SETOF the table so sqlc infers
--   the row model and the repo reuses taxAccountToDomain).
-- Date: 2026-10-03

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tax.get_tax_account_by_id(p_id uuid)
RETURNS SETOF tax.tax_accounts
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tax
AS $$
    SELECT * FROM tax.tax_accounts WHERE id = p_id AND deleted_at IS NULL;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION tax.get_tax_account_by_id(uuid) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS tax.get_tax_account_by_id(uuid);

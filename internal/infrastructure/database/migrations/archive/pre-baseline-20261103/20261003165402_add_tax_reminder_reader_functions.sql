-- Migration: tax reminder-reader SECURITY DEFINER functions (cross-tenant)
-- Purpose: the tax reminder scheduler (TaxReminderService: upcoming/overdue/escalation) runs on
--   the background scheduler with NO tenant in scope and must scan installments across ALL tenants.
--   tax.tax_installments is FORCE ROW LEVEL SECURITY, so under the runtime NOBYPASSRLS role
--   (app_user) with no app.current_tenant_id, a direct read returns zero rows. These narrow,
--   audited SECURITY DEFINER functions do the cross-tenant reads; the reader calls them under
--   database.RunInSystemTx. Mirrors tax.list_pending_installments_due_within and the cross-tenant
--   worker pattern in docs/.../analysis/security-definer-catalog.md §2.4.
--   (1) list_installments_for_reminders: installments filtered by payment_status + due-date window
--       (returns SETOF tax.tax_installments so the repo reuses its existing row→domain mapper).
--   (2) list_property_tax_accounts_by_ids: resolves a batch of accounts (by id) so the reader can
--       attach each installment's owner_id to the reminder event (RETURNS SETOF the table so sqlc
--       infers the row model).
-- Date: 2026-10-03

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tax.list_installments_for_reminders(
    p_statuses text[], p_due_from timestamptz, p_due_to timestamptz)
RETURNS SETOF tax.tax_installments
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tax
AS $$
    SELECT *
    FROM tax.tax_installments
    WHERE payment_status = ANY(p_statuses)
      AND (p_due_from IS NULL OR due_date >= p_due_from)
      AND (p_due_to IS NULL OR due_date <= p_due_to)
    ORDER BY due_date ASC;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION tax.list_installments_for_reminders(text[], timestamptz, timestamptz) TO app_user;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tax.list_property_tax_accounts_by_ids(p_ids uuid[])
RETURNS SETOF tax.property_tax_accounts
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tax
AS $$
    SELECT * FROM tax.property_tax_accounts WHERE id = ANY(p_ids);
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION tax.list_property_tax_accounts_by_ids(uuid[]) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS tax.list_installments_for_reminders(text[], timestamptz, timestamptz);
DROP FUNCTION IF EXISTS tax.list_property_tax_accounts_by_ids(uuid[]);

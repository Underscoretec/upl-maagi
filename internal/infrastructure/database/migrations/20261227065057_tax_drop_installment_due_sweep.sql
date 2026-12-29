-- Migration: retire the installment-due sweep (property tax redesign P0.4e)
-- Purpose: instalments belong to yearly tax files and are paid when the agency pays them; the daily sweep that
--   raised tax.installment.due for instalments without a tax file (and so drafted owner property-tax expenses)
--   is removed with its handler, and its cross-tenant SECURITY DEFINER function (inventory #25) is dropped.
--   tax.list_property_tax_accounts_by_ids stays (tax reminders).
-- migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
DROP FUNCTION IF EXISTS tax.list_pending_installments_due_within(timestamp with time zone)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tax.list_pending_installments_due_within(p_cutoff timestamp with time zone)
    RETURNS SETOF tax.tax_installments
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'tax'
    AS $$
    SELECT *
    FROM tax.tax_installments
    WHERE payment_status = 'pending'
      AND due_date <= p_cutoff
      AND dossier_id IS NULL
    ORDER BY due_date ASC;
$$
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION tax.list_pending_installments_due_within(timestamp with time zone) TO app_user
-- +goose StatementEnd

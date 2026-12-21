-- Migration: the installment-due sweep leaves instalments of yearly tax files alone (property tax P0.2)
-- Purpose: the daily sweep marks pending instalments due within the window and raises tax.installment.due,
--   which drafts an owner property-tax expense. Instalments that belong to a yearly tax file (created from
--   a DGI notice, dossier_id set) are shown on the tax file screens instead and paid when the agency pays
--   them (from the owner's tax reserve once P0.3/P0.4 land), so the sweep no longer returns them.
--   Instalments without a tax file keep today's behaviour.
-- Date: 2026-12-19
-- Same signature, owner, search_path and grant as before (SECURITY DEFINER inventory #25);
-- migration_role-runnable.

-- +goose Up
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
$$;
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
    ORDER BY due_date ASC;
$$;
-- +goose StatementEnd

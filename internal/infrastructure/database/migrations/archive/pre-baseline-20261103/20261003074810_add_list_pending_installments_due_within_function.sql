-- Migration: tax.list_pending_installments_due_within (SECURITY DEFINER)
-- Purpose: the Phase-6 installment-due sweeper (TaxInstallmentDueScheduler) runs on the
--   background scheduler with NO tenant in scope, and must find pending installments whose
--   due_date falls on or before a cutoff across ALL tenants so it can transition them to 'due'
--   and emit TaxInstallmentDueEvent. tax.tax_installments is ENABLE + FORCE ROW LEVEL SECURITY,
--   so under the runtime NOBYPASSRLS role (app_user) with no app.current_tenant_id set, a direct
--   read returns zero rows. This narrow, audited SECURITY DEFINER function returns the full
--   installment rows for the stuck set; the sweeper then processes each under its tenant.
--   Mirrors financial.list_stuck_pending_payments / financial.list_due_recurring_expense_schedules
--   and the cross-tenant-worker pattern in docs/.../analysis/security-definer-catalog.md §2.4.
--   (Replaces the prior GORM path that only worked because it ran as a Bypass-RLS superuser.)
-- Date: 2026-10-03

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tax.list_pending_installments_due_within(p_cutoff TIMESTAMPTZ)
RETURNS SETOF tax.tax_installments
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, tax
AS $$
    SELECT *
    FROM tax.tax_installments
    WHERE payment_status = 'pending'
      AND due_date <= p_cutoff
    ORDER BY due_date ASC;
$$;
-- +goose StatementEnd

-- The sweeper runs as the runtime role (app_user); grant it EXECUTE.
GRANT EXECUTE ON FUNCTION tax.list_pending_installments_due_within(TIMESTAMPTZ) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS tax.list_pending_installments_due_within(TIMESTAMPTZ);

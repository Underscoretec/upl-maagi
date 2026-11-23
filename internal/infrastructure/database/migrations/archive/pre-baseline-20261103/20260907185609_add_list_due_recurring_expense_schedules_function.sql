-- +goose Up
-- Migration: SECURITY DEFINER function for the cross-tenant recurring-expense
--            scheduler sweep (financial.recurring_expense_schedules).
-- Purpose: RecurringExpenseScheduleRepository.GetDueForGeneration must return
--          active schedules due for generation across ALL tenants. It runs
--          under database.RunInSystemTx / RunInSystemContext (SET LOCAL ROLE,
--          NO app.current_tenant_id GUC). financial.recurring_expense_schedules
--          has FORCE ROW LEVEL SECURITY with a strict tenant_isolation policy
--          and no NULL-tenant escape clause, so with the tenant GUC unset the
--          policy sees NULL and returns ZERO rows unless the execution role
--          bypasses RLS. Dev works only because it connects as a superuser; in
--          prod the execution role is a NOBYPASSRLS app_user, so the sweep
--          silently returns nothing (see
--          docs/proposals/architecture/gorm-exit/gorm-to-sqlc-drift-backlog.md item 4).
--
--          A narrow SECURITY DEFINER function is this codebase's established
--          pattern for a cross-tenant read under a non-bypassing role (see
--          tenant.list_tenants_for_workflow_reconciler,
--          app.list_role_permissions). This mirrors that structure: SQL
--          language, STABLE, SECURITY DEFINER, a locked-down search_path, and
--          EXECUTE granted only to the runtime roles.
-- Affected table: financial.recurring_expense_schedules (read-only)
-- Date: 2026-09-07

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.list_due_recurring_expense_schedules(
    p_as_of TIMESTAMPTZ,
    p_limit INTEGER
)
RETURNS SETOF financial.recurring_expense_schedules
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, financial
AS $$
    SELECT *
    FROM financial.recurring_expense_schedules
    WHERE status = 'active' AND next_generation_date <= p_as_of
    ORDER BY next_generation_date ASC
    LIMIT p_limit;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) IS
    'Cross-tenant read of financial.recurring_expense_schedules for the FinancialScheduler / recurring-expense sweep. Returns active schedules whose next_generation_date has arrived, oldest-due first, capped by p_limit. SECURITY DEFINER bypasses RLS at the function-call boundary so a NOBYPASSRLS runtime role (prod app_user) does not need table-level RLS bypass or a superuser connection to run the sweep.';

GRANT EXECUTE ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) TO maagi_app;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS financial.list_due_recurring_expense_schedules(TIMESTAMPTZ, INTEGER);

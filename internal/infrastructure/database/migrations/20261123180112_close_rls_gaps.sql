-- Migration: Close the remaining row-level security gaps on agency-scoped tables.
-- Purpose:
--   1. FORCE ROW LEVEL SECURITY on four tables that had RLS and a policy but let the table owner
--      bypass it: financial.historical_commission_rates, financial.payment_batches,
--      financial.payment_batch_rows, owner.renter_payment_status.
--   2. Correct three policies to the convention (tenant_isolation, USING + WITH CHECK
--      tenant_id = app.current_tenant()). The payment batch policies read the GUC
--      'app.current_tenant', which nothing sets (the app sets 'app.current_tenant_id'), so under
--      app_user no batch could be read or written. historical_commission_rates cast the GUC
--      without NULLIF (an empty value fails the uuid cast) and had no WITH CHECK.
--   3. Enable + FORCE RLS on reporting.report_executions, which carries tenant_id but had RLS off.
--      Every request-path query already runs in InTenantTx. The result cleanup job, which reads
--      across agencies with no tenant set, gets reporting.find_expired_report_results
--      (SECURITY DEFINER, returns only id, tenant_id and output_path); it then clears each
--      result under that agency's scope.
-- Date: 2026-11-23
-- Idempotent, migration_role-runnable. The event outbox/inbox and the audit partitions stay as
-- they are by design (cross-agency event bus; partitions inherit the parent's policy).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.historical_commission_rates FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_batches FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_batch_rows FORCE ROW LEVEL SECURITY;
ALTER TABLE owner.renter_payment_status FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.historical_commission_rates;
CREATE POLICY tenant_isolation ON financial.historical_commission_rates
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS payment_batches_tenant_isolation ON financial.payment_batches;
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_batches;
CREATE POLICY tenant_isolation ON financial.payment_batches
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS payment_batch_rows_tenant_isolation ON financial.payment_batch_rows;
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_batch_rows;
CREATE POLICY tenant_isolation ON financial.payment_batch_rows
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE reporting.report_executions ENABLE ROW LEVEL SECURITY;
ALTER TABLE reporting.report_executions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON reporting.report_executions;
CREATE POLICY tenant_isolation ON reporting.report_executions
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reporting.find_expired_report_results(p_now TIMESTAMPTZ, p_limit INT)
RETURNS TABLE(id UUID, tenant_id UUID, output_path TEXT)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, reporting
AS $$
    SELECT e.id, e.tenant_id, e.output_path
    FROM reporting.report_executions e
    WHERE e.result_expires_at IS NOT NULL
      AND e.result_expires_at < p_now
      AND e.output_path IS NOT NULL
      AND e.output_path <> ''
      AND e.tenant_id IS NOT NULL
    ORDER BY e.result_expires_at ASC
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
REVOKE ALL ON FUNCTION reporting.find_expired_report_results(TIMESTAMPTZ, INT) FROM PUBLIC;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION reporting.find_expired_report_results(TIMESTAMPTZ, INT) TO app_user;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS reporting.find_expired_report_results(TIMESTAMPTZ, INT);
DROP POLICY IF EXISTS tenant_isolation ON reporting.report_executions;
ALTER TABLE reporting.report_executions NO FORCE ROW LEVEL SECURITY;
ALTER TABLE reporting.report_executions DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON financial.payment_batch_rows;
CREATE POLICY payment_batch_rows_tenant_isolation ON financial.payment_batch_rows
    USING (tenant_id = (current_setting('app.current_tenant', true))::uuid);
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_batches;
CREATE POLICY payment_batches_tenant_isolation ON financial.payment_batches
    USING (tenant_id = (current_setting('app.current_tenant', true))::uuid);
DROP POLICY IF EXISTS tenant_isolation ON financial.historical_commission_rates;
CREATE POLICY tenant_isolation ON financial.historical_commission_rates
    USING (tenant_id = (current_setting('app.current_tenant_id', true))::uuid);

ALTER TABLE owner.renter_payment_status NO FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_batch_rows NO FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_batches NO FORCE ROW LEVEL SECURITY;
ALTER TABLE financial.historical_commission_rates NO FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose Up
-- Migration: SECURITY DEFINER function listing tenants with open payment promises
-- Purpose: The daily promise-evaluation sweep (PaymentPromiseEvaluator) must
--          enumerate, across tenants, which ones have pending/partially_kept
--          promises worth re-evaluating. financial.payment_promises is RLS-forced,
--          so a plain cross-tenant SELECT returns nothing for a non-BYPASSRLS
--          runtime role (prod app_user). A narrow SECURITY DEFINER function is the
--          codebase pattern for cross-tenant background reads
--          (see tenant.list_tenants_for_workflow_reconciler).
-- Affected table: financial.payment_promises (read-only)
-- Date: 2026-10-19

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.list_tenants_with_open_promises()
RETURNS TABLE(tenant_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, financial
AS $$
    SELECT DISTINCT pp.tenant_id
    FROM financial.payment_promises pp
    WHERE pp.status IN ('pending', 'partially_kept');
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION financial.list_tenants_with_open_promises() IS
    'Cross-tenant list of tenants holding open (pending/partially_kept) payment promises, for the daily promise-evaluation sweep. SECURITY DEFINER bypasses RLS at the call boundary so the background runtime role needs no table grant or set_config RLS bypass.';

GRANT EXECUTE ON FUNCTION financial.list_tenants_with_open_promises() TO maagi_app;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION financial.list_tenants_with_open_promises() TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS financial.list_tenants_with_open_promises();

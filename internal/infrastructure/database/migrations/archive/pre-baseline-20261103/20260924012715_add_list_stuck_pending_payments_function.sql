-- +goose Up
-- Migration: financial.list_stuck_pending_payments (SECURITY DEFINER)
-- Purpose: the reconciliation sweeper (mobile-money Phase 0, P0-4) runs on the
--   background scheduler with NO tenant in scope, and must find payments stuck in
--   pending/processing across ALL tenants so it can poll the provider and drive them
--   terminal. financial.payments is ENABLE + FORCE ROW LEVEL SECURITY, so under the
--   runtime NOBYPASSRLS role with no app.current_tenant_id set, a direct read returns
--   zero rows. This narrow, audited SECURITY DEFINER function returns only the ids +
--   provider for the stuck rows older than p_before; the sweeper then reconciles each
--   under its tenant. Mirrors financial.list_due_recurring_expense_schedules.
-- Date: 2026-09-24

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.list_stuck_pending_payments(p_before TIMESTAMPTZ, p_limit INT)
RETURNS TABLE(id UUID, tenant_id UUID, provider TEXT)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, financial
AS $$
    SELECT id, tenant_id, COALESCE(provider, '')
    FROM financial.payments
    WHERE status IN ('pending', 'processing')
      AND created_at < p_before
    ORDER BY created_at ASC
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- The sweeper runs as the runtime role (app_user); grant it EXECUTE.
GRANT EXECUTE ON FUNCTION financial.list_stuck_pending_payments(TIMESTAMPTZ, INT) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS financial.list_stuck_pending_payments(TIMESTAMPTZ, INT);

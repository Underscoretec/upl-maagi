-- +goose Up
-- Migration: financial.lookup_payment_tenant_by_reference (SECURITY DEFINER)
-- Purpose: mobile-money webhooks arrive UNAUTHENTICATED with no tenant context
--   (mobile-money Phase 0, P0-2). To resolve the owning tenant safely, we look a
--   payment up by its unique payment_number — the PaymentReference we send to the
--   provider at initiation and which the provider echoes back in the callback.
--   financial.payments is ENABLE + FORCE ROW LEVEL SECURITY, so under the runtime
--   NOBYPASSRLS role (app_user) with no app.current_tenant_id set, a direct read
--   returns zero rows. This narrow, audited SECURITY DEFINER function runs as the
--   (BYPASSRLS) owner and returns ONLY the tenant_id + payment id for that one
--   reference; the caller then SETs the tenant context and re-reads under RLS.
--   Mirrors the existing cross-tenant lookup functions (e.g.
--   tenant.lookup_tenant_by_id, messaging.list_active_tenant_schedules).
--   SET search_path follows the codebase convention: pg_catalog, <schema-used>.
-- Date: 2026-09-24

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.lookup_payment_tenant_by_reference(p_reference TEXT)
RETURNS TABLE(tenant_id UUID, payment_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, financial
AS $$
    SELECT tenant_id, id
    FROM financial.payments
    WHERE payment_number = p_reference;
$$;
-- +goose StatementEnd

-- The webhook path runs as the runtime role (app_user); grant it EXECUTE.
GRANT EXECUTE ON FUNCTION financial.lookup_payment_tenant_by_reference(TEXT) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS financial.lookup_payment_tenant_by_reference(TEXT);

-- Migration: messaging announcement-scheduler SECURITY DEFINER functions (cross-tenant)
-- Purpose: the messaging announcement scheduler (publish-scheduled + expire-published, moving from
--   robfig/cron+GORM to River) runs on the background scheduler with NO tenant in scope and must scan
--   announcements across ALL tenants. messaging.announcements is FORCE ROW LEVEL SECURITY, so under
--   the runtime NOBYPASSRLS role (app_user) with no app.current_tenant_id a direct read returns zero
--   rows. (The prior GORM path only worked in prod because maagi_user is a Bypass-RLS superuser.)
--   These two narrow, audited SECURITY DEFINER functions do the cross-tenant reads; the repo calls
--   them under database.RunInSystemTx and then writes each announcement back under RunInTenantTx
--   scoped to its own tenant_id. Both RETURN SETOF messaging.announcements so sqlc infers the row
--   model and the repo reuses its row→domain mapper. Mirrors the tax installment-due sweeper
--   (tax.list_pending_installments_due_within) + security-definer-catalog §2.4.
-- Date: 2026-10-03

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION messaging.list_scheduled_announcements_due(p_now timestamptz)
RETURNS SETOF messaging.announcements
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, messaging
AS $$
    SELECT *
    FROM messaging.announcements
    WHERE status = 'scheduled' AND scheduled_at <= p_now AND deleted_at IS NULL
    ORDER BY scheduled_at ASC;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION messaging.list_scheduled_announcements_due(timestamptz) TO app_user;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION messaging.list_expired_published_announcements(p_now timestamptz)
RETURNS SETOF messaging.announcements
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, messaging
AS $$
    SELECT *
    FROM messaging.announcements
    WHERE status = 'published' AND expires_at IS NOT NULL AND expires_at <= p_now AND deleted_at IS NULL
    ORDER BY expires_at ASC;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION messaging.list_expired_published_announcements(timestamptz) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS messaging.list_scheduled_announcements_due(timestamptz);
DROP FUNCTION IF EXISTS messaging.list_expired_published_announcements(timestamptz);

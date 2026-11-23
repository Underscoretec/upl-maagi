-- +goose Up
-- Migration: Create health.api_call_logs + health.security_events
-- Purpose: The tenant health-scoring service reads these two tables to compute the
--          performance dimension (API success rate + latency) and the security
--          dimension (failed logins / suspicious activity / permission violations).
--          They were referenced in the scoring SQL but never existed in any schema,
--          so those dimensions silently fell back to default scores. Create them
--          (tenant-scoped, RLS-fenced) so the dimensions can reflect real data.
-- Date: 2026-11-02
-- Companion: docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (health sqlc + scoring-tables follow-up to step 3).

-- ── health.api_call_logs ─────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS health.api_call_logs (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    method           TEXT        NOT NULL DEFAULT '',
    path             TEXT        NOT NULL DEFAULT '',
    status_code      INTEGER     NOT NULL,
    response_time_ms INTEGER     NOT NULL DEFAULT 0,
    user_id          UUID,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE health.api_call_logs IS
    'One row per served API call (tenant-scoped). Feeds the performance health dimension (success rate + avg latency over the last 24h). Operational data, not customer data.';

CREATE INDEX IF NOT EXISTS idx_api_call_logs_tenant_created
    ON health.api_call_logs(tenant_id, created_at DESC);

-- RLS: app_user sees only its current tenant's rows (app.current_tenant() reads the
-- app.current_tenant_id GUC set by the pgx tenant tx). FORCE so the owner is subject too.
ALTER TABLE health.api_call_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE health.api_call_logs FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON health.api_call_logs
    FOR ALL USING (tenant_id = app.current_tenant());

-- The pgx pilot pool writes AS app_user (SET ROLE); bare maagi_app direct table
-- access was revoked (20260312000005), so grant app_user directly + read-only role.
GRANT SELECT, INSERT, UPDATE, DELETE ON health.api_call_logs TO app_user;
GRANT SELECT ON health.api_call_logs TO app_readonly;

-- ── health.security_events ───────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS health.security_events (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    event_type  TEXT        NOT NULL,
    user_id     UUID,
    ip_address  TEXT,
    details     JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE health.security_events IS
    'Security-relevant events (failed_login, suspicious_activity, permission_violation, ...), tenant-scoped. Feeds the security health dimension (counts over 24h/7d). Operational data, not customer data.';
COMMENT ON COLUMN health.security_events.event_type IS
    'failed_login | suspicious_activity | permission_violation | ... (free-form; the scoring filters by these values).';

CREATE INDEX IF NOT EXISTS idx_security_events_tenant_type_created
    ON health.security_events(tenant_id, event_type, created_at DESC);

ALTER TABLE health.security_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE health.security_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON health.security_events
    FOR ALL USING (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON health.security_events TO app_user;
GRANT SELECT ON health.security_events TO app_readonly;

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON health.security_events;
DROP TABLE IF EXISTS health.security_events;
DROP POLICY IF EXISTS tenant_isolation ON health.api_call_logs;
DROP TABLE IF EXISTS health.api_call_logs;

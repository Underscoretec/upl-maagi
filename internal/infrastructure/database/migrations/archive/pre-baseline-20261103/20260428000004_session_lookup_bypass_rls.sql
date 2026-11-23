-- +goose Up
-- Migration: SECURITY DEFINER function for session lookup by refresh token
-- Purpose: The /auth/refresh endpoint is public (no tenant context middleware).
--          With FORCE ROW LEVEL SECURITY on auth.sessions, FindByToken returns
--          no rows because app.current_tenant_id is not set. This function
--          bypasses RLS for the narrow operation of finding a session by its
--          refresh token — same pattern as lookup_activation_code().
-- Date: 2026-04-28

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth.lookup_session_by_refresh_token(p_token TEXT)
RETURNS TABLE (
    id UUID,
    user_id UUID,
    tenant_id UUID,
    refresh_token TEXT,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
)
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, auth
AS $$
    SELECT s.id, s.user_id, s.tenant_id, s.refresh_token,
           s.expires_at, s.created_at, s.updated_at
    FROM auth.sessions s
    WHERE s.refresh_token = p_token;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION auth.lookup_session_by_refresh_token(TEXT) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS auth.lookup_session_by_refresh_token(TEXT);

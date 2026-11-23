-- +goose Up
-- Migration: Add SECURITY DEFINER functions for public invitation token lookups
-- Purpose: Public endpoints (invitation accept/validate) need to look up records
--          by invitation token, but RLS blocks queries when app.current_tenant_id
--          is not set. These functions run with the owner's privileges to safely
--          bypass RLS for narrow lookups, returning only tenant_id — enough for
--          the caller to set RLS context before doing further queries.
-- Affected tables: rental.renters, user_management.team_invitations
-- Pattern: Follows app.current_tenant() from 20260312000001
-- Date: 2026-03-28

-- 1. Renter invitation token lookup (rental.renters)
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rental.lookup_invitation_tenant(p_token TEXT)
RETURNS TABLE(tenant_id UUID, renter_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, rental
AS $$
    SELECT r.tenant_id, r.id
    FROM rental.renters r
    WHERE r.invitation_token = p_token
      AND r.invitation_status = 'pending'
    LIMIT 1;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION rental.lookup_invitation_tenant(TEXT) IS
    'Safe RLS bypass for public renter invitation token lookup. Returns tenant_id and renter_id so the caller can set RLS context.';

-- 2. Team/staff invitation token lookup (user_management.team_invitations)
-- Used by staff and owner invitation accept flows.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_invitation_tenant(p_token TEXT)
RETURNS TABLE(tenant_id UUID, invitation_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT i.tenant_id, i.id
    FROM user_management.team_invitations i
    WHERE i.token = p_token
    LIMIT 1;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION user_management.lookup_invitation_tenant(TEXT) IS
    'Safe RLS bypass for public team invitation token lookup. Returns tenant_id and invitation_id so the caller can set RLS context.';

-- Grant to application roles
GRANT EXECUTE ON FUNCTION rental.lookup_invitation_tenant(TEXT) TO maagi_app;
GRANT EXECUTE ON FUNCTION user_management.lookup_invitation_tenant(TEXT) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION rental.lookup_invitation_tenant(TEXT) TO app_user';
        EXECUTE 'GRANT EXECUTE ON FUNCTION user_management.lookup_invitation_tenant(TEXT) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS user_management.lookup_invitation_tenant(TEXT);
DROP FUNCTION IF EXISTS rental.lookup_invitation_tenant(TEXT);

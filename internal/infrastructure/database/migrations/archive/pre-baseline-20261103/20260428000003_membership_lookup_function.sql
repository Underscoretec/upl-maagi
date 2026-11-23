-- +goose Up
-- Migration: SECURITY DEFINER function for membership lookup
-- Purpose: Allow pre-auth lookup of user memberships by email (bypasses RLS)
-- Date: 2026-04-28

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_memberships_by_email(p_email TEXT)
RETURNS TABLE (user_id UUID, tenant_id UUID, role_id UUID, membership_status TEXT)
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT tm.user_id, tm.tenant_id, tm.role_id, tm.status
    FROM user_management.tenant_memberships tm
    JOIN user_management.users u ON u.id = tm.user_id
    WHERE u.email = p_email AND tm.status = 'active';
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION user_management.find_user_memberships_by_email(TEXT) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS user_management.find_user_memberships_by_email(TEXT);

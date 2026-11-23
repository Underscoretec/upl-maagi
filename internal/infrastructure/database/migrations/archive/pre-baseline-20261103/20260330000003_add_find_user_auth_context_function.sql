-- +goose Up
-- Migration: Add SECURITY DEFINER function to load a user's auth context by ID
-- Purpose: The SwitchTenant endpoint needs to load the target tenant's user record
--          with roles and permissions. Normal queries are RLS-scoped to the current
--          tenant, so we need a narrow bypass to load the target user for JWT generation.
-- Affected tables: user_management.users, user_management.user_roles,
--                  user_management.roles, user_management.role_permissions,
--                  user_management.permissions
-- Date: 2026-03-30

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_auth_context(p_user_id UUID)
RETURNS TABLE(
    user_id UUID,
    tenant_id UUID,
    email TEXT,
    first_name TEXT,
    last_name TEXT,
    status TEXT,
    primary_role_id UUID,
    role_id UUID,
    role_name TEXT,
    role_slug TEXT,
    role_ui_profile TEXT,
    role_category TEXT,
    role_org_level INTEGER,
    perm_id UUID,
    perm_slug TEXT,
    perm_category TEXT
)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT
        u.id            AS user_id,
        u.tenant_id     AS tenant_id,
        u.email         AS email,
        u.first_name    AS first_name,
        u.last_name     AS last_name,
        u.status::TEXT  AS status,
        u.primary_role_id AS primary_role_id,
        r.id            AS role_id,
        r.name          AS role_name,
        r.slug          AS role_slug,
        r.ui_profile    AS role_ui_profile,
        r.category      AS role_category,
        r.organization_level AS role_org_level,
        p.id            AS perm_id,
        p.slug          AS perm_slug,
        p.category      AS perm_category
    FROM user_management.users u
    LEFT JOIN user_management.user_roles ur ON ur.user_id = u.id
    LEFT JOIN user_management.roles r ON r.id = ur.role_id
    LEFT JOIN user_management.role_permissions rp ON rp.role_id = r.id
    LEFT JOIN user_management.permissions p ON p.id = rp.permission_id
    WHERE u.id = p_user_id
      AND u.status = 'active';
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION user_management.find_user_auth_context(UUID) IS
    'Safe RLS bypass for loading a user''s complete auth context (roles + permissions) by user ID. Used by SwitchTenant to load the target tenant''s user record for JWT generation.';

GRANT EXECUTE ON FUNCTION user_management.find_user_auth_context(UUID) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION user_management.find_user_auth_context(UUID) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS user_management.find_user_auth_context(UUID);

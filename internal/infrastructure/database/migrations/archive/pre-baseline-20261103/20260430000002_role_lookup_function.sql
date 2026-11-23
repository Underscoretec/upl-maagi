-- +goose Up
-- Migration: SECURITY DEFINER function for role lookup by ID
-- Purpose: When switching tenants via membership, the role belongs to the target
--          tenant. FORCE RLS on user_management.roles blocks the lookup from the
--          home tenant's context. This function bypasses RLS for the narrow
--          operation of loading a role by its primary key.
-- Date: 2026-04-30

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_role_with_permissions(p_role_id UUID)
RETURNS TABLE (
    role_id UUID,
    role_name TEXT,
    role_slug TEXT,
    role_ui_profile TEXT,
    role_category TEXT,
    role_org_level INT,
    perm_slug TEXT
)
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT r.id, r.name, r.slug,
           COALESCE(r.ui_profile, ''),
           COALESCE(r.category, ''),
           COALESCE(r.organization_level, 0),
           COALESCE(p.slug, '')
    FROM user_management.roles r
    LEFT JOIN user_management.role_permissions rp ON rp.role_id = r.id
    LEFT JOIN user_management.permissions p ON p.id = rp.permission_id
    WHERE r.id = p_role_id;
$$;
-- +goose StatementEnd

GRANT EXECUTE ON FUNCTION user_management.lookup_role_with_permissions(UUID) TO app_user;

-- +goose Down
DROP FUNCTION IF EXISTS user_management.lookup_role_with_permissions(UUID);

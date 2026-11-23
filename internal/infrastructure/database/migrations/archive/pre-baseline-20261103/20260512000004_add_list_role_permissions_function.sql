-- Migration: app.list_role_permissions — SECURITY DEFINER reader for a role's
--            effective permissions, including parent-role inheritance.
-- Purpose:   Bug #461 follow-up. Mirror of app.find_permission_by_slug for the
--            read side. user_management.permissions has FORCE RLS with policy
--            `(tenant_id = app.current_tenant())`. Global rows
--            (tenant_id IS NULL) and the zero-UUID wildcard row
--            ('00000000-0000-0000-0000-000000000000') are invisible from inside
--            any tenant context, so RoleManagementService.GetUserEffectivePermissions
--            silently returns an empty list for users whose roles only carry
--            global grants (e.g. KCRA agency_owner with `*:*`).
--
--            Recursion lives in this function via WITH RECURSIVE, not in Go:
--            single round-trip vs N at chain depth N, atomic snapshot, and
--            UNION (vs UNION ALL) gives free protection against accidental
--            cycles in roles.parent_role_id.
--
--            Companion change in role_management_service.go:
--            GetUserEffectivePermissions calls ListRolePermissionsBypassRLS
--            instead of GetEffectivePermissions. The repository method name
--            mirrors PermissionRepository.FindBySlugBypassRLS.
-- Date: 2026-05-12

-- +goose Up
-- +goose StatementBegin

CREATE OR REPLACE FUNCTION app.list_role_permissions(p_role_id UUID)
RETURNS SETOF user_management.permissions
LANGUAGE sql
STABLE SECURITY DEFINER
SET search_path TO 'pg_catalog', 'public'
AS $$
    WITH RECURSIVE role_chain(role_id) AS (
        SELECT p_role_id
        UNION  -- dedupe; protects against cycles in parent_role_id
        SELECT r.parent_role_id
        FROM   user_management.roles r
        JOIN   role_chain rc ON rc.role_id = r.id
        WHERE  r.parent_role_id IS NOT NULL
    )
    SELECT DISTINCT p.*
    FROM   user_management.role_permissions rp
    JOIN   user_management.permissions p ON p.id = rp.permission_id
    JOIN   role_chain rc ON rc.role_id = rp.role_id;
$$;

REVOKE ALL ON FUNCTION app.list_role_permissions(UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.list_role_permissions(UUID) TO app_user, maagi_app;

COMMENT ON FUNCTION app.list_role_permissions(UUID) IS
    'Bug #461 follow-up — SECURITY DEFINER reader for a role''s effective '
    'permissions, including those inherited from parent roles. Bypasses RLS '
    'on user_management.permissions so global (tenant_id IS NULL) and '
    'zero-tenant-UUID wildcard rows are visible from inside any tenant RLS '
    'context. Mirror of app.find_permission_by_slug.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS app.list_role_permissions(UUID);
-- +goose StatementEnd

-- Migration: app.find_permission_by_slug — SECURITY DEFINER catalog reader
-- Purpose: Bug #461 forward fix. The user_management.permissions table has
--          FORCE RLS with policy `(tenant_id = app.current_tenant())`. Global
--          permission rows are seeded with `tenant_id IS NULL` and are
--          therefore invisible from inside any tenant context (NULL never
--          matches in Postgres). When RoleProvisioningHandler runs inside a
--          new tenant's RLS context, every FindBySlug lookup returns 0 rows,
--          the createPermissionFromSlug fallback trips the global
--          permissions_slug_key UNIQUE constraint, the error is swallowed,
--          and every role on the new tenant lands with zero role_permissions.
--
--          This SECURITY DEFINER function runs with the privileges of its
--          owner (the migration runs as maggi_user, which has BYPASSRLS).
--          The inner SELECT therefore bypasses RLS regardless of the caller's
--          tenant context. Same pattern as app.current_tenant().
--
--          Companion change in role_template_service.go: getOrCreatePermission
--          calls this function instead of the regular FindBySlug, then drops
--          the createPermissionFromSlug fallback (every permission slug must
--          exist in the global catalog).
-- Date: 2026-05-12

-- +goose Up
-- +goose StatementBegin

CREATE OR REPLACE FUNCTION app.find_permission_by_slug(p_slug TEXT)
RETURNS user_management.permissions
LANGUAGE sql
STABLE SECURITY DEFINER
SET search_path TO 'pg_catalog', 'public'
AS $$
    SELECT *
    FROM user_management.permissions
    WHERE slug = p_slug
    LIMIT 1;
$$;

REVOKE ALL ON FUNCTION app.find_permission_by_slug(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app.find_permission_by_slug(TEXT) TO app_user, maagi_app;

COMMENT ON FUNCTION app.find_permission_by_slug(TEXT) IS
    'Bug #461 — SECURITY DEFINER reader for user_management.permissions. '
    'Bypasses tenant RLS so role provisioning inside a new tenant context '
    'can see global (tenant_id IS NULL) catalog rows.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS app.find_permission_by_slug(TEXT);
-- +goose StatementEnd

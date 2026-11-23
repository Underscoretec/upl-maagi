-- Migration: Backfill role_permissions for tenants where roles have zero permissions
-- Purpose: Fixes a tenant-onboarding data bug where roles were created for new
--          tenants (Butler Homes, AGIRE Group SARL, etc.) but their role_permissions
--          were never populated. Agency owners and admins in those tenants got 403
--          errors across the application because their roles had no assigned
--          permissions.
--          Uses the MAAGI Demo Company tenant as the reference template: for each
--          (tenant, role_slug) pair where role_permissions is empty, copies the
--          permission set from MAAGI Demo Company's role with the same slug.
--          Since user_management.permissions is global (tenant_id=NULL), permission
--          IDs are directly reusable across tenants.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

DO $$
DECLARE
    v_template_tenant_id UUID;
    v_copied_rows        INTEGER := 0;
    v_affected_roles     INTEGER := 0;
    r                    RECORD;
BEGIN
    -- Resolve the template tenant ID (MAAGI Demo Company).
    SELECT id INTO v_template_tenant_id
    FROM tenant.organizations
    WHERE name = 'MAAGI Demo Company'
    LIMIT 1;

    IF v_template_tenant_id IS NULL THEN
        RAISE NOTICE 'Template tenant "MAAGI Demo Company" not found — skipping backfill.';
        RETURN;
    END IF;

    -- For every tenant role that has zero permissions, copy from the template.
    FOR r IN
        SELECT target.id AS target_role_id,
               target.slug,
               target.tenant_id AS target_tenant_id,
               template.id AS template_role_id
        FROM user_management.roles target
        JOIN user_management.roles template
          ON template.slug = target.slug
         AND template.tenant_id = v_template_tenant_id
        WHERE target.tenant_id <> v_template_tenant_id
          AND NOT EXISTS (
              SELECT 1
              FROM user_management.role_permissions rp
              WHERE rp.role_id = target.id
          )
    LOOP
        INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at)
        SELECT r.target_role_id, rp.permission_id, NOW()
        FROM user_management.role_permissions rp
        WHERE rp.role_id = r.template_role_id
        ON CONFLICT DO NOTHING;

        GET DIAGNOSTICS v_copied_rows = ROW_COUNT;
        v_affected_roles := v_affected_roles + 1;

        RAISE NOTICE 'Backfilled role %: tenant=% copied % permissions from template',
            r.slug, r.target_tenant_id, v_copied_rows;
    END LOOP;

    RAISE NOTICE 'Phase 2b+3 permission backfill complete: % roles updated across all tenants.',
        v_affected_roles;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Conservative down: do NOT remove the backfilled permissions automatically.
-- Rollback would require manual inspection because it cannot distinguish between
-- backfilled rows and rows inserted via normal tenant onboarding.
-- If you need to reverse this migration, identify the affected role IDs from the
-- application logs and delete from user_management.role_permissions manually.
SELECT 1;
-- +goose StatementEnd

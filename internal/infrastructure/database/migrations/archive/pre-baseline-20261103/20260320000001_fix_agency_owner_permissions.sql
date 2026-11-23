-- +goose Up
-- Migration: Fix agency_owner role permissions
-- Purpose: The agency_owner role was deleted in migration 20250910000007 and
--          re-created in 20260307000001, but the permission-granting migration
--          (20260211000002) ran before the role was re-created. As a result,
--          agency_owner has zero permissions and gets 403 on all endpoints.
--          This migration re-applies the financial permissions.
-- Date: 2026-03-20

-- +goose StatementBegin

DO $$
DECLARE
    v_role RECORD;
    v_perm_id UUID;
    v_granted_count INT := 0;
BEGIN
    -- Grant agency_owner ALL financial permissions + reports:view
    FOR v_role IN
        SELECT r.id as role_id, r.slug, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'agency_owner'
    LOOP
        FOR v_perm_id IN
            SELECT p.id FROM user_management.permissions p
            WHERE p.slug IN (
                'financial:create', 'financial:read', 'financial:update',
                'financial:delete', 'financial:*', 'reports:view'
            )
        LOOP
            INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
            VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
            ON CONFLICT (role_id, permission_id) DO NOTHING;
            v_granted_count := v_granted_count + 1;
        END LOOP;
    END LOOP;

    RAISE NOTICE 'agency_owner permission fix: % grants processed', v_granted_count;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Grants are idempotent (ON CONFLICT DO NOTHING), no rollback needed
-- +goose StatementEnd

-- +goose Up
-- Migration: Ensure agency_owner has the wildcard (*:*) permission
-- Purpose: The agency_owner role is the top-level agency role and should have
--          unrestricted access. The wildcard permission (*:*) is now supported
--          by the authorization service for both resource and action matching.
-- Date: 2026-03-31

-- +goose StatementBegin

DO $$
DECLARE
    v_perm_id UUID;
    v_role RECORD;
    v_granted_count INT := 0;
BEGIN
    -- Step 1: Ensure the wildcard permission exists in the permissions catalog.
    -- The slug format is "resource:action" — "*" means "all".
    INSERT INTO user_management.permissions (id, name, slug, description, category)
    VALUES (
        uuid_generate_v4(),
        'Full Access',
        '*:*',
        'Wildcard permission granting access to all resources and all actions',
        'system'
    )
    ON CONFLICT (slug) DO NOTHING;

    SELECT id INTO v_perm_id FROM user_management.permissions WHERE slug = '*:*';

    IF v_perm_id IS NULL THEN
        RAISE WARNING 'Could not find or create *:* permission';
        RETURN;
    END IF;

    -- Step 2: Grant *:* to every agency_owner role instance (one per tenant).
    FOR v_role IN
        SELECT r.id AS role_id, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'agency_owner'
    LOOP
        INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
        VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
        ON CONFLICT (role_id, permission_id) DO NOTHING;

        v_granted_count := v_granted_count + 1;
    END LOOP;

    -- Step 3: Also grant *:* to agency_admin (full agency access).
    FOR v_role IN
        SELECT r.id AS role_id, r.tenant_id
        FROM user_management.roles r
        WHERE r.slug = 'agency_admin'
    LOOP
        INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at, granted_by)
        VALUES (v_role.role_id, v_perm_id, NOW(), v_role.tenant_id)
        ON CONFLICT (role_id, permission_id) DO NOTHING;

        v_granted_count := v_granted_count + 1;
    END LOOP;

    RAISE NOTICE 'Wildcard permission fix: % grants processed for agency_owner + agency_admin', v_granted_count;
END $$;

-- +goose StatementEnd

-- +goose Down
-- Idempotent grants, no rollback needed

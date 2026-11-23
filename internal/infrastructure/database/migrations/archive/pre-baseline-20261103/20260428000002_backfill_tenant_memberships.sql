-- +goose Up
-- Migration: Backfill tenant_memberships from existing user records
-- Purpose: Create one membership per existing user record to maintain backward compatibility
-- Date: 2026-04-28

-- +goose StatementBegin
DO $$
DECLARE
    cnt INT;
BEGIN
    INSERT INTO user_management.tenant_memberships (user_id, tenant_id, role_id, status, preferred_language, joined_at, created_at, updated_at)
    SELECT u.id, u.tenant_id, u.primary_role_id, u.status, u.preferred_language, u.created_at, NOW(), NOW()
    FROM user_management.users u
    WHERE u.tenant_id IS NOT NULL
    ON CONFLICT (user_id, tenant_id) DO NOTHING;

    GET DIAGNOSTICS cnt = ROW_COUNT;
    RAISE NOTICE 'Backfilled % membership(s) from existing users', cnt;
END $$;
-- +goose StatementEnd

-- +goose Down
TRUNCATE user_management.tenant_memberships;

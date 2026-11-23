-- +goose Up
-- Migration: Fix tenant.organizations self-referential tenant_id + backfill owner user_id links
-- Purpose:
--   1. Fix organizations where tenant_id != id. The RLS policy on tenant.organizations
--      checks `tenant_id = current_setting('app.current_tenant_id')`. When a user logs
--      in, their JWT tenant_id is the organization's `id`. If `id != tenant_id`, the
--      RLS policy never matches and the org is invisible to itself.
--   2. Backfill owner.owners.user_id for orphaned records where invitations were
--      sent/resent without owner_id in metadata.
-- Affected tables: tenant.organizations, owner.owners
-- Date: 2026-03-28

-- Part 1: Fix self-referential tenant_id on organizations
-- The domain layer enforces tenant_id = id (see tenant.go:267), but test/seeded
-- data may have diverged. This corrects all mismatches.
-- +goose StatementBegin
DO $$
DECLARE
    fixed_count INTEGER := 0;
BEGIN
    UPDATE tenant.organizations
    SET tenant_id = id,
        updated_at = NOW()
    WHERE tenant_id != id;

    GET DIAGNOSTICS fixed_count = ROW_COUNT;
    RAISE NOTICE 'Fixed tenant_id for % organizations (set tenant_id = id)', fixed_count;
END $$;
-- +goose StatementEnd

-- Part 2: Backfill orphaned owner.owners.user_id by matching email + tenant_id
-- +goose StatementBegin
DO $$
DECLARE
    linked_count INTEGER := 0;
BEGIN
    UPDATE owner.owners o
    SET user_id = u.id,
        updated_at = NOW()
    FROM user_management.users u
    WHERE o.user_id IS NULL
      AND LOWER(o.email) = LOWER(u.email)
      AND o.tenant_id = u.tenant_id
      AND u.status = 'active'
      AND NOT EXISTS (
          -- Avoid linking if another owner in same tenant already has this user_id
          SELECT 1 FROM owner.owners o2
          WHERE o2.user_id = u.id
            AND o2.tenant_id = o.tenant_id
            AND o2.id != o.id
      );

    GET DIAGNOSTICS linked_count = ROW_COUNT;
    RAISE NOTICE 'Backfilled user_id for % orphaned owner records', linked_count;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Part 1: Cannot safely rollback tenant_id changes (old values lost)
-- Part 2: Cannot safely determine which user_id values were set by this migration
SELECT 1; -- no-op

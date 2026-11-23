-- Migration: Backfill owner.user_id for seed and imported accounts
-- Purpose: Fix 401 "Owner not found in context" errors for owner portal users
--          whose owner record exists but owner.user_id was never set.
--          The handler's getOwnerIDFromUserContext looks up owner by user_id;
--          when user_id is NULL the lookup always returns nothing, causing every
--          /owners/me/* endpoint to fail with a 401.
-- Date: 2026-03-27

-- +goose Up

-- Update owner.owners.user_id where a user account with the same email and
-- tenant_id exists but the link is missing.  The UPDATE is safe to re-run
-- because it only touches rows where user_id IS NULL.
UPDATE owner.owners o
SET
    user_id    = u.id,
    updated_at = NOW()
FROM user_management.users u
WHERE u.email     = o.email
  AND u.tenant_id = o.tenant_id
  AND o.user_id   IS NULL
  AND o.deleted_at IS NULL;

-- Verify: report any remaining unlinked owners whose email matches a user
-- (rows here would indicate a data problem that needs investigation).
-- +goose StatementBegin
DO $$
DECLARE
    remaining_count INTEGER;
BEGIN
    SELECT COUNT(*)
    INTO remaining_count
    FROM owner.owners o
    JOIN user_management.users u
      ON u.email = o.email AND u.tenant_id = o.tenant_id
    WHERE o.user_id IS NULL
      AND o.deleted_at IS NULL;

    IF remaining_count > 0 THEN
        RAISE WARNING 'backfill_owner_user_id: % owner record(s) still have user_id = NULL after backfill', remaining_count;
    ELSE
        RAISE NOTICE 'backfill_owner_user_id: all owner-user links successfully populated';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down

-- Rollback: clear the user_id values that were set by this migration.
-- We identify them by matching email+tenant_id to a user record and
-- confirming the user_id equals that user's id (i.e., we only undo rows
-- we set, not manually-linked rows with different UUIDs).
UPDATE owner.owners o
SET
    user_id    = NULL,
    updated_at = NOW()
FROM user_management.users u
WHERE u.email     = o.email
  AND u.tenant_id = o.tenant_id
  AND o.user_id   = u.id;

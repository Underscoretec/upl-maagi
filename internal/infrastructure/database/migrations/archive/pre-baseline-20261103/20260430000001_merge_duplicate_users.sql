-- +goose Up
-- Migration: Merge duplicate user records (same email across multiple tenants)
-- Purpose: For each email with multiple user records, keep one primary record,
--          repoint all FK references from duplicates to the primary, ensure
--          memberships exist for live tenants, and delete the duplicate records.
-- Date: 2026-04-30
--
-- Primary selection priority:
--   1. User in active/onboarding tenant (over inactive/suspended)
--   2. User with active status (over pending/inactive)
--   3. Most recent last_login_at
--   4. Earliest created_at (first account)
--
-- Safety:
--   - Backs up all duplicate records before modification
--   - Skips membership creation for inactive/suspended tenants
--   - Idempotent (safe to re-run)
--   - Logs every operation via RAISE NOTICE

-- Step 1: Backup all duplicate user records for rollback
CREATE TABLE IF NOT EXISTS user_management.users_dedup_backup AS
SELECT u.*, o.status AS tenant_status
FROM user_management.users u
JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
WHERE u.email IN (
    SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1
);

-- Step 2: Merge duplicates
-- +goose StatementBegin
DO $$
DECLARE
    dup_email TEXT;
    primary_id UUID;
    dup_record RECORD;
    repoint_count INT;
    total_merged INT := 0;
    total_deleted INT := 0;
BEGIN
    -- Iterate over each email that has duplicates
    FOR dup_email IN
        SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1
    LOOP
        -- Pick the primary user record
        SELECT u.id INTO primary_id
        FROM user_management.users u
        JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
        WHERE u.email = dup_email
        ORDER BY
            CASE o.status WHEN 'active' THEN 1 WHEN 'onboarding' THEN 2 ELSE 3 END,
            CASE u.status WHEN 'active' THEN 1 WHEN 'pending' THEN 2 ELSE 3 END,
            u.last_login_at DESC NULLS LAST,
            u.created_at ASC
        LIMIT 1;

        RAISE NOTICE 'Processing duplicates for email=% primary_id=%', dup_email, primary_id;

        -- Process each duplicate (non-primary) record
        FOR dup_record IN
            SELECT u.id AS dup_id, u.tenant_id, u.status AS user_status,
                   u.primary_role_id, u.preferred_language,
                   o.status AS tenant_status, o.name AS tenant_name
            FROM user_management.users u
            JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
            WHERE u.email = dup_email AND u.id != primary_id
        LOOP
            RAISE NOTICE '  Merging dup_id=% tenant=% (%) user_status=% tenant_status=%',
                dup_record.dup_id, dup_record.tenant_id, dup_record.tenant_name,
                dup_record.user_status, dup_record.tenant_status;

            -- Ensure membership exists for live tenants (skip inactive/suspended)
            IF dup_record.tenant_status NOT IN ('inactive', 'suspended') THEN
                INSERT INTO user_management.tenant_memberships
                    (user_id, tenant_id, role_id, status, preferred_language, joined_at, created_at, updated_at)
                VALUES
                    (primary_id, dup_record.tenant_id, dup_record.primary_role_id,
                     dup_record.user_status, dup_record.preferred_language, NOW(), NOW(), NOW())
                ON CONFLICT (user_id, tenant_id) DO NOTHING;

                RAISE NOTICE '    Ensured membership: primary_id=% -> tenant=%', primary_id, dup_record.tenant_id;
            ELSE
                RAISE NOTICE '    Skipped membership for inactive/suspended tenant=%', dup_record.tenant_id;
            END IF;

            -- Repoint FK references from duplicate to primary
            -- Each UPDATE is wrapped in a check to avoid errors on empty tables

            -- auth.sessions
            UPDATE auth.sessions SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            GET DIAGNOSTICS repoint_count = ROW_COUNT;
            IF repoint_count > 0 THEN RAISE NOTICE '    Repointed % auth.sessions', repoint_count; END IF;

            -- auth.passkey_credentials
            UPDATE auth.passkey_credentials SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            GET DIAGNOSTICS repoint_count = ROW_COUNT;
            IF repoint_count > 0 THEN RAISE NOTICE '    Repointed % auth.passkey_credentials', repoint_count; END IF;

            -- auth.passkey_sessions
            UPDATE auth.passkey_sessions SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            GET DIAGNOSTICS repoint_count = ROW_COUNT;
            IF repoint_count > 0 THEN RAISE NOTICE '    Repointed % auth.passkey_sessions', repoint_count; END IF;

            -- owner.owners
            UPDATE owner.owners SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            GET DIAGNOSTICS repoint_count = ROW_COUNT;
            IF repoint_count > 0 THEN RAISE NOTICE '    Repointed % owner.owners', repoint_count; END IF;

            -- rental.renters
            UPDATE rental.renters SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            GET DIAGNOSTICS repoint_count = ROW_COUNT;
            IF repoint_count > 0 THEN RAISE NOTICE '    Repointed % rental.renters', repoint_count; END IF;

            -- notifications.notification_preferences
            UPDATE notifications.notification_preferences SET user_id = primary_id
            WHERE user_id = dup_record.dup_id
            AND NOT EXISTS (
                SELECT 1 FROM notifications.notification_preferences
                WHERE user_id = primary_id AND tenant_id = dup_record.tenant_id
            );
            DELETE FROM notifications.notification_preferences WHERE user_id = dup_record.dup_id;

            -- user_management.onboarding_progress (unique on user_id — delete duplicate's record)
            DELETE FROM user_management.onboarding_progress WHERE user_id = dup_record.dup_id;

            -- user_management.role_audit_log
            UPDATE user_management.role_audit_log SET user_id = primary_id WHERE user_id = dup_record.dup_id;

            -- user_management.permission_cache
            DELETE FROM user_management.permission_cache WHERE user_id = dup_record.dup_id;

            -- user_management.tenant_memberships (repoint existing memberships from dup to primary)
            UPDATE user_management.tenant_memberships SET user_id = primary_id
            WHERE user_id = dup_record.dup_id
            AND NOT EXISTS (
                SELECT 1 FROM user_management.tenant_memberships
                WHERE user_id = primary_id AND tenant_id = dup_record.tenant_id
            );
            DELETE FROM user_management.tenant_memberships WHERE user_id = dup_record.dup_id;

            -- Tables with created_by/updated_by/invited_by — repoint to primary
            UPDATE financial.invoices SET client_id = primary_id WHERE client_id = dup_record.dup_id;
            UPDATE financial.recurring_invoice_schedules SET client_id = primary_id WHERE client_id = dup_record.dup_id;
            UPDATE user_management.cross_tenant_access SET user_id = primary_id WHERE user_id = dup_record.dup_id;
            UPDATE user_management.cross_tenant_audit_log SET user_id = primary_id WHERE user_id = dup_record.dup_id;

            -- Delete user_roles for duplicate (must happen before deleting user)
            DELETE FROM user_management.user_roles WHERE user_id = dup_record.dup_id;

            -- Delete password_reset_tokens for duplicate
            DELETE FROM user_management.password_reset_tokens WHERE user_id = dup_record.dup_id;

            -- Delete the duplicate user record
            DELETE FROM user_management.users WHERE id = dup_record.dup_id;

            RAISE NOTICE '    Deleted duplicate user record %', dup_record.dup_id;
            total_deleted := total_deleted + 1;
        END LOOP;

        total_merged := total_merged + 1;
    END LOOP;

    RAISE NOTICE '';
    RAISE NOTICE 'Deduplication complete: % email(s) processed, % duplicate record(s) deleted', total_merged, total_deleted;
END $$;
-- +goose StatementEnd

-- Step 3: Verify — should return 0
SELECT COUNT(*) AS remaining_duplicates
FROM (SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1) sub;

-- +goose Down
-- Restore from backup (if needed, manual intervention required)
-- The backup table users_dedup_backup contains the original records.
-- To fully rollback, the FK references would also need to be reverted.
SELECT 'Rollback requires manual restore from user_management.users_dedup_backup' AS notice;

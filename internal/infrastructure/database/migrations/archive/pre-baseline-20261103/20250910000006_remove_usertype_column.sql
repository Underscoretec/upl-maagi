-- +goose Up
-- +goose StatementBegin

-- ====================================================================
-- REMOVE USERTYPE COLUMN
-- Date: 2025-09-10
-- Description: Removes the user_type column from users table after migration to roles
--              This is the final step in removing the legacy UserType system
-- ====================================================================

-- Step 1: Verify all users have been migrated (have at least one role)
-- This is a safety check to ensure no users are left without roles

-- Create a temporary function to check migration status
CREATE OR REPLACE FUNCTION check_usertype_migration() RETURNS boolean AS $$
DECLARE
    users_without_roles integer;
    users_without_primary_role integer;
BEGIN
    -- Check for users without any roles
    SELECT COUNT(*) INTO users_without_roles
    FROM user_management.users u
    WHERE NOT EXISTS (
        SELECT 1 FROM user_management.user_roles ur WHERE ur.user_id = u.id
    );
    
    -- Check for users without primary roles
    SELECT COUNT(*) INTO users_without_primary_role
    FROM user_management.users u
    WHERE u.primary_role_id IS NULL;
    
    -- Report status
    RAISE NOTICE 'Users without roles: %', users_without_roles;
    RAISE NOTICE 'Users without primary role: %', users_without_primary_role;
    
    -- Return true if migration is complete
    RETURN (users_without_roles = 0 AND users_without_primary_role = 0);
END;
$$ LANGUAGE plpgsql;

-- Check migration status
DO $$
DECLARE
    migration_complete boolean;
BEGIN
    SELECT check_usertype_migration() INTO migration_complete;
    
    IF NOT migration_complete THEN
        RAISE EXCEPTION 'UserType migration is not complete. Please run the previous migration first.';
    END IF;
    
    RAISE NOTICE 'UserType migration verification passed. Proceeding with column removal.';
END;
$$;

-- Step 2: Create backup table for safety (optional, can be dropped later)
CREATE TABLE IF NOT EXISTS user_management.users_usertype_backup AS
SELECT id, user_type, created_at as backup_created_at
FROM user_management.users;

-- Step 3: Remove the user_type column
ALTER TABLE user_management.users DROP COLUMN IF EXISTS user_type;

-- Step 4: Clean up the temporary function
DROP FUNCTION IF EXISTS check_usertype_migration();

-- Step 5: Update any remaining indexes that might reference user_type
-- (Most should already be handled, but this is a safety check)
DROP INDEX IF EXISTS user_management.idx_user_type;
DROP INDEX IF EXISTS user_management.idx_users_user_type;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Restore the user_type column and populate it from the backup

-- Step 1: Add the user_type column back
ALTER TABLE user_management.users 
ADD COLUMN IF NOT EXISTS user_type VARCHAR(50);

-- Step 2: Restore user_type values from backup table
UPDATE user_management.users 
SET user_type = backup.user_type,
    updated_at = now()
FROM user_management.users_usertype_backup backup
WHERE users.id = backup.id;

-- Step 3: If backup table doesn't exist, try to restore from role metadata
UPDATE user_management.users 
SET user_type = (
    SELECT r.metadata->>'legacy_user_type'
    FROM user_management.roles r
    WHERE r.id = users.primary_role_id
    AND r.metadata ? 'legacy_user_type'
),
updated_at = now()
WHERE user_type IS NULL 
  AND primary_role_id IS NOT NULL;

-- Step 4: Set default user_type for any remaining NULL values
UPDATE user_management.users 
SET user_type = 'tenant',
    updated_at = now()
WHERE user_type IS NULL;

-- Step 5: Add back the index
CREATE INDEX IF NOT EXISTS idx_users_user_type ON user_management.users(user_type);

-- Step 6: Add NOT NULL constraint
ALTER TABLE user_management.users 
ALTER COLUMN user_type SET NOT NULL;

-- +goose StatementEnd
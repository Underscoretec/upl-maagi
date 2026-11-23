-- +goose Up
-- +goose StatementBegin
-- Add 'pending' status to the users table check constraint
-- This status is needed for users created via admin tenant creation who need to activate their accounts

-- Drop the old constraint
ALTER TABLE user_management.users DROP CONSTRAINT IF EXISTS users_status_check;

-- Add the new constraint with 'pending' included
ALTER TABLE user_management.users ADD CONSTRAINT users_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'deleted', 'pending'));

COMMENT ON CONSTRAINT users_status_check ON user_management.users IS
'Valid user statuses: active (normal), inactive (disabled), suspended (temporarily blocked), deleted (soft delete), pending (awaiting activation)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert to the original constraint (without 'pending')
-- Note: This will fail if any users have 'pending' status

ALTER TABLE user_management.users DROP CONSTRAINT IF EXISTS users_status_check;

ALTER TABLE user_management.users ADD CONSTRAINT users_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'deleted'));

-- +goose StatementEnd

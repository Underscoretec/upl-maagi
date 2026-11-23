-- +goose Up
-- Migration: Add department_id column to users table
-- Purpose: Fix schema mismatch where User domain model has DepartmentID field but database lacks the column
-- Date: 2025-09-11

-- +goose StatementBegin
ALTER TABLE user_management.users
ADD COLUMN IF NOT EXISTS department_id UUID;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_users_department_id 
ON user_management.users(department_id);
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 
        FROM information_schema.tables 
        WHERE table_schema = 'user_management' 
        AND table_name = 'departments'
    ) AND NOT EXISTS (
        SELECT 1 
        FROM information_schema.table_constraints 
        WHERE constraint_schema = 'user_management' 
        AND table_name = 'users' 
        AND constraint_name = 'fk_users_department'
    ) THEN
        ALTER TABLE user_management.users
        ADD CONSTRAINT fk_users_department
        FOREIGN KEY (department_id) 
        REFERENCES user_management.departments(id)
        ON DELETE SET NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN user_management.users.department_id IS 'Optional reference to user department for organizational structure';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS user_management.idx_users_department_id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE user_management.users
DROP CONSTRAINT IF EXISTS fk_users_department;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE user_management.users
DROP COLUMN IF EXISTS department_id;
-- +goose StatementEnd
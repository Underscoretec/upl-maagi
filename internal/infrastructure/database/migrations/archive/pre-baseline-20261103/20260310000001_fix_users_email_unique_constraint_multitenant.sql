-- +goose Up
-- Migration: Fix users email unique constraint for multi-tenancy
-- Purpose: Allow the same email address across different tenants
-- Date: 2026-03-10

-- +goose StatementBegin
DO $$
BEGIN
    -- Drop the GORM-generated unique index if it exists
    IF EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname = 'user_management' AND indexname = 'idx_user_email_tenant') THEN
        DROP INDEX user_management.idx_user_email_tenant;
    END IF;

    -- Drop the original unique constraint from the migration
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'users_email_key'
               AND conrelid = 'user_management.users'::regclass) THEN
        ALTER TABLE user_management.users DROP CONSTRAINT users_email_key;
    END IF;

    -- Drop any other email-only unique index
    IF EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname = 'user_management'
               AND tablename = 'users' AND indexname = 'users_email_idx') THEN
        DROP INDEX user_management.users_email_idx;
    END IF;
END $$;
-- +goose StatementEnd

-- Create the correct multi-tenant unique constraint
-- Same email can exist in different tenants, but not twice in the same tenant
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_tenant_unique
ON user_management.users(email, tenant_id);

-- Add a regular index on email for login lookups (non-unique)
CREATE INDEX IF NOT EXISTS idx_users_email_lookup
ON user_management.users(email);

-- Add ON DELETE CASCADE foreign key from users to tenants
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_users_tenant_cascade'
                   AND conrelid = 'user_management.users'::regclass) THEN
        IF EXISTS (SELECT 1 FROM information_schema.tables
                   WHERE table_schema = 'tenant' AND table_name = 'tenants') THEN
            ALTER TABLE user_management.users
            ADD CONSTRAINT fk_users_tenant_cascade
            FOREIGN KEY (tenant_id)
            REFERENCES tenant.tenants(id)
            ON DELETE CASCADE;
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Restore the original global unique constraint on email
DROP INDEX IF EXISTS user_management.idx_users_email_tenant_unique;
DROP INDEX IF EXISTS user_management.idx_users_email_lookup;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_users_tenant_cascade'
               AND conrelid = 'user_management.users'::regclass) THEN
        ALTER TABLE user_management.users DROP CONSTRAINT fk_users_tenant_cascade;
    END IF;
END $$;
-- +goose StatementEnd

ALTER TABLE user_management.users ADD CONSTRAINT users_email_key UNIQUE (email);

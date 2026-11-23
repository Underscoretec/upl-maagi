-- +goose Up
-- +goose StatementBegin
-- Migration: Move sessions table to auth schema where it architecturally belongs
-- Purpose: Fix schema/module mismatch - sessions are part of authentication domain
-- Date: 2025-09-21

-- Move sessions table from user_management to auth schema (idempotent)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'user_management'
        AND table_name = 'sessions'
    ) THEN
        ALTER TABLE user_management.sessions SET SCHEMA auth;
    END IF;
END $$;

-- Update foreign key constraint to reference users in user_management schema (idempotent)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'auth'
        AND table_name = 'sessions'
    ) THEN
        ALTER TABLE auth.sessions
            DROP CONSTRAINT IF EXISTS sessions_user_id_fkey;

        ALTER TABLE auth.sessions
            ADD CONSTRAINT sessions_user_id_fkey
            FOREIGN KEY (user_id)
            REFERENCES user_management.users(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Update refresh_tokens foreign key if it exists
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_schema = 'auth'
        AND table_name = 'refresh_tokens'
        AND constraint_name = 'refresh_tokens_session_id_fkey'
    ) THEN
        ALTER TABLE auth.refresh_tokens
        DROP CONSTRAINT refresh_tokens_session_id_fkey;

        ALTER TABLE auth.refresh_tokens
        ADD CONSTRAINT refresh_tokens_session_id_fkey
        FOREIGN KEY (session_id)
        REFERENCES auth.sessions(id) ON DELETE CASCADE;
    END IF;
END $$;

-- Drop the unused user_sessions table in user_management schema
-- This table was created but never used (0 rows, no references in code)
DROP TABLE IF EXISTS user_management.user_sessions;

-- Add comments documenting the architectural decision (idempotent)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'auth'
        AND table_name = 'sessions'
    ) THEN
        COMMENT ON TABLE auth.sessions IS 'User authentication sessions - manages JWT tokens and session state (Auth bounded context)';
        COMMENT ON COLUMN auth.sessions.session_id IS 'Unique session identifier used in JWT claims';
        COMMENT ON COLUMN auth.sessions.refresh_token IS 'Refresh token for obtaining new access tokens';
        COMMENT ON COLUMN auth.sessions.user_id IS 'Reference to user in user_management schema (cross-module reference)';
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Move sessions back to user_management schema

-- Recreate user_sessions table if needed for rollback
CREATE TABLE IF NOT EXISTS user_management.user_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) UNIQUE NOT NULL,
    ip_address INET,
    user_agent TEXT,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_accessed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Move sessions table back to user_management
ALTER TABLE auth.sessions SET SCHEMA user_management;

-- Restore foreign key constraint
ALTER TABLE user_management.sessions
    DROP CONSTRAINT IF EXISTS sessions_user_id_fkey;

ALTER TABLE user_management.sessions
    ADD CONSTRAINT sessions_user_id_fkey
    FOREIGN KEY (user_id)
    REFERENCES user_management.users(id) ON DELETE CASCADE;

-- Restore refresh_tokens foreign key if needed
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'auth'
        AND table_name = 'refresh_tokens'
    ) THEN
        ALTER TABLE auth.refresh_tokens
        DROP CONSTRAINT IF EXISTS refresh_tokens_session_id_fkey;

        ALTER TABLE auth.refresh_tokens
        ADD CONSTRAINT refresh_tokens_session_id_fkey
        FOREIGN KEY (session_id)
        REFERENCES user_management.sessions(id) ON DELETE CASCADE;
    END IF;
END $$;

-- +goose StatementEnd
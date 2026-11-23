-- +goose Up
-- Migration: Create app schema with RLS helper functions
-- Purpose: Centralize tenant context lookups used in 34+ RLS policies.
--          Extends the pattern established by tenant.is_platform_admin().
-- Phase: 8.4 from vault-dynamic-credentials-plan.md
-- Date: 2026-03-12

-- Create a dedicated schema for application helper functions.
-- Separate from business schemas to avoid ownership conflicts.
CREATE SCHEMA IF NOT EXISTS app;

COMMENT ON SCHEMA app IS 'Application helper functions for RLS policies and tenant context';

-- Helper: returns the current tenant UUID from the session context.
-- Replaces the repeated inline expression:
--   NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
-- Used by RLS policies to enforce tenant isolation.
-- STABLE: result doesn't change within a single SQL statement.
-- SECURITY DEFINER: executes with the privileges of the function owner,
--   ensuring consistent behavior regardless of the calling role.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.current_tenant()
RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog
AS $$
    SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION app.current_tenant() IS
    'Returns the current tenant UUID from session context, or NULL if not set. Used by RLS policies.';

-- Helper: returns the current user role from the session context.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.current_user_role()
RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog
AS $$
    SELECT current_setting('app.current_user_role', true);
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION app.current_user_role() IS
    'Returns the current user role from session context, or empty string if not set.';

-- Grant access to maagi_app (current application role).
-- When app_user is created (next migration), it will also need these grants.
GRANT USAGE ON SCHEMA app TO maagi_app;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO maagi_app;

-- Ensure future functions in this schema are also granted to maagi_app.
ALTER DEFAULT PRIVILEGES IN SCHEMA app
    GRANT EXECUTE ON FUNCTIONS TO maagi_app;

-- +goose Down
DROP FUNCTION IF EXISTS app.current_user_role();
DROP FUNCTION IF EXISTS app.current_tenant();
DROP SCHEMA IF EXISTS app;

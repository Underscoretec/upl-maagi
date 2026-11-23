-- +goose Up
-- Migration: Create app_user execution role (NOLOGIN)
-- Purpose: Separate authentication from execution. maagi_app (LOGIN) connects,
--          then SET ROLE app_user to gain table access. Bare connections have
--          zero table privileges — defense in depth.
-- Phase: 8.1 from vault-dynamic-credentials-plan.md
-- Date: 2026-03-12
--
-- IMPORTANT: This migration only CREATES app_user and grants it privileges.
--            It does NOT revoke anything from maagi_app yet — that happens in
--            a later migration (20260312000005) after SET ROLE is verified.

-- Create the execution role. NOLOGIN = cannot connect directly.
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'app_user') THEN
        CREATE ROLE app_user NOLOGIN NOBYPASSRLS;
        RAISE NOTICE 'Created app_user role';
    ELSE
        RAISE NOTICE 'app_user role already exists';
    END IF;
END $$;
-- +goose StatementEnd

-- Grant schema USAGE on all 19 application schemas.
-- +goose StatementBegin
DO $$
DECLARE
    s TEXT;
    schemas TEXT[] := ARRAY[
        'tenant', 'user_management', 'auth', 'owner', 'property', 'rental',
        'financial', 'maintenance', 'tax', 'files', 'audit_management',
        'messaging', 'documents_management', 'import_management',
        'reporting', 'health_management', 'notifications',
        'engagement', 'sales'
    ];
BEGIN
    FOREACH s IN ARRAY schemas LOOP
        -- Skip schemas that may not exist yet (defensive)
        IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            EXECUTE format('GRANT USAGE ON SCHEMA %I TO app_user', s);
            EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO app_user', s);
            EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO app_user', s);
            -- Future tables/sequences automatically get grants
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO app_user', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Grant access to helper functions in app schema (from previous migration)
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'app') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA app TO app_user';
        EXECUTE 'GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- Grant execute on audit_management functions (same as maagi_app has)
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA audit_management TO app_user;

-- Grant execute on public schema functions (set_tenant_context, etc.)
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO app_user;

-- Allow maagi_app to assume app_user via SET ROLE.
GRANT app_user TO maagi_app;

COMMENT ON ROLE app_user IS 'Application execution role (NOLOGIN). Holds all table privileges. Used via SET ROLE from maagi_app.';

-- +goose Down
-- Revoke membership first, then privileges, then drop role.
REVOKE app_user FROM maagi_app;

-- +goose StatementBegin
DO $$
DECLARE
    s TEXT;
    schemas TEXT[] := ARRAY[
        'tenant', 'user_management', 'auth', 'owner', 'property', 'rental',
        'financial', 'maintenance', 'tax', 'files', 'audit_management',
        'messaging', 'documents_management', 'import_management',
        'reporting', 'health_management', 'notifications',
        'engagement', 'sales'
    ];
BEGIN
    FOREACH s IN ARRAY schemas LOOP
        IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM app_user', s);
            EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA %I FROM app_user', s);
            EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM app_user', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM app_user', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE USAGE, SELECT ON SEQUENCES FROM app_user', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

DROP ROLE IF EXISTS app_user;

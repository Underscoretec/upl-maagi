-- +goose Up
-- Migration: Create app_readonly execution role (NOLOGIN, SELECT only)
-- Purpose: Read-only role for reporting, analytics, and backup operations.
--          RLS still enforced — readonly does not mean cross-tenant.
-- Phase: 8.2 from vault-dynamic-credentials-plan.md
-- Date: 2026-03-12

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'app_readonly') THEN
        CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS;
        RAISE NOTICE 'Created app_readonly role';
    ELSE
        RAISE NOTICE 'app_readonly role already exists';
    END IF;
END $$;
-- +goose StatementEnd

-- Grant SELECT-only access on all 19 application schemas.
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
            EXECUTE format('GRANT USAGE ON SCHEMA %I TO app_readonly', s);
            EXECUTE format('GRANT SELECT ON ALL TABLES IN SCHEMA %I TO app_readonly', s);
            EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO app_readonly', s);
            -- Future tables automatically get SELECT
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT ON TABLES TO app_readonly', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO app_readonly', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Grant access to helper functions
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'app') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA app TO app_readonly';
        EXECUTE 'GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO app_readonly';
    END IF;
END $$;
-- +goose StatementEnd

-- Grant execute on public schema functions (for RLS context)
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO app_readonly;

-- Allow maagi_app to assume app_readonly (useful for reporting endpoints)
GRANT app_readonly TO maagi_app;

COMMENT ON ROLE app_readonly IS 'Read-only execution role (NOLOGIN). SELECT only on all tables. Used for reporting, analytics, and backups.';

-- +goose Down
REVOKE app_readonly FROM maagi_app;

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
            EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM app_readonly', s);
            EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA %I FROM app_readonly', s);
            EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM app_readonly', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE SELECT ON TABLES FROM app_readonly', s);
            EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE USAGE, SELECT ON SEQUENCES FROM app_readonly', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

DROP ROLE IF EXISTS app_readonly;

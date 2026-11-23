-- +goose Up
-- Migration: Revoke direct table grants and disable inheritance for maagi_app (Phase 8.1.5)
-- Purpose: Defense in depth — after this migration, maagi_app (LOGIN role)
--          can connect to the database but cannot access any tables directly.
--          All queries must go through SET ROLE app_user, which holds the actual
--          table privileges. This ensures that even a compromised connection
--          string cannot read/write data without the application explicitly
--          assuming the correct execution role.
--
-- Three-part approach:
--   1. ALTER maagi_app NOINHERIT — role-level inheritance off
--   2. Re-grant memberships with INHERIT FALSE — PG16+ per-membership control
--      (required because PG16+ membership grants carry their own inherit_option
--      which overrides the role-level NOINHERIT setting)
--   3. REVOKE direct table grants from maagi_app on all schemas
--
-- Prerequisites (must be completed BEFORE applying this migration):
--   8.1.2: SET ROLE in TenantContextMiddleware (HTTP requests)
--   8.1.3: SET ROLE in RunInBackgroundRLSContext (per-tenant background ops)
--   8.1.4a: SET ROLE in RunInSystemContext (cross-tenant schedulers)
--   app_user role exists with full table grants (migration 20260312000002)
--   maagi_app is a MEMBER OF app_user (migration 20260312000002)
--
-- What is preserved:
--   - CONNECT privilege on the database
--   - USAGE on all schemas (needed for SET ROLE app_user to resolve table names)
--   - Membership in app_user (allows SET ROLE app_user)
--
-- Rollback: Restores INHERIT and re-grants all table privileges to maagi_app.

-- Step 1: Set maagi_app to NOINHERIT so it does NOT automatically gain
-- app_user's table privileges. This is the critical change — even if direct
-- grants still exist on some tables, NOINHERIT prevents inherited access.
ALTER ROLE maagi_app NOINHERIT;

-- Step 2: Re-grant role memberships with INHERIT FALSE (PG16+ per-membership control).
-- Without this, the membership's own inherit_option=true overrides NOINHERIT.
GRANT app_user TO maagi_app WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app WITH INHERIT FALSE, SET TRUE;

-- Step 3: Revoke direct table grants from maagi_app on all schemas
-- +goose StatementBegin
DO $$
DECLARE
    schema_name TEXT;
    schemas TEXT[] := ARRAY[
        'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
BEGIN
    FOREACH schema_name IN ARRAY schemas LOOP
        -- Revoke table privileges
        EXECUTE format(
            'REVOKE SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I FROM maagi_app',
            schema_name
        );

        -- Revoke default privileges so future tables don't auto-grant to maagi_app
        EXECUTE format(
            'ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM maagi_app',
            schema_name
        );

        RAISE NOTICE 'Revoked direct table access from maagi_app on schema: %', schema_name;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Restore INHERIT and re-grant all table privileges to maagi_app for rollback

-- Step 1: Restore INHERIT so maagi_app inherits app_user privileges again
ALTER ROLE maagi_app INHERIT;

-- Step 2: Restore per-membership INHERIT TRUE
GRANT app_user TO maagi_app WITH INHERIT TRUE, SET TRUE;
GRANT app_readonly TO maagi_app WITH INHERIT TRUE, SET TRUE;

-- Step 3: Re-grant direct table privileges
-- +goose StatementBegin
DO $$
DECLARE
    schema_name TEXT;
    schemas TEXT[] := ARRAY[
        'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
BEGIN
    FOREACH schema_name IN ARRAY schemas LOOP
        EXECUTE format(
            'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO maagi_app',
            schema_name
        );
        EXECUTE format(
            'ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maagi_app',
            schema_name
        );

        RAISE NOTICE 'Re-granted table access to maagi_app on schema: %', schema_name;
    END LOOP;
END $$;
-- +goose StatementEnd

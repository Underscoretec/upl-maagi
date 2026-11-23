-- +goose Up
-- Migration: Phase 1 of dev/prod role parity — create migration_role and transfer ownership
-- Purpose:
--   Today, maagi_user (a PostgreSQL superuser) owns every application schema,
--   every table, every sequence, every function, and every RLS policy in the
--   data tier. It is ALSO the role that runs Goose migrations in production.
--   Coupling these two responsibilities to a single superuser:
--     - Blocks enforcing NOINHERIT + SET ROLE uniformly across environments,
--       which is the root cause of the dev/prod parity gap that hid PR #545.
--     - Prevents removing superuser from the runtime .env (deferred Phase 7).
--     - Blocks Vault Phase 5.7 (root credential rotation) — which cannot proceed
--       while migrations and runtime share the same privileged role.
--
--   This migration creates a dedicated NOINHERIT BYPASSRLS role 'migration_role'
--   and transfers ownership of all application schemas + their contained objects
--   to it. After Phase 5 wires up the deploy workflow to log in as migration_role,
--   the runtime role (maagi_app) can be safely demoted in Phase 7.
--
--   Inventory affected by ownership transfer (21 schemas total):
--     app, audit_management, auth, documents_management, engagement, files,
--     financial, health_management, import_management, maintenance, messaging,
--     notifications, ocr, owner, property, rental, reporting, sales, tax,
--     tenant, user_management
--
--   PLUS: public.goose_db_version (the Goose ledger table) + its backing sequence.
--   The 'public' SCHEMA itself stays owned by postgres — only the goose tracking
--   table changes owner, because migration_role is the role that will write to
--   it from now on.
--
--   Role semantics (mirrors dynamic-credentials/README.md):
--     CREATE ROLE migration_role
--       LOGIN              -- can connect with a password
--       NOINHERIT          -- privileges are NOT inherited; SET ROLE required
--       BYPASSRLS          -- data-fix migrations work on FORCE RLS tables
--       PASSWORD NULL;     -- password set out-of-band from Vault KV (Phase 5)
--
--   NOTE: Until Phase 5 sets a password, migration_role exists but cannot connect.
--   Phase 1 lays the foundation; Phase 3 (dev) and Phase 5 (staging/prod) switch
--   the migration runner over.
--
-- Affected:
--   - Creates role migration_role (LOGIN NOINHERIT BYPASSRLS, no password)
--   - ALTER SCHEMA ... OWNER TO migration_role for 21 application schemas
--   - ALTER TABLE / SEQUENCE / VIEW / MATERIALIZED VIEW / FOREIGN TABLE / FUNCTION
--     ownership change for every object in those schemas
--   - ALTER TABLE public.goose_db_version + sequence to migration_role
--   - GRANT USAGE ON SCHEMA public TO migration_role (for goose_db_version access)
--   - ALTER DEFAULT PRIVILEGES FOR ROLE migration_role so future objects created
--     by it automatically grant access to app_user / app_readonly
--   - GRANT app_user TO migration_role WITH INHERIT FALSE (for SET ROLE if needed)
-- Date: 2026-06-14
-- Phase: 1 of dev/prod role parity worktree
--        See docs/implementation/security/dev-prod-role-parity/PLAN.md

-- Step 1: Create the role.
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'migration_role') THEN
        CREATE ROLE migration_role
            LOGIN
            NOINHERIT
            BYPASSRLS
            PASSWORD NULL;
        COMMENT ON ROLE migration_role IS
            'Schema migration role. LOGIN with password set out-of-band from Vault KV. '
            'Owns every application schema + contained objects (tables, sequences, '
            'functions, views). NOINHERIT enforces explicit privilege use. BYPASSRLS '
            'allows data-fix migrations on FORCE ROW LEVEL SECURITY tables. '
            'Created by 20260614231327_create_migration_role_and_transfer_ownership.';
        RAISE NOTICE 'Created migration_role';
    ELSE
        RAISE NOTICE 'migration_role already exists — skipping CREATE';
    END IF;
END $$;
-- +goose StatementEnd

-- Step 2: Transfer ownership of the 21 application schemas.
-- 'public' is intentionally excluded — it stays owned by postgres (Postgres default).
-- Schemas that do not yet exist on a fresh database are skipped (defensive).
-- +goose StatementBegin
DO $$
DECLARE
    s TEXT;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
BEGIN
    FOREACH s IN ARRAY schemas LOOP
        IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            EXECUTE format('ALTER SCHEMA %I OWNER TO migration_role', s);
        ELSE
            RAISE NOTICE 'Schema % does not exist — skipping ownership transfer', s;
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Step 3: Transfer ownership of all relations (tables, partitioned tables,
-- sequences, views, materialized views, foreign tables) in those schemas.
-- relkind reference: 'r' = table, 'p' = partitioned table, 'S' = sequence,
--                    'v' = view, 'm' = materialized view, 'f' = foreign table
-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
    target_oid OID := (SELECT oid FROM pg_roles WHERE rolname = 'migration_role');
BEGIN
    FOR r IN
        SELECT n.nspname AS schema_name, c.relname AS rel_name, c.relkind AS rel_kind
        FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = ANY(schemas)
          AND c.relkind IN ('r', 'p', 'S', 'v', 'm', 'f')
          AND c.relowner != target_oid
    LOOP
        BEGIN
            CASE r.rel_kind
                WHEN 'r' THEN EXECUTE format('ALTER TABLE %I.%I OWNER TO migration_role',             r.schema_name, r.rel_name);
                WHEN 'p' THEN EXECUTE format('ALTER TABLE %I.%I OWNER TO migration_role',             r.schema_name, r.rel_name);
                WHEN 'S' THEN EXECUTE format('ALTER SEQUENCE %I.%I OWNER TO migration_role',          r.schema_name, r.rel_name);
                WHEN 'v' THEN EXECUTE format('ALTER VIEW %I.%I OWNER TO migration_role',              r.schema_name, r.rel_name);
                WHEN 'm' THEN EXECUTE format('ALTER MATERIALIZED VIEW %I.%I OWNER TO migration_role', r.schema_name, r.rel_name);
                WHEN 'f' THEN EXECUTE format('ALTER FOREIGN TABLE %I.%I OWNER TO migration_role',     r.schema_name, r.rel_name);
            END CASE;
        EXCEPTION WHEN OTHERS THEN
            RAISE WARNING 'Failed to transfer ownership of %.% (relkind=%): %',
                r.schema_name, r.rel_name, r.rel_kind, SQLERRM;
        END;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Step 4: Transfer ownership of all functions/procedures in those schemas.
-- This includes SECURITY DEFINER functions (e.g. tenant.list_tenants_for_workflow_reconciler
-- from PR #545 + #546). SECURITY DEFINER semantics survive owner change because
-- migration_role has BYPASSRLS — so the RLS bypass behaviour the function relies
-- on is preserved.
-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
    target_oid OID := (SELECT oid FROM pg_roles WHERE rolname = 'migration_role');
BEGIN
    FOR r IN
        SELECT n.nspname AS schema_name,
               p.proname AS func_name,
               pg_catalog.pg_get_function_identity_arguments(p.oid) AS args
        FROM pg_proc p
        JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE n.nspname = ANY(schemas)
          AND p.proowner != target_oid
    LOOP
        BEGIN
            EXECUTE format('ALTER FUNCTION %I.%I(%s) OWNER TO migration_role',
                           r.schema_name, r.func_name, r.args);
        EXCEPTION WHEN OTHERS THEN
            RAISE WARNING 'Failed to transfer function %.%(%): %',
                r.schema_name, r.func_name, r.args, SQLERRM;
        END;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Step 5: Transfer ownership of the Goose ledger table.
-- The public SCHEMA stays owned by postgres — only the goose_db_version table
-- and its backing sequence change owner. migration_role will be the role
-- writing to this table from Phase 5 onwards.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'public' AND c.relname = 'goose_db_version' AND c.relkind = 'r'
    ) THEN
        EXECUTE 'ALTER TABLE public.goose_db_version OWNER TO migration_role';
        RAISE NOTICE 'Transferred public.goose_db_version to migration_role';
    ELSE
        RAISE NOTICE 'public.goose_db_version does not exist — Goose has not initialized yet';
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'public' AND c.relname = 'goose_db_version_id_seq' AND c.relkind = 'S'
    ) THEN
        EXECUTE 'ALTER SEQUENCE public.goose_db_version_id_seq OWNER TO migration_role';
    END IF;
END $$;
-- +goose StatementEnd

-- Step 6: Grant migration_role USAGE on the public schema so it can resolve
-- public.goose_db_version when running future migrations. (USAGE on a schema
-- is required to reference objects in it, even when you own those objects.)
GRANT USAGE ON SCHEMA public TO migration_role;

-- Step 7: ALTER DEFAULT PRIVILEGES — when migration_role creates new tables /
-- sequences in these schemas going forward, app_user and app_readonly must
-- automatically get their grants. The existing ALTER DEFAULT PRIVILEGES
-- statements from migrations 20260312000002 / 20260312000003 are tied to
-- maagi_user as the creating role, so they will NOT fire for objects created
-- by migration_role. This step adds the migration_role-anchored equivalents.
-- +goose StatementBegin
DO $$
DECLARE
    s TEXT;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
BEGIN
    FOREACH s IN ARRAY schemas LOOP
        IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            CONTINUE;
        END IF;

        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT USAGE, SELECT ON SEQUENCES TO app_user', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT EXECUTE ON FUNCTIONS TO app_user', s);
        END IF;

        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_readonly') THEN
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT SELECT ON TABLES TO app_readonly', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT SELECT ON SEQUENCES TO app_readonly', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'GRANT EXECUTE ON FUNCTIONS TO app_readonly', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

-- Step 8: Allow migration_role to SET ROLE app_user if a migration needs to
-- verify app_user-visible state. NOINHERIT means the privileges are NOT
-- inherited automatically — an explicit SET ROLE is required.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT app_user TO migration_role WITH INHERIT FALSE, SET TRUE';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Revert by transferring ownership back to the original superuser.
-- The target role name varies between environments:
--   - Production runbook convention: maagi_user (single g)
--   - Local dev container: maggi_user (double g, historical typo)
--   - Last-resort fallback: any superuser available
-- We detect dynamically rather than hardcoding either name. If no suitable
-- target exists, the down is a no-op (operator must reassign manually).

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'REVOKE app_user FROM migration_role';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE
    s TEXT;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
BEGIN
    FOREACH s IN ARRAY schemas LOOP
        IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            CONTINUE;
        END IF;
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM app_user', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE USAGE, SELECT ON SEQUENCES FROM app_user', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE EXECUTE ON FUNCTIONS FROM app_user', s);
        END IF;
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_readonly') THEN
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE SELECT ON TABLES FROM app_readonly', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE SELECT ON SEQUENCES FROM app_readonly', s);
            EXECUTE format(
                'ALTER DEFAULT PRIVILEGES FOR ROLE migration_role IN SCHEMA %I '
                'REVOKE EXECUTE ON FUNCTIONS FROM app_readonly', s);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

REVOKE USAGE ON SCHEMA public FROM migration_role;

-- +goose StatementBegin
DO $$
DECLARE
    r RECORD;
    s TEXT;
    target_user TEXT;
    schemas TEXT[] := ARRAY[
        'app', 'audit_management', 'auth', 'documents_management', 'engagement',
        'files', 'financial', 'health_management', 'import_management',
        'maintenance', 'messaging', 'notifications', 'ocr', 'owner',
        'property', 'rental', 'reporting', 'sales',
        'tax', 'tenant', 'user_management'
    ];
    source_oid OID;
BEGIN
    -- Pick the first available superuser to receive ownership.
    -- Preference order:
    --   1. maagi_user (prod / runbook convention)
    --   2. maggi_user (local dev container, historical typo)
    --   3. postgres   (last-resort default)
    -- If none exists, leave ownership as-is and emit a notice.
    SELECT rolname INTO target_user
    FROM pg_roles
    WHERE rolname IN ('maagi_user', 'maggi_user', 'postgres')
      AND rolsuper
    ORDER BY CASE rolname
        WHEN 'maagi_user' THEN 1
        WHEN 'maggi_user' THEN 2
        WHEN 'postgres'   THEN 3
    END
    LIMIT 1;

    IF target_user IS NULL THEN
        RAISE NOTICE 'No superuser (maagi_user / maggi_user / postgres) found — leaving migration_role as owner; operator must reassign manually';
        RETURN;
    END IF;

    RAISE NOTICE 'Reverting ownership to %', target_user;

    -- Goose ledger
    IF EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'public' AND c.relname = 'goose_db_version' AND c.relkind = 'r'
    ) THEN
        EXECUTE format('ALTER TABLE public.goose_db_version OWNER TO %I', target_user);
    END IF;
    IF EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'public' AND c.relname = 'goose_db_version_id_seq' AND c.relkind = 'S'
    ) THEN
        EXECUTE format('ALTER SEQUENCE public.goose_db_version_id_seq OWNER TO %I', target_user);
    END IF;

    SELECT oid INTO source_oid FROM pg_roles WHERE rolname = 'migration_role';

    -- Functions first (depend on schemas being writable for migration_role,
    -- which still is until we flip schema ownership at the end).
    FOR r IN
        SELECT n.nspname AS schema_name,
               p.proname AS func_name,
               pg_catalog.pg_get_function_identity_arguments(p.oid) AS args
        FROM pg_proc p
        JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE n.nspname = ANY(schemas)
          AND p.proowner = source_oid
    LOOP
        BEGIN
            EXECUTE format('ALTER FUNCTION %I.%I(%s) OWNER TO %I',
                           r.schema_name, r.func_name, r.args, target_user);
        EXCEPTION WHEN OTHERS THEN
            RAISE WARNING 'Failed to revert function %.%(%): %',
                r.schema_name, r.func_name, r.args, SQLERRM;
        END;
    END LOOP;

    -- Relations
    FOR r IN
        SELECT n.nspname AS schema_name, c.relname AS rel_name, c.relkind AS rel_kind
        FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = ANY(schemas)
          AND c.relkind IN ('r', 'p', 'S', 'v', 'm', 'f')
          AND c.relowner = source_oid
    LOOP
        BEGIN
            CASE r.rel_kind
                WHEN 'r' THEN EXECUTE format('ALTER TABLE %I.%I OWNER TO %I',             r.schema_name, r.rel_name, target_user);
                WHEN 'p' THEN EXECUTE format('ALTER TABLE %I.%I OWNER TO %I',             r.schema_name, r.rel_name, target_user);
                WHEN 'S' THEN EXECUTE format('ALTER SEQUENCE %I.%I OWNER TO %I',          r.schema_name, r.rel_name, target_user);
                WHEN 'v' THEN EXECUTE format('ALTER VIEW %I.%I OWNER TO %I',              r.schema_name, r.rel_name, target_user);
                WHEN 'm' THEN EXECUTE format('ALTER MATERIALIZED VIEW %I.%I OWNER TO %I', r.schema_name, r.rel_name, target_user);
                WHEN 'f' THEN EXECUTE format('ALTER FOREIGN TABLE %I.%I OWNER TO %I',     r.schema_name, r.rel_name, target_user);
            END CASE;
        EXCEPTION WHEN OTHERS THEN
            RAISE WARNING 'Failed to revert relation %.% (relkind=%): %',
                r.schema_name, r.rel_name, r.rel_kind, SQLERRM;
        END;
    END LOOP;

    -- Schemas last
    FOREACH s IN ARRAY schemas LOOP
        IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = s) THEN
            EXECUTE format('ALTER SCHEMA %I OWNER TO %I', s, target_user);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

DROP ROLE IF EXISTS migration_role;

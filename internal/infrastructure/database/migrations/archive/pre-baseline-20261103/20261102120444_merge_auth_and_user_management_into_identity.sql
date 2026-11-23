-- +goose Up
-- +goose StatementBegin
-- PREREQUISITE CHECK (fail-fast): this migration relocates/rewrites 13 functions, which
-- requires the migration runner to OWN them. All are migration_role-owned EXCEPT
-- public.revoke_expired_cross_tenant_access (created as superuser in an early migration,
-- 20250930000001). If the runner is not a superuser (dev/prod run as migration_role) and
-- does not own every function below, raise NOW with the exact ALTER … OWNER commands to
-- run as a superuser first — instead of failing cryptically mid-transaction. A superuser
-- runner (CI / `make sqlc-schema`) owns everything implicitly and skips this check.
DO $$
DECLARE
    fixes text;
BEGIN
    IF (SELECT rolsuper FROM pg_roles WHERE rolname = current_user) THEN
        RETURN;
    END IF;
    SELECT string_agg(format('ALTER FUNCTION %s OWNER TO %I;', p.oid::regprocedure, current_user), E'\n')
      INTO fixes
    FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE (
        (n.nspname = 'public' AND p.proname = 'revoke_expired_cross_tenant_access')
        OR (n.nspname = 'app' AND p.proname IN ('list_role_permissions','find_permission_by_slug'))
        OR (n.nspname = 'auth' AND p.proname IN ('cleanup_expired_passkey_sessions','lookup_session_by_refresh_token'))
        OR (n.nspname = 'user_management')
    )
    AND pg_get_userbyid(p.proowner) <> current_user;
    IF fixes IS NOT NULL THEN
        RAISE EXCEPTION E'identity merge prerequisite not met — these functions are not owned by "%"; run as a superuser first:\n%', current_user, fixes;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Migration: MERGE `auth` + `user_management` -> `identity` (schema-rename track, step 6, LAST).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (the two identity-domain schemas become one `identity` schema).
--
-- This is a MERGE, not a rename. Strategy (fewest catalog ops): rename the larger
-- schema (user_management: 22 tables + 8 functions) to `identity` so all its objects
-- move by OID for free, then SET SCHEMA the 10 live `auth` tables + 2 `auth` functions
-- into `identity`, then DROP the now-empty `auth` schema.
--
-- Preconditions (satisfied by 20261102115736_drop_dead_tables_before_identity_merge):
--   - the password_reset_tokens COLLISION is gone (dead auth.password_reset_tokens dropped;
--     the live table is user_management.password_reset_tokens, which rename carries).
--   - dead user_management backups dropped.
--
-- Grants: identity (= renamed user_management) and auth carry IDENTICAL schema-USAGE
-- grantees (maagi_app, app_user, app_readonly USAGE; migration_role CREATE+USAGE), and
-- RENAME/SET SCHEMA preserve object grants + RLS by OID — so no re-grant is needed.
--
-- FUNCTION-BODY GOTCHA: RENAME/SET SCHEMA move functions by OID but do NOT rewrite their
-- bodies. 12 functions schema-qualify the old names and are CREATE OR REPLACE'd below to
-- target `identity.*` (and their `SET search_path` pins updated): the 8 user_management
-- helpers, the 2 auth helpers, and the 2 `app.*` SECURITY DEFINER permission-loaders
-- (whose bodies read user_management.* — their RETURN TYPE `user_management.permissions`
-- moves by OID on the rename, so CREATE OR REPLACE with `identity.permissions` matches).
--
-- migration_role owns both schemas + all their tables/functions -> those ops are
-- owner-runnable (not superuser). The ONE exception is
-- public.revoke_expired_cross_tenant_access(), created as superuser in an early
-- migration (20250930000001) and therefore owned by the bootstrap superuser, which
-- migration_role cannot relocate.
--
-- PREREQUISITE (one-time, superuser, out-of-band — same class as the out-of-band
-- `GRANT CREATE ON DATABASE ... TO migration_role`):
--     ALTER FUNCTION public.revoke_expired_cross_tenant_access() OWNER TO migration_role;
-- Run it before this migration on any environment whose migrations run as
-- migration_role (dev, prod). CI / `make sqlc-schema` replay as superuser and do not
-- need it. Without it, the `ALTER FUNCTION … SET SCHEMA identity` below fails with
-- "must be owner of function revoke_expired_cross_tenant_access".
--
-- Deploy: this merge gets its OWN prod deploy + a short maintenance window (the old slots
-- would need to serve writes; read-only transitional views can't, so we take the window).

-- 1. Rename the larger schema; its 22 tables + 8 functions + composite types move by OID.
ALTER SCHEMA user_management RENAME TO identity;

-- 2. Move the 10 live auth tables (indexes/constraints/RLS follow) into identity.
ALTER TABLE auth.api_keys                  SET SCHEMA identity;
ALTER TABLE auth.email_verification_tokens SET SCHEMA identity;
ALTER TABLE auth.login_attempts            SET SCHEMA identity;
ALTER TABLE auth.oauth_accounts            SET SCHEMA identity;
ALTER TABLE auth.oauth_providers           SET SCHEMA identity;
ALTER TABLE auth.passkey_credentials       SET SCHEMA identity;
ALTER TABLE auth.passkey_sessions          SET SCHEMA identity;
ALTER TABLE auth.refresh_tokens            SET SCHEMA identity;
ALTER TABLE auth.sessions                  SET SCHEMA identity;
ALTER TABLE auth.two_factor_auth           SET SCHEMA identity;

-- 3. Move the 2 auth functions into identity.
ALTER FUNCTION auth.cleanup_expired_passkey_sessions()      SET SCHEMA identity;
ALTER FUNCTION auth.lookup_session_by_refresh_token(text)   SET SCHEMA identity;

-- 4. Relocate the one app-authored public function tied to this merge into identity
-- (it maintains cross_tenant_access, which now lives in identity; 0 code references).
-- public should hold only the goose version table + extension-owned functions.
ALTER FUNCTION public.revoke_expired_cross_tenant_access()  SET SCHEMA identity;

-- 5. auth is now empty -> drop it.
DROP SCHEMA auth;
-- +goose StatementEnd

-- 5. Rewrite the 12 function bodies to target identity.* (+ fix search_path pins).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.queue_cache_invalidation()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    event_payload JSONB;
    affected_user_id UUID;
    affected_tenant_id UUID;
BEGIN
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        SELECT tenant_id INTO affected_tenant_id
        FROM identity.users
        WHERE id = affected_user_id;
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'user_id', affected_user_id::TEXT,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        affected_user_id := NULL;
        SELECT tenant_id INTO affected_tenant_id
        FROM identity.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'permission_id', COALESCE(NEW.permission_id, OLD.permission_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSE
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'timestamp', NOW()::TEXT
        )::JSONB;
    END IF;

    INSERT INTO messaging.event_outbox (
        id, tenant_id, aggregate_type, aggregate_id, event_type, event_version,
        payload, metadata, created_at, published_at, published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID),
        'Authorization',
        COALESCE(affected_user_id, gen_random_uuid()),
        'authorization.cache.invalidate',
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.lookup_activation_code(p_code_hash character varying)
 RETURNS TABLE(id uuid, tenant_id uuid, user_email character varying, code_hash character varying, expires_at timestamp with time zone, used_at timestamp with time zone, status character varying, attempt_count integer, metadata jsonb, created_at timestamp with time zone, updated_at timestamp with time zone, created_by uuid, updated_by uuid, version integer)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT ac.id, ac.tenant_id, ac.user_email, ac.code_hash,
           ac.expires_at, ac.used_at, ac.status, ac.attempt_count,
           ac.metadata, ac.created_at, ac.updated_at,
           ac.created_by, ac.updated_by, ac.version
    FROM identity.activation_codes ac
    WHERE ac.code_hash = p_code_hash
      AND ac.status = 'active'
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.find_user_memberships_by_email(p_email text)
 RETURNS TABLE(user_id uuid, tenant_id uuid, role_id uuid, membership_status text)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT tm.user_id, tm.tenant_id, tm.role_id, tm.status
    FROM identity.tenant_memberships tm
    JOIN identity.users u ON u.id = tm.user_id
    WHERE u.email = p_email AND tm.status = 'active';
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.validate_user_role_assignment()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_user_tenant_id UUID;
    v_role_tenant_id UUID;
    v_is_system_role BOOLEAN;
    v_role_category VARCHAR(50);
BEGIN
    SELECT tenant_id INTO v_user_tenant_id
    FROM identity.users
    WHERE id = NEW.user_id;

    SELECT tenant_id, is_system_role, category
    INTO v_role_tenant_id, v_is_system_role, v_role_category
    FROM identity.roles
    WHERE id = NEW.role_id;

    IF v_is_system_role = TRUE AND v_role_category = 'system' THEN
        IF v_user_tenant_id != '00000000-0000-0000-0000-000000000001' THEN
            RAISE WARNING 'System role assigned to non-system tenant user. User: %, Role: %',
                NEW.user_id, NEW.role_id;
        END IF;
    END IF;

    IF v_is_system_role = FALSE OR v_is_system_role IS NULL THEN
        IF v_role_tenant_id != v_user_tenant_id THEN
            RAISE WARNING 'Tenant role assigned to user from different tenant. User tenant: %, Role tenant: %',
                v_user_tenant_id, v_role_tenant_id;
        END IF;
    END IF;

    RETURN NEW;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.find_user_tenant_ids_by_email(p_email text)
 RETURNS TABLE(user_id uuid, tenant_id uuid, primary_role_id uuid, status text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT u.id, u.tenant_id, u.primary_role_id, u.status::TEXT
    FROM identity.users u
    WHERE u.email = p_email
      AND u.status = 'active';
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.lookup_invitation_tenant(p_token text)
 RETURNS TABLE(tenant_id uuid, invitation_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT i.tenant_id, i.id
    FROM identity.team_invitations i
    WHERE i.token = p_token
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.lookup_role_with_permissions(p_role_id uuid)
 RETURNS TABLE(role_id uuid, role_name text, role_slug text, role_ui_profile text, role_category text, role_org_level integer, perm_slug text)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT r.id, r.name, r.slug,
           COALESCE(r.ui_profile, ''),
           COALESCE(r.category, ''),
           COALESCE(r.organization_level, 0),
           COALESCE(p.slug, '')
    FROM identity.roles r
    LEFT JOIN identity.role_permissions rp ON rp.role_id = r.id
    LEFT JOIN identity.permissions p ON p.id = rp.permission_id
    WHERE r.id = p_role_id;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.find_user_auth_context(p_user_id uuid)
 RETURNS TABLE(user_id uuid, tenant_id uuid, email text, first_name text, last_name text, status text, primary_role_id uuid, role_id uuid, role_name text, role_slug text, role_ui_profile text, role_category text, role_org_level integer, perm_id uuid, perm_slug text, perm_category text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
                SELECT
                    u.id              AS user_id,
                    u.tenant_id       AS tenant_id,
                    u.email           AS email,
                    u.first_name      AS first_name,
                    u.last_name       AS last_name,
                    u.status::text    AS status,
                    u.primary_role_id AS primary_role_id,
                    r.id              AS role_id,
                    r.name            AS role_name,
                    r.slug            AS role_slug,
                    r.ui_profile      AS role_ui_profile,
                    r.category        AS role_category,
                    r.organization_level AS role_org_level,
                    p.id              AS perm_id,
                    p.slug            AS perm_slug,
                    p.category        AS perm_category
                  FROM identity.users u
                  LEFT JOIN identity.user_roles ur ON ur.user_id = u.id
                  LEFT JOIN identity.roles r ON r.id = ur.role_id
                  LEFT JOIN identity.role_permissions rp ON rp.role_id = r.id
                  LEFT JOIN identity.permissions p ON p.id = rp.permission_id
                 WHERE u.id = p_user_id
                   AND u.status = 'active';
            $function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.cleanup_expired_passkey_sessions()
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM identity.passkey_sessions
    WHERE expires_at < CURRENT_TIMESTAMP;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.lookup_session_by_refresh_token(p_token text)
 RETURNS TABLE(id uuid, user_id uuid, tenant_id uuid, refresh_token text, expires_at timestamp with time zone, created_at timestamp with time zone, updated_at timestamp with time zone)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'identity'
AS $function$
    SELECT s.id, s.user_id, s.tenant_id, s.refresh_token,
           s.expires_at, s.created_at, s.updated_at
    FROM identity.sessions s
    WHERE s.refresh_token = p_token;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
-- app.* SECURITY DEFINER permission-loaders: bodies read the identity tables now; the
-- RETURN TYPE moved by OID on the rename (identity.permissions), so CREATE OR REPLACE matches.
CREATE OR REPLACE FUNCTION app.list_role_permissions(p_role_id uuid)
 RETURNS SETOF identity.permissions
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public'
AS $function$
    WITH RECURSIVE role_chain(role_id) AS (
        SELECT p_role_id
        UNION
        SELECT r.parent_role_id
        FROM   identity.roles r
        JOIN   role_chain rc ON rc.role_id = r.id
        WHERE  r.parent_role_id IS NOT NULL
    )
    SELECT DISTINCT p.*
    FROM   identity.role_permissions rp
    JOIN   identity.permissions p ON p.id = rp.permission_id
    JOIN   role_chain rc ON rc.role_id = rp.role_id;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.find_permission_by_slug(p_slug text)
 RETURNS identity.permissions
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public'
AS $function$
    SELECT *
    FROM identity.permissions
    WHERE slug = p_slug
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
-- revoke_expired_cross_tenant_access now lives in identity (moved above); its body reads
-- cross_tenant_access there.
CREATE OR REPLACE FUNCTION identity.revoke_expired_cross_tenant_access()
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    revoked_count INTEGER;
BEGIN
    UPDATE identity.cross_tenant_access
    SET
        is_active = false,
        revoked_at = NOW(),
        updated_at = NOW()
    WHERE
        is_active = true
        AND expires_at IS NOT NULL
        AND expires_at < NOW();

    GET DIAGNOSTICS revoked_count = ROW_COUNT;
    RETURN revoked_count;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'identity') THEN
        RAISE EXCEPTION 'merge failed: identity schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name IN ('auth','user_management')) THEN
        RAISE EXCEPTION 'merge incomplete: auth/user_management schema still present';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='identity' AND c.relname='users')
    OR NOT EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='identity' AND c.relname='sessions') THEN
        RAISE EXCEPTION 'merge incomplete: identity.users / identity.sessions not present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Reverse the merge. NOTE: recreating `auth` loses nothing structurally (schema grants
-- are restored below); this Down is for dev/CI rollback.
CREATE SCHEMA IF NOT EXISTS auth;
GRANT USAGE ON SCHEMA auth TO maagi_app, app_user, app_readonly;
GRANT CREATE, USAGE ON SCHEMA auth TO migration_role;

ALTER TABLE identity.api_keys                  SET SCHEMA auth;
ALTER TABLE identity.email_verification_tokens SET SCHEMA auth;
ALTER TABLE identity.login_attempts            SET SCHEMA auth;
ALTER TABLE identity.oauth_accounts            SET SCHEMA auth;
ALTER TABLE identity.oauth_providers           SET SCHEMA auth;
ALTER TABLE identity.passkey_credentials       SET SCHEMA auth;
ALTER TABLE identity.passkey_sessions          SET SCHEMA auth;
ALTER TABLE identity.refresh_tokens            SET SCHEMA auth;
ALTER TABLE identity.sessions                  SET SCHEMA auth;
ALTER TABLE identity.two_factor_auth           SET SCHEMA auth;

ALTER FUNCTION identity.cleanup_expired_passkey_sessions()    SET SCHEMA auth;
ALTER FUNCTION identity.lookup_session_by_refresh_token(text) SET SCHEMA auth;

ALTER FUNCTION identity.revoke_expired_cross_tenant_access()   SET SCHEMA public;

ALTER SCHEMA identity RENAME TO user_management;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    event_payload JSONB;
    affected_user_id UUID;
    affected_tenant_id UUID;
BEGIN
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.users
        WHERE id = affected_user_id;
        event_payload := json_build_object(
            'operation', TG_OP, 'table', TG_TABLE_NAME,
            'user_id', affected_user_id::TEXT,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        affected_user_id := NULL;
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);
        event_payload := json_build_object(
            'operation', TG_OP, 'table', TG_TABLE_NAME,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'permission_id', COALESCE(NEW.permission_id, OLD.permission_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSE
        event_payload := json_build_object(
            'operation', TG_OP, 'table', TG_TABLE_NAME, 'timestamp', NOW()::TEXT
        )::JSONB;
    END IF;

    INSERT INTO messaging.event_outbox (
        id, tenant_id, aggregate_type, aggregate_id, event_type, event_version,
        payload, metadata, created_at, published_at, published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID),
        'Authorization', COALESCE(affected_user_id, gen_random_uuid()),
        'authorization.cache.invalidate', 1, event_payload,
        json_build_object('source', 'permission_cache_trigger'), NOW(), NULL, 0
    );

    RETURN COALESCE(NEW, OLD);
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_activation_code(p_code_hash character varying)
 RETURNS TABLE(id uuid, tenant_id uuid, user_email character varying, code_hash character varying, expires_at timestamp with time zone, used_at timestamp with time zone, status character varying, attempt_count integer, metadata jsonb, created_at timestamp with time zone, updated_at timestamp with time zone, created_by uuid, updated_by uuid, version integer)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
    SELECT ac.id, ac.tenant_id, ac.user_email, ac.code_hash,
           ac.expires_at, ac.used_at, ac.status, ac.attempt_count,
           ac.metadata, ac.created_at, ac.updated_at,
           ac.created_by, ac.updated_by, ac.version
    FROM user_management.activation_codes ac
    WHERE ac.code_hash = p_code_hash
      AND ac.status = 'active'
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_memberships_by_email(p_email text)
 RETURNS TABLE(user_id uuid, tenant_id uuid, role_id uuid, membership_status text)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
    SELECT tm.user_id, tm.tenant_id, tm.role_id, tm.status
    FROM user_management.tenant_memberships tm
    JOIN user_management.users u ON u.id = tm.user_id
    WHERE u.email = p_email AND tm.status = 'active';
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.validate_user_role_assignment()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    v_user_tenant_id UUID;
    v_role_tenant_id UUID;
    v_is_system_role BOOLEAN;
    v_role_category VARCHAR(50);
BEGIN
    SELECT tenant_id INTO v_user_tenant_id
    FROM user_management.users
    WHERE id = NEW.user_id;

    SELECT tenant_id, is_system_role, category
    INTO v_role_tenant_id, v_is_system_role, v_role_category
    FROM user_management.roles
    WHERE id = NEW.role_id;

    IF v_is_system_role = TRUE AND v_role_category = 'system' THEN
        IF v_user_tenant_id != '00000000-0000-0000-0000-000000000001' THEN
            RAISE WARNING 'System role assigned to non-system tenant user. User: %, Role: %',
                NEW.user_id, NEW.role_id;
        END IF;
    END IF;

    IF v_is_system_role = FALSE OR v_is_system_role IS NULL THEN
        IF v_role_tenant_id != v_user_tenant_id THEN
            RAISE WARNING 'Tenant role assigned to user from different tenant. User tenant: %, Role tenant: %',
                v_user_tenant_id, v_role_tenant_id;
        END IF;
    END IF;

    RETURN NEW;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_tenant_ids_by_email(p_email text)
 RETURNS TABLE(user_id uuid, tenant_id uuid, primary_role_id uuid, status text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
    SELECT u.id, u.tenant_id, u.primary_role_id, u.status::TEXT
    FROM user_management.users u
    WHERE u.email = p_email
      AND u.status = 'active';
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_invitation_tenant(p_token text)
 RETURNS TABLE(tenant_id uuid, invitation_id uuid)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
    SELECT i.tenant_id, i.id
    FROM user_management.team_invitations i
    WHERE i.token = p_token
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_role_with_permissions(p_role_id uuid)
 RETURNS TABLE(role_id uuid, role_name text, role_slug text, role_ui_profile text, role_category text, role_org_level integer, perm_slug text)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
    SELECT r.id, r.name, r.slug,
           COALESCE(r.ui_profile, ''),
           COALESCE(r.category, ''),
           COALESCE(r.organization_level, 0),
           COALESCE(p.slug, '')
    FROM user_management.roles r
    LEFT JOIN user_management.role_permissions rp ON rp.role_id = r.id
    LEFT JOIN user_management.permissions p ON p.id = rp.permission_id
    WHERE r.id = p_role_id;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.find_user_auth_context(p_user_id uuid)
 RETURNS TABLE(user_id uuid, tenant_id uuid, email text, first_name text, last_name text, status text, primary_role_id uuid, role_id uuid, role_name text, role_slug text, role_ui_profile text, role_category text, role_org_level integer, perm_id uuid, perm_slug text, perm_category text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'user_management'
AS $function$
                SELECT
                    u.id              AS user_id,
                    u.tenant_id       AS tenant_id,
                    u.email           AS email,
                    u.first_name      AS first_name,
                    u.last_name       AS last_name,
                    u.status::text    AS status,
                    u.primary_role_id AS primary_role_id,
                    r.id              AS role_id,
                    r.name            AS role_name,
                    r.slug            AS role_slug,
                    r.ui_profile      AS role_ui_profile,
                    r.category        AS role_category,
                    r.organization_level AS role_org_level,
                    p.id              AS perm_id,
                    p.slug            AS perm_slug,
                    p.category        AS perm_category
                  FROM user_management.users u
                  LEFT JOIN user_management.user_roles ur ON ur.user_id = u.id
                  LEFT JOIN user_management.roles r ON r.id = ur.role_id
                  LEFT JOIN user_management.role_permissions rp ON rp.role_id = r.id
                  LEFT JOIN user_management.permissions p ON p.id = rp.permission_id
                 WHERE u.id = p_user_id
                   AND u.status = 'active';
            $function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth.cleanup_expired_passkey_sessions()
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM auth.passkey_sessions
    WHERE expires_at < CURRENT_TIMESTAMP;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth.lookup_session_by_refresh_token(p_token text)
 RETURNS TABLE(id uuid, user_id uuid, tenant_id uuid, refresh_token text, expires_at timestamp with time zone, created_at timestamp with time zone, updated_at timestamp with time zone)
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'auth'
AS $function$
    SELECT s.id, s.user_id, s.tenant_id, s.refresh_token,
           s.expires_at, s.created_at, s.updated_at
    FROM auth.sessions s
    WHERE s.refresh_token = p_token;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.list_role_permissions(p_role_id uuid)
 RETURNS SETOF user_management.permissions
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public'
AS $function$
    WITH RECURSIVE role_chain(role_id) AS (
        SELECT p_role_id
        UNION
        SELECT r.parent_role_id
        FROM   user_management.roles r
        JOIN   role_chain rc ON rc.role_id = r.id
        WHERE  r.parent_role_id IS NOT NULL
    )
    SELECT DISTINCT p.*
    FROM   user_management.role_permissions rp
    JOIN   user_management.permissions p ON p.id = rp.permission_id
    JOIN   role_chain rc ON rc.role_id = rp.role_id;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app.find_permission_by_slug(p_slug text)
 RETURNS user_management.permissions
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'public'
AS $function$
    SELECT *
    FROM user_management.permissions
    WHERE slug = p_slug
    LIMIT 1;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.revoke_expired_cross_tenant_access()
 RETURNS integer
 LANGUAGE plpgsql
AS $function$
DECLARE
    revoked_count INTEGER;
BEGIN
    UPDATE user_management.cross_tenant_access
    SET
        is_active = false,
        revoked_at = NOW(),
        updated_at = NOW()
    WHERE
        is_active = true
        AND expires_at IS NOT NULL
        AND expires_at < NOW();

    GET DIAGNOSTICS revoked_count = ROW_COUNT;
    RETURN revoked_count;
END;
$function$;
-- +goose StatementEnd

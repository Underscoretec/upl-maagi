-- +goose Up
-- +goose StatementBegin
-- Migration: Drop dead tables ahead of the identity merge (schema-rename track, step 6 prep).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (§ "Execution order" step 6 — "Drop the dead first").
--
-- The upcoming `auth` + `user_management` -> `identity` MERGE moves every table in
-- both schemas into one `identity` schema. Two problems must be cleared first:
--
--   1. COLLISION: `password_reset_tokens` exists in BOTH schemas, so the merge would
--      try to create `identity.password_reset_tokens` twice. The LIVE table is
--      `user_management.password_reset_tokens` (every code path — including the auth
--      module's own sqlc — targets it; auth/domain/password_reset_token.go
--      TableName() returns "user_management.password_reset_tokens"). The `auth`
--      copy is a DEAD duplicate (0 rows, 0 code references) -> drop it.
--
--   2. DEAD BACKUPS: three one-off backup tables left over from past data fixes,
--      with 0 code references and no inbound foreign keys -> drop them.
--
-- All four are owned by migration_role (DROP is owner-runnable, not superuser).
-- Done as its own PR so the merge PR stays a pure schema move.
DROP TABLE IF EXISTS auth.password_reset_tokens;
DROP TABLE IF EXISTS user_management.users_dedup_backup;
DROP TABLE IF EXISTS user_management.users_usertype_backup;
DROP TABLE IF EXISTS user_management.permissions_category_backup;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Structural rollback only: these were DEAD backup/duplicate tables, so their
-- (stale) contents are not restorable. Recreate the empty skeletons so a rollback
-- leaves the catalog in the pre-migration shape.
CREATE TABLE IF NOT EXISTS auth.password_reset_tokens (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    token_hash varchar(255) NOT NULL,
    created_at timestamptz,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    request_ip inet,
    request_user_agent text,
    is_used boolean
);
CREATE TABLE IF NOT EXISTS user_management.users_dedup_backup (
    id uuid,
    tenant_id uuid,
    email varchar(255),
    password_hash varchar(255),
    first_name varchar(255),
    last_name varchar(255),
    phone varchar(50),
    status varchar(50),
    last_login_at timestamptz,
    email_verified_at timestamptz,
    preferred_language varchar(10),
    metadata jsonb,
    version integer,
    created_at timestamptz,
    updated_at timestamptz,
    created_by uuid,
    updated_by uuid,
    primary_role_id uuid,
    department_id uuid,
    tenant_status varchar(50)
);
CREATE TABLE IF NOT EXISTS user_management.users_usertype_backup (
    id uuid,
    user_type varchar(50),
    backup_created_at timestamptz
);
CREATE TABLE IF NOT EXISTS user_management.permissions_category_backup (
    permission_slug varchar NOT NULL,
    old_category varchar
);
-- +goose StatementEnd

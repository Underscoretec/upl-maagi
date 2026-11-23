-- +goose Up
-- +goose StatementBegin
-- Migration: Rename schema `files` → `storage` (schema-rename track, step 1).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            ("files"→"storage": the storage-service domain name, room for future buckets/metadata).
--
-- `ALTER SCHEMA … RENAME` is a single catalog op: every contained object — the two tables
-- (files, tenant_storage_usage), the four ENUM types (storage_provider, file_type, file_category,
-- file_status), all indexes, RLS policies, and grants — follows by OID. No data copy, no re-grant,
-- no policy/index rewrite. Enum-typed columns (e.g. storage_provider files.storage_provider) become
-- storage.storage_provider automatically.
--
-- migration_role-runnable: migration_role OWNS the `files` schema (20260614231327), and RENAME needs
-- only owner + CREATE-on-database (both held) — not superuser.
--
-- Deploy note: `files` is low-reference, so NO transitional view is scaffolded (per the runbook's
-- low-ref guidance). The blue/green overlap window is seconds (pre-flight migrate → start green →
-- health → cutover); the old slot's few file writes in that window are the accepted trade for not
-- maintaining an updatable cross-schema view. Use a brief maintenance window if that is not acceptable.
--
-- The matching codemod (schema-qualified refs in sqlc queries, raw-SQL .go, sqlc.yaml enum overrides,
-- scripts) ships in the SAME PR so new code targets `storage.*`.
ALTER SCHEMA files RENAME TO storage;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'storage') THEN
        RAISE EXCEPTION 'schema rename failed: storage schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'files') THEN
        RAISE EXCEPTION 'schema rename incomplete: files schema still present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER SCHEMA storage RENAME TO files;
-- +goose StatementEnd

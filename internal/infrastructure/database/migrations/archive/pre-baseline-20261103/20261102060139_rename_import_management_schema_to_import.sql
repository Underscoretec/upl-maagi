-- +goose Up
-- +goose StatementBegin
-- Migration: Rename schema `import_management` → `import` (schema-rename track, step 2).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (drop the `_management` suffix; `import` is the import-domain schema).
--
-- `ALTER SCHEMA … RENAME` is a single catalog op: every contained object — the two tables
-- (import_jobs, import_skipped_rows), all indexes, the RLS policies, and the grants — follows by OID.
-- No data copy, no re-grant, no policy/index rewrite. `import_skipped_rows.job_id` → `import_jobs(id)`
-- is an intra-schema FK and stays intact. **`import_jobs` STAYS in `import`** (runbook decision): it is
-- domain import tracking, not River/generic background-job infra, so no move to a `jobs` schema and no
-- cross-schema FK.
--
-- `import` is a non-reserved keyword in PostgreSQL, so it is a legal unquoted schema identifier.
--
-- migration_role-runnable: migration_role OWNS the `import_management` schema, and RENAME needs only
-- owner + CREATE-on-database (both held) — not superuser.
--
-- Deploy note: `import_management` is low-reference, so NO transitional view is scaffolded (per the
-- runbook's low-ref guidance). Blue/green overlap is seconds (pre-flight migrate → start green →
-- health → cutover); use a brief maintenance window if the old slot's import writes in that window are
-- not acceptable. Per the deployment-cadence decision, prod cuts over once at the end for all renames.
--
-- The matching codemod (sqlc query, raw-SQL .go, domain TableName, scripts) ships in the SAME PR so new
-- code targets `import.*`. No `sqlc.yaml` edit needed — the import package has no enum db_type overrides.
ALTER SCHEMA import_management RENAME TO import;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'import') THEN
        RAISE EXCEPTION 'schema rename failed: import schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'import_management') THEN
        RAISE EXCEPTION 'schema rename incomplete: import_management schema still present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER SCHEMA import RENAME TO import_management;
-- +goose StatementEnd

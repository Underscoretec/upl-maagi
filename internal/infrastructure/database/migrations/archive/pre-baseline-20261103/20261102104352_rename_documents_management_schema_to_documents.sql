-- +goose Up
-- +goose StatementBegin
-- Migration: Rename schema `documents_management` → `documents` (schema-rename track, step 4).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/schema-rename-execution-runbook.md
--            (drop the `_management` suffix; `documents` is the documents-domain schema,
--            matching the internal/modules/documents module).
--
-- `ALTER SCHEMA … RENAME` is a single catalog op: all 7 tables (documents, templates,
-- template_versions, template_variables, document_sequences, brand_settings,
-- document_automation_settings), their indexes, RLS policies, grants, and the
-- update_updated_at_column() trigger function follow by OID. No data copy, no re-grant,
-- no policy/index rewrite. The trigger function body uses NEW/OLD only (no schema-
-- qualified table ref), so no body rewrite is needed. No enum types in this schema.
--
-- migration_role-runnable: migration_role OWNS the `documents_management` schema, and
-- RENAME needs only owner + CREATE-on-database (both held) — not superuser.
--
-- Deploy note: low-reference at the catalog level, so NO transitional view (per the
-- runbook low-ref guidance); prod cuts over once at the end for all renames.
--
-- The matching codemod (7 sqlc query files, hand-written repos/adapters, cross-module
-- raw SQL in rental/owner/financial/tenant, the sqlc.yaml comment, and scripts) ships
-- in the SAME PR so new code targets `documents.*`. sqlc regenerates the gen package
-- (DocumentsManagement* → Documents* type names).
ALTER SCHEMA documents_management RENAME TO documents;
-- +goose StatementEnd

-- +goose StatementBegin
-- Guard: fail loudly on a half-applied environment.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'documents') THEN
        RAISE EXCEPTION 'schema rename failed: documents schema not present';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'documents_management') THEN
        RAISE EXCEPTION 'schema rename incomplete: documents_management schema still present';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER SCHEMA documents RENAME TO documents_management;
-- +goose StatementEnd

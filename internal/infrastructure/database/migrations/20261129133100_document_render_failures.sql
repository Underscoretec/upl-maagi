-- Migration: documents that could not be rendered
-- Purpose: PDFs are now rendered by background jobs (render_document). A job
--   that fails its last attempt records the document here, so the agency's
--   admins see which documents have no PDF and can retry them. One row per
--   document (kind + entity + variant); a later successful render removes it. error_code
--   is a stable code the frontend translates; the technical detail stays in
--   the logs.
-- Date: 2026-11-29
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS documents.render_failures (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    kind        text NOT NULL,
    entity_id   uuid NOT NULL,
    variant     text NOT NULL DEFAULT '',
    label       text NOT NULL DEFAULT '',
    error_code  text NOT NULL,
    attempts    integer NOT NULL DEFAULT 0,
    failed_at   timestamptz NOT NULL DEFAULT now(),
    retried_at  timestamptz,
    CONSTRAINT uq_render_failures_document UNIQUE (tenant_id, kind, entity_id, variant)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_render_failures_tenant_failed_at
    ON documents.render_failures (tenant_id, failed_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE documents.render_failures ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE documents.render_failures FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON documents.render_failures;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON documents.render_failures
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON documents.render_failures TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON documents.render_failures TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS documents.render_failures;
-- +goose StatementEnd

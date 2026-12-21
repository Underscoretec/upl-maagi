-- Migration: the engine a template version renders with
-- Purpose: documents.template_versions.engine says how a version becomes a PDF:
--   'html' (Handlebars → HTML → Chromium or WeasyPrint, every template today) or
--   'typst' (a Typst template compiled by maagi-pdf-renderer, platform templates).
--   Existing versions are HTML.
-- Date: 2026-11-30
-- Additive with a default; migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE documents.template_versions
    ADD COLUMN IF NOT EXISTS engine text NOT NULL DEFAULT 'html';

ALTER TABLE documents.template_versions
    DROP CONSTRAINT IF EXISTS template_versions_engine_check;
ALTER TABLE documents.template_versions
    ADD CONSTRAINT template_versions_engine_check CHECK (engine IN ('html', 'typst'));

COMMENT ON COLUMN documents.template_versions.engine IS
    'How the version renders: html (Handlebars, HTML to PDF) or typst (compiled by maagi-pdf-renderer).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE documents.template_versions DROP CONSTRAINT IF EXISTS template_versions_engine_check;
ALTER TABLE documents.template_versions DROP COLUMN IF EXISTS engine;
-- +goose StatementEnd

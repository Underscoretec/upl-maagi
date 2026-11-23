-- +goose Up
-- Migration: Switch owner_statement_modern templates from A4 landscape → A4 portrait
-- Purpose: Owner statements were rendering landscape; the agency expects portrait.
-- Date: 2026-05-23
--
-- Affects: documents_management.templates rows whose name = 'owner_statement_modern'
-- (typically 2 rows: one system default + one tenant copy). Idempotent — the
-- REPLACE is a no-op if the substring has already been swapped.

UPDATE documents_management.templates
SET html_template = REPLACE(html_template, 'size: A4 landscape;', 'size: A4 portrait;'),
    updated_at = NOW()
WHERE name = 'owner_statement_modern'
  AND html_template LIKE '%size: A4 landscape;%';

-- +goose Down
UPDATE documents_management.templates
SET html_template = REPLACE(html_template, 'size: A4 portrait;', 'size: A4 landscape;'),
    updated_at = NOW()
WHERE name = 'owner_statement_modern'
  AND html_template LIKE '%size: A4 portrait;%';

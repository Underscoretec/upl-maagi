-- +goose Up
-- Migration: Add variant column to documents_management.templates
-- Purpose: Enables smart template selection by variant (e.g. default, stamped, modern)
--          so the document generation engine can pick the right layout automatically
--          based on workflow stage configuration.
-- Date: 2026-04-24

ALTER TABLE documents_management.templates
ADD COLUMN IF NOT EXISTS variant VARCHAR(50) NOT NULL DEFAULT 'default';

CREATE INDEX IF NOT EXISTS idx_templates_tenant_doctype_variant
ON documents_management.templates (tenant_id, document_type, variant);

COMMENT ON COLUMN documents_management.templates.variant IS 'Template variant for smart selection (default, stamped, modern)';

-- +goose Down
DROP INDEX IF EXISTS documents_management.idx_templates_tenant_doctype_variant;

ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS variant;

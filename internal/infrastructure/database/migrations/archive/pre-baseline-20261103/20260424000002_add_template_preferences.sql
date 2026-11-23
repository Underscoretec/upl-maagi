-- +goose Up
-- Migration: Add template_preferences column to document_automation_settings
-- Purpose: Allows per-tenant, per-document-type template pinning or smart
--          selection mode.  A value of "auto" means pick the best matching
--          template by variant; any UUID value pins to a specific template.
-- Date: 2026-04-24

ALTER TABLE documents_management.document_automation_settings
ADD COLUMN IF NOT EXISTS template_preferences JSONB NOT NULL DEFAULT '{}';

COMMENT ON COLUMN documents_management.document_automation_settings.template_preferences IS 'Per-document-type template preferences (e.g. {"receipt": "auto", "invoice": "<template-uuid>"})';

-- +goose Down
ALTER TABLE documents_management.document_automation_settings
DROP COLUMN IF EXISTS template_preferences;

-- Migration: the owner statement default and the tax statement stop sharing a document type.
-- Purpose:
--   * Owner account statements and owner tax statements were both generated as document type `statement`, so one
--     platform default served both: the seeded "Tax Statement - Default" (is_default) was the system default for
--     `statement`, and an agency without a template of its own got the tax statement for its owner statements, while
--     a tax statement picked up an agency's own owner statement template. The tax statement now has its own type,
--     `tax_statement`.
--   * The platform's "Tax Statement - Default" moves to `tax_statement`; the platform's "Default Owner Statement
--     Template" becomes the system default of `statement` when no other system default is left for it.
--   * Only the platform's templates (the system tenant or tenant_id NULL, is_system_template) are touched. An agency's
--     own templates keep their type and flags.
-- Fresh databases get the same from configs/reference/document_templates.json.
-- Date: 2026-12-22
-- migration_role-runnable (plain UPDATEs; the templates policy lets any session see the platform's rows).

-- +goose Up
-- +goose StatementBegin
UPDATE documents.templates
SET document_type = 'tax_statement', updated_at = now()
WHERE name = 'Tax Statement - Default'
  AND document_type = 'statement'
  AND is_system_template
  AND (tenant_id IS NULL OR tenant_id = '00000000-0000-0000-0000-000000000001');
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE documents.templates t
SET is_default = true, updated_at = now()
WHERE t.name = 'Default Owner Statement Template'
  AND t.document_type = 'statement'
  AND t.is_system_template
  AND t.is_active
  AND (t.tenant_id IS NULL OR t.tenant_id = '00000000-0000-0000-0000-000000000001')
  AND NOT EXISTS (
      SELECT 1 FROM documents.templates o
      WHERE o.document_type = 'statement'
        AND o.is_default AND o.is_active
        AND o.id <> t.id
        AND (o.tenant_id IS NULL OR o.tenant_id = '00000000-0000-0000-0000-000000000001'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE documents.templates
SET is_default = false, updated_at = now()
WHERE name = 'Default Owner Statement Template'
  AND document_type = 'statement'
  AND is_system_template
  AND (tenant_id IS NULL OR tenant_id = '00000000-0000-0000-0000-000000000001');
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE documents.templates
SET document_type = 'statement', updated_at = now()
WHERE name = 'Tax Statement - Default'
  AND document_type = 'tax_statement'
  AND is_system_template
  AND (tenant_id IS NULL OR tenant_id = '00000000-0000-0000-0000-000000000001');
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Add entity_context JSONB column to documents
-- Purpose: Store structured entity metadata (renter/owner code, property name, person name)
--          for document identification in the Document Hub without additional lookups.
-- Date: 2026-04-05

ALTER TABLE documents_management.documents
ADD COLUMN IF NOT EXISTS entity_context JSONB;

COMMENT ON COLUMN documents_management.documents.entity_context IS
    'Structured entity metadata: entity_type, entity_code, property_name, person_name, billing_month';

CREATE INDEX IF NOT EXISTS idx_documents_entity_context_type
ON documents_management.documents((entity_context->>'entity_type'))
WHERE entity_context IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_documents_entity_context_code
ON documents_management.documents((entity_context->>'entity_code'))
WHERE entity_context IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS documents_management.idx_documents_entity_context_code;
DROP INDEX IF EXISTS documents_management.idx_documents_entity_context_type;
ALTER TABLE documents_management.documents DROP COLUMN IF EXISTS entity_context;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Fix document_sequences unique constraint conflict
-- Purpose: The old 3-column unique constraint (tenant_id, document_type, year) conflicts with
--          the new entity-scoped sequences. When two different entities generate documents
--          in the same year, the old constraint rejects the second insert.
--          Drop the old constraint so the new 5-column index is the only uniqueness guard.
-- Date: 2026-04-05

-- The constraint was created as a UNIQUE CONSTRAINT (not just an index), so must use ALTER TABLE
ALTER TABLE documents_management.document_sequences
DROP CONSTRAINT IF EXISTS document_sequences_tenant_year_type_unique;

-- Also drop legacy indexes that are now redundant (covered by the 5-column unique index)
DROP INDEX IF EXISTS documents_management.idx_doc_seq_tenant_type_year;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Restore the old 3-column unique constraint (backward compatibility)
ALTER TABLE documents_management.document_sequences
ADD CONSTRAINT document_sequences_tenant_year_type_unique
UNIQUE (tenant_id, document_type, year);
-- +goose StatementEnd

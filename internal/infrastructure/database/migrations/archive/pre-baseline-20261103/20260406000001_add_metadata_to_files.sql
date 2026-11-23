-- +goose Up
-- +goose StatementBegin
-- Migration: Add metadata JSONB column to files table
-- Purpose: Store extensible metadata on file records (e.g., entity_context for
--          document hub display without needing to join to the documents table).
-- Date: 2026-04-06

ALTER TABLE files.files
ADD COLUMN IF NOT EXISTS metadata JSONB;

COMMENT ON COLUMN files.files.metadata IS
    'Extensible metadata (e.g., entity_context with property_name, person_name for document hub)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE files.files DROP COLUMN IF EXISTS metadata;
-- +goose StatementEnd

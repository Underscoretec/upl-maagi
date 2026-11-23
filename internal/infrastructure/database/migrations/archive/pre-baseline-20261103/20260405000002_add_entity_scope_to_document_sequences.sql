-- +goose Up
-- +goose StatementBegin
-- Migration: Add entity_code and period columns to document_sequences
-- Purpose: Scope sequence counters per entity (renter/owner) and billing period (MM-YYYY)
--          so each entity gets independent document numbering.
-- Date: 2026-04-05

ALTER TABLE documents_management.document_sequences
ADD COLUMN IF NOT EXISTS entity_code VARCHAR(20) NOT NULL DEFAULT '',
ADD COLUMN IF NOT EXISTS period VARCHAR(7) NOT NULL DEFAULT '';

-- Drop old unique index if it exists and create new one
-- The old index was on (tenant_id, document_type, year)
-- The new one adds entity_code and period for per-entity scoping
DROP INDEX IF EXISTS documents_management.idx_doc_seq_tenant_type_year;
CREATE UNIQUE INDEX IF NOT EXISTS idx_doc_seq_tenant_type_year_entity_period
ON documents_management.document_sequences(tenant_id, document_type, year, entity_code, period);

COMMENT ON COLUMN documents_management.document_sequences.entity_code IS
    'Entity code (e.g., R-JJ99Z for renter, P-WXG7A for owner). Empty for legacy global sequences.';
COMMENT ON COLUMN documents_management.document_sequences.period IS
    'Billing period in MM-YYYY format (e.g., 04-2026). Empty for non-periodic documents.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS documents_management.idx_doc_seq_tenant_type_year_entity_period;
ALTER TABLE documents_management.document_sequences
DROP COLUMN IF EXISTS period,
DROP COLUMN IF EXISTS entity_code;
-- +goose StatementEnd

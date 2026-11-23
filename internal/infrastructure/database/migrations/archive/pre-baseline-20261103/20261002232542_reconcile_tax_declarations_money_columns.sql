-- Migration: Reconcile tax.tax_declarations money/review columns
-- Purpose: 20250117000001_add_tax_declaration_money_columns.sql adds these columns but is
--   guarded by IF EXISTS(tax_declarations) and runs at ts 20250117 — BEFORE the table is
--   created (20250828120009_tax_tables.sql). So on every fresh-migrated database the guard
--   is false and the columns are never added. Verified missing on PRODUCTION 2026-10-02
--   (declared_amount / assessed_amount / amendment_of / document_url / validation_errors /
--   submitted_by / reviewed_by / reviewed_at absent; filing_reference/filing_deadline were
--   added by other migrations). This re-adds them unconditionally + idempotently now that
--   the table exists, fixing the live gap and letting the sqlc declaration repo compile.
-- Date: 2026-10-02

-- +goose Up
ALTER TABLE tax.tax_declarations
    ADD COLUMN IF NOT EXISTS declared_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    ADD COLUMN IF NOT EXISTS assessed_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    ADD COLUMN IF NOT EXISTS amendment_of UUID,
    ADD COLUMN IF NOT EXISTS document_url TEXT,
    ADD COLUMN IF NOT EXISTS validation_errors JSONB DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS submitted_by UUID,
    ADD COLUMN IF NOT EXISTS reviewed_by UUID,
    ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE tax.tax_declarations
    DROP COLUMN IF EXISTS declared_amount,
    DROP COLUMN IF EXISTS assessed_amount,
    DROP COLUMN IF EXISTS amendment_of,
    DROP COLUMN IF EXISTS document_url,
    DROP COLUMN IF EXISTS validation_errors,
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS reviewed_by,
    DROP COLUMN IF EXISTS reviewed_at;

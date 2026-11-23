-- Migration: Add composite and trigram indexes on financial.vendors
-- Purpose: Support the two most frequent vendor query patterns: (a) filter by
--          kind + status for the payables dashboard and expense vendor-picker,
--          (b) substring / fuzzy search on display_name for the autocomplete.
--          The trigram index requires pg_trgm which is idempotently created here.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- Enable trigram extension if not already present (idempotent)
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Composite index: (tenant_id, vendor_kind, status)
-- Covers: "show all active contractors for this tenant"
CREATE INDEX IF NOT EXISTS idx_vendors_tenant_kind_status
    ON financial.vendors(tenant_id, vendor_kind, status);

-- Trigram GIN index: fuzzy / substring search on display_name
-- Covers: autocomplete vendor-picker in expense entry form
CREATE INDEX IF NOT EXISTS idx_vendors_display_name_trgm
    ON financial.vendors USING GIN(display_name gin_trgm_ops);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS financial.idx_vendors_display_name_trgm;
DROP INDEX IF EXISTS financial.idx_vendors_tenant_kind_status;

-- Note: pg_trgm extension is not dropped — it may be used by other indexes.

-- +goose StatementEnd

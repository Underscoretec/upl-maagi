-- +goose Up
-- +goose StatementBegin
-- Migration: Add period/start_date/end_date/subcategory to financial.revenues.
-- Purpose: domain.Revenue (internal/modules/financial/domain/transaction.go) has
--          carried these four fields since it was written, but the table created
--          by 20250902002545_add_commissions_table.sql never had matching columns.
--          Every POST /revenue call 500s ("column ... does not exist") because
--          GORM includes untagged struct fields in the INSERT column list. Since
--          the write path has never succeeded, financial.revenues holds no rows
--          written through RevenueRepository.Create — nullable columns are the
--          safe, backward-compatible choice (no backfill required).
-- Date: 2026-09-07

ALTER TABLE financial.revenues
ADD COLUMN IF NOT EXISTS period TEXT,
ADD COLUMN IF NOT EXISTS start_date TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS end_date TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS subcategory VARCHAR(50);

COMMENT ON COLUMN financial.revenues.period IS 'Reporting period label set by the domain layer, e.g. YYYY-MM, YYYY-QQ, YYYY.';
COMMENT ON COLUMN financial.revenues.start_date IS 'Start of the revenue recognition period (domain.Revenue.StartDate).';
COMMENT ON COLUMN financial.revenues.end_date IS 'End of the revenue recognition period (domain.Revenue.EndDate).';
COMMENT ON COLUMN financial.revenues.subcategory IS 'Optional finer-grained categorization below category (domain.Revenue.Subcategory).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE financial.revenues
DROP COLUMN IF EXISTS period,
DROP COLUMN IF EXISTS start_date,
DROP COLUMN IF EXISTS end_date,
DROP COLUMN IF EXISTS subcategory;
-- +goose StatementEnd

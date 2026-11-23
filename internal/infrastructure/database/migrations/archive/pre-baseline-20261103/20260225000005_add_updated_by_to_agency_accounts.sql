-- Migration: Add updated_by column to agency_accounts
-- Purpose: The Entity base struct requires updated_by UUID NOT NULL, but the original
--          migration omitted this column, causing GORM inserts to fail.
-- Date: 2026-02-25

-- +goose Up

ALTER TABLE financial.agency_accounts
ADD COLUMN IF NOT EXISTS updated_by UUID;

-- +goose Down

ALTER TABLE financial.agency_accounts
DROP COLUMN IF EXISTS updated_by;

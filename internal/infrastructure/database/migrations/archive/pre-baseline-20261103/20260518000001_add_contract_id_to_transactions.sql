-- +goose Up
-- Migration: Add contract_id column to financial.transactions
-- Purpose: GORM model has ContractID field but column was missing from live DB,
--          causing Postgres error 42703 on every INSERT. Unblocks KCRA disbursement import.
-- Date: 2026-05-18

ALTER TABLE financial.transactions ADD COLUMN IF NOT EXISTS contract_id UUID;
CREATE INDEX IF NOT EXISTS idx_transactions_contract_id
    ON financial.transactions(contract_id) WHERE contract_id IS NOT NULL;

COMMENT ON COLUMN financial.transactions.contract_id IS 'Optional reference to a related contract (e.g. lease agreement or sales contract). NULL when not applicable.';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_transactions_contract_id;
ALTER TABLE financial.transactions DROP COLUMN IF EXISTS contract_id;

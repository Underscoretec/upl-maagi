-- Migration: Reconcile tax.tax_installments jsonb Money columns
-- Purpose: The TaxInstallment domain stores Amount/PaidAmount/PenaltyAmount as jsonb
--   (gorm:"type:jsonb") and 20260118200000 deliberately made the old split *_amount columns
--   nullable "since we're using JSONB columns instead" — but NO migration ever ADDED the
--   jsonb amount/paid_amount/penalty_amount columns (the domain relied on GORM AutoMigrate,
--   which does not run on fresh/prod DBs). Verified on PRODUCTION 2026-10-03: the jsonb
--   columns are absent (only split *_amount bigint columns exist) and tax_installments is
--   empty (0 rows, checked as a Bypass-RLS superuser) — so GORM Create has been failing
--   ("column amount does not exist") and no rows need backfilling. This adds the columns
--   unconditionally + idempotently, fixing the live gap and letting the sqlc installment
--   repo read/write jsonb Money. The deprecated split columns are left in place (nullable,
--   unused by the domain).
-- Date: 2026-10-03

-- +goose Up
ALTER TABLE tax.tax_installments
    ADD COLUMN IF NOT EXISTS amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    ADD COLUMN IF NOT EXISTS paid_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
    ADD COLUMN IF NOT EXISTS penalty_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';

-- +goose Down
ALTER TABLE tax.tax_installments
    DROP COLUMN IF EXISTS amount,
    DROP COLUMN IF EXISTS paid_amount,
    DROP COLUMN IF EXISTS penalty_amount;

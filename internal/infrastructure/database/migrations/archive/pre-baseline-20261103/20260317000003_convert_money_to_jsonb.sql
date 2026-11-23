-- Migration: Convert Money columns from BIGINT+VARCHAR pairs to JSONB
-- Purpose: Align owner financial tables with the JSONB Money pattern used in rental module.
--          domain.Money implements Scan/Value for JSONB, which conflicts with GORM's
--          embedded struct handling. Using type:jsonb resolves this.
--          Also renames tenant_name → renter_name for clarity (avoids confusion
--          with multi-tenancy tenant_id).
-- Note: Migration 20251021000004 renamed the BIGINT columns to have _amount suffix
--       (e.g., gross_rental_income → gross_rental_income_amount), so we reference those names.
-- Date: 2026-03-17

-- +goose Up
-- +goose StatementBegin

-- ========================================
-- 1. owner_statements — 7 Money fields
-- ========================================

-- gross_rental_income
ALTER TABLE owner.owner_statements
    ADD COLUMN gross_rental_income_jsonb JSONB;
UPDATE owner.owner_statements
    SET gross_rental_income_jsonb = jsonb_build_object('amount', COALESCE(gross_rental_income_amount, 0), 'currency', COALESCE(gross_rental_income_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN gross_rental_income_amount,
    DROP COLUMN gross_rental_income_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN gross_rental_income_jsonb TO gross_rental_income;
ALTER TABLE owner.owner_statements
    ALTER COLUMN gross_rental_income SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- total_expenses
ALTER TABLE owner.owner_statements
    ADD COLUMN total_expenses_jsonb JSONB;
UPDATE owner.owner_statements
    SET total_expenses_jsonb = jsonb_build_object('amount', COALESCE(total_expenses_amount, 0), 'currency', COALESCE(total_expenses_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN total_expenses_amount,
    DROP COLUMN total_expenses_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN total_expenses_jsonb TO total_expenses;
ALTER TABLE owner.owner_statements
    ALTER COLUMN total_expenses SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- agency_commission
ALTER TABLE owner.owner_statements
    ADD COLUMN agency_commission_jsonb JSONB;
UPDATE owner.owner_statements
    SET agency_commission_jsonb = jsonb_build_object('amount', COALESCE(agency_commission_amount, 0), 'currency', COALESCE(agency_commission_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN agency_commission_amount,
    DROP COLUMN agency_commission_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN agency_commission_jsonb TO agency_commission;
ALTER TABLE owner.owner_statements
    ALTER COLUMN agency_commission SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- net_amount
ALTER TABLE owner.owner_statements
    ADD COLUMN net_amount_jsonb JSONB;
UPDATE owner.owner_statements
    SET net_amount_jsonb = jsonb_build_object('amount', COALESCE(net_amount_amount, 0), 'currency', COALESCE(net_amount_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN net_amount_amount,
    DROP COLUMN net_amount_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN net_amount_jsonb TO net_amount;
ALTER TABLE owner.owner_statements
    ALTER COLUMN net_amount SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- tax_withheld
ALTER TABLE owner.owner_statements
    ADD COLUMN tax_withheld_jsonb JSONB;
UPDATE owner.owner_statements
    SET tax_withheld_jsonb = jsonb_build_object('amount', COALESCE(tax_withheld_amount, 0), 'currency', COALESCE(tax_withheld_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN tax_withheld_amount,
    DROP COLUMN tax_withheld_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN tax_withheld_jsonb TO tax_withheld;
ALTER TABLE owner.owner_statements
    ALTER COLUMN tax_withheld SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- amount_due
ALTER TABLE owner.owner_statements
    ADD COLUMN amount_due_jsonb JSONB;
UPDATE owner.owner_statements
    SET amount_due_jsonb = jsonb_build_object('amount', COALESCE(amount_due_amount, 0), 'currency', COALESCE(amount_due_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN amount_due_amount,
    DROP COLUMN amount_due_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN amount_due_jsonb TO amount_due;
ALTER TABLE owner.owner_statements
    ALTER COLUMN amount_due SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- tax_amount
ALTER TABLE owner.owner_statements
    ADD COLUMN tax_amount_jsonb JSONB;
UPDATE owner.owner_statements
    SET tax_amount_jsonb = jsonb_build_object('amount', COALESCE(tax_amount_amount, 0), 'currency', COALESCE(tax_amount_currency, 'XOF'));
ALTER TABLE owner.owner_statements
    DROP COLUMN tax_amount_amount,
    DROP COLUMN tax_amount_currency;
ALTER TABLE owner.owner_statements
    RENAME COLUMN tax_amount_jsonb TO tax_amount;
ALTER TABLE owner.owner_statements
    ALTER COLUMN tax_amount SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- ========================================
-- 2. owner_rental_incomes — 4 Money fields + rename tenant_name
-- ========================================

-- monthly_rent
ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN monthly_rent_jsonb JSONB;
UPDATE owner.owner_rental_incomes
    SET monthly_rent_jsonb = jsonb_build_object('amount', COALESCE(monthly_rent_amount, 0), 'currency', COALESCE(monthly_rent_currency, 'XOF'));
ALTER TABLE owner.owner_rental_incomes
    DROP COLUMN monthly_rent_amount,
    DROP COLUMN monthly_rent_currency;
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN monthly_rent_jsonb TO monthly_rent;

-- rent_received
ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN rent_received_jsonb JSONB;
UPDATE owner.owner_rental_incomes
    SET rent_received_jsonb = jsonb_build_object('amount', COALESCE(rent_received_amount, 0), 'currency', COALESCE(rent_received_currency, 'XOF'));
ALTER TABLE owner.owner_rental_incomes
    DROP COLUMN rent_received_amount,
    DROP COLUMN rent_received_currency;
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN rent_received_jsonb TO rent_received;

-- outstanding_amount
ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN outstanding_amount_jsonb JSONB;
UPDATE owner.owner_rental_incomes
    SET outstanding_amount_jsonb = jsonb_build_object('amount', COALESCE(outstanding_amount_amount, 0), 'currency', COALESCE(outstanding_amount_currency, 'XOF'));
ALTER TABLE owner.owner_rental_incomes
    DROP COLUMN outstanding_amount_amount,
    DROP COLUMN outstanding_amount_currency;
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN outstanding_amount_jsonb TO outstanding_amount;

-- commission_amount
ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN commission_amount_jsonb JSONB;
UPDATE owner.owner_rental_incomes
    SET commission_amount_jsonb = jsonb_build_object('amount', COALESCE(commission_amount_amount, 0), 'currency', COALESCE(commission_amount_currency, 'XOF'));
ALTER TABLE owner.owner_rental_incomes
    DROP COLUMN commission_amount_amount,
    DROP COLUMN commission_amount_currency;
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN commission_amount_jsonb TO commission_amount;

-- Rename tenant_name → renter_name
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN tenant_name TO renter_name;

-- Fix tenant ID column naming: tenant_id was the renter's user ID,
-- tenant_id_system was the multi-tenancy tenant. Rename so Entity.TenantID
-- maps correctly to tenant_id (multi-tenancy) and the renter field is renter_id.
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN tenant_id TO renter_id;
ALTER TABLE owner.owner_rental_incomes
    RENAME COLUMN tenant_id_system TO tenant_id;

-- ========================================
-- 3. owner_adjustments — 1 Money field
-- ========================================

ALTER TABLE owner.owner_adjustments
    ADD COLUMN amount_jsonb JSONB;
UPDATE owner.owner_adjustments
    SET amount_jsonb = jsonb_build_object('amount', COALESCE(amount_amount, 0), 'currency', COALESCE(amount_currency, 'XOF'));
ALTER TABLE owner.owner_adjustments
    DROP COLUMN amount_amount,
    DROP COLUMN amount_currency;
ALTER TABLE owner.owner_adjustments
    RENAME COLUMN amount_jsonb TO amount;

-- ========================================
-- 4. owner_expenses — 1 Money field
-- ========================================

-- Note: owner_expenses.amount was originally DECIMAL(15,2), renamed to amount_amount by migration 4.
-- Cast to BIGINT to match domain.Money.Amount (int64).
ALTER TABLE owner.owner_expenses
    ADD COLUMN IF NOT EXISTS amount_jsonb JSONB;
UPDATE owner.owner_expenses
    SET amount_jsonb = jsonb_build_object('amount', COALESCE(amount_amount::BIGINT, 0), 'currency', COALESCE(currency, 'XOF'));
ALTER TABLE owner.owner_expenses
    DROP COLUMN IF EXISTS amount_amount,
    DROP COLUMN IF EXISTS currency;
ALTER TABLE owner.owner_expenses
    RENAME COLUMN amount_jsonb TO amount;

-- ========================================
-- 5. payment_schedules — 2 Money fields
-- ========================================

-- minimum_amount
ALTER TABLE owner.payment_schedules
    ADD COLUMN minimum_amount_jsonb JSONB;
UPDATE owner.payment_schedules
    SET minimum_amount_jsonb = jsonb_build_object('amount', COALESCE(minimum_amount_amount, 0), 'currency', COALESCE(minimum_amount_currency, 'XOF'));
ALTER TABLE owner.payment_schedules
    DROP COLUMN minimum_amount_amount,
    DROP COLUMN minimum_amount_currency;
ALTER TABLE owner.payment_schedules
    RENAME COLUMN minimum_amount_jsonb TO minimum_amount;
ALTER TABLE owner.payment_schedules
    ALTER COLUMN minimum_amount SET DEFAULT '{"amount":1000,"currency":"XOF"}'::jsonb;

-- hold_threshold
ALTER TABLE owner.payment_schedules
    ADD COLUMN hold_threshold_jsonb JSONB;
UPDATE owner.payment_schedules
    SET hold_threshold_jsonb = jsonb_build_object('amount', COALESCE(hold_threshold_amount, 0), 'currency', COALESCE(hold_threshold_currency, 'XOF'));
ALTER TABLE owner.payment_schedules
    DROP COLUMN hold_threshold_amount,
    DROP COLUMN hold_threshold_currency;
ALTER TABLE owner.payment_schedules
    RENAME COLUMN hold_threshold_jsonb TO hold_threshold;
ALTER TABLE owner.payment_schedules
    ALTER COLUMN hold_threshold SET DEFAULT '{"amount":0,"currency":"XOF"}'::jsonb;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverse: payment_schedules
ALTER TABLE owner.payment_schedules
    ADD COLUMN hold_threshold_amount BIGINT DEFAULT 0,
    ADD COLUMN hold_threshold_currency VARCHAR(3) DEFAULT 'XOF';
UPDATE owner.payment_schedules
    SET hold_threshold_amount = (hold_threshold->>'amount')::BIGINT,
        hold_threshold_currency = hold_threshold->>'currency'
    WHERE hold_threshold IS NOT NULL;
ALTER TABLE owner.payment_schedules DROP COLUMN hold_threshold;
ALTER TABLE owner.payment_schedules RENAME COLUMN hold_threshold_amount TO hold_threshold_amount;

ALTER TABLE owner.payment_schedules
    ADD COLUMN minimum_amount_amount BIGINT DEFAULT 1000,
    ADD COLUMN minimum_amount_currency VARCHAR(3) DEFAULT 'XOF';
UPDATE owner.payment_schedules
    SET minimum_amount_amount = (minimum_amount->>'amount')::BIGINT,
        minimum_amount_currency = minimum_amount->>'currency'
    WHERE minimum_amount IS NOT NULL;
ALTER TABLE owner.payment_schedules DROP COLUMN minimum_amount;

-- Reverse: owner_expenses
ALTER TABLE owner.owner_expenses
    ADD COLUMN amount_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_expenses
    SET amount_amount = (amount->>'amount')::BIGINT,
        currency = amount->>'currency'
    WHERE amount IS NOT NULL;
ALTER TABLE owner.owner_expenses DROP COLUMN amount;

-- Reverse: owner_adjustments
ALTER TABLE owner.owner_adjustments
    ADD COLUMN amount_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_adjustments
    SET amount_amount = (amount->>'amount')::BIGINT,
        amount_currency = amount->>'currency'
    WHERE amount IS NOT NULL;
ALTER TABLE owner.owner_adjustments DROP COLUMN amount;

-- Reverse: owner_rental_incomes
ALTER TABLE owner.owner_rental_incomes RENAME COLUMN tenant_id TO tenant_id_system;
ALTER TABLE owner.owner_rental_incomes RENAME COLUMN renter_id TO tenant_id;
ALTER TABLE owner.owner_rental_incomes RENAME COLUMN renter_name TO tenant_name;

ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN commission_amount_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN commission_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_rental_incomes
    SET commission_amount_amount = (commission_amount->>'amount')::BIGINT,
        commission_amount_currency = commission_amount->>'currency'
    WHERE commission_amount IS NOT NULL;
ALTER TABLE owner.owner_rental_incomes DROP COLUMN commission_amount;

ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN outstanding_amount_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN outstanding_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_rental_incomes
    SET outstanding_amount_amount = (outstanding_amount->>'amount')::BIGINT,
        outstanding_amount_currency = outstanding_amount->>'currency'
    WHERE outstanding_amount IS NOT NULL;
ALTER TABLE owner.owner_rental_incomes DROP COLUMN outstanding_amount;

ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN rent_received_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN rent_received_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_rental_incomes
    SET rent_received_amount = (rent_received->>'amount')::BIGINT,
        rent_received_currency = rent_received->>'currency'
    WHERE rent_received IS NOT NULL;
ALTER TABLE owner.owner_rental_incomes DROP COLUMN rent_received;

ALTER TABLE owner.owner_rental_incomes
    ADD COLUMN monthly_rent_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN monthly_rent_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_rental_incomes
    SET monthly_rent_amount = (monthly_rent->>'amount')::BIGINT,
        monthly_rent_currency = monthly_rent->>'currency'
    WHERE monthly_rent IS NOT NULL;
ALTER TABLE owner.owner_rental_incomes DROP COLUMN monthly_rent;

-- Reverse: owner_statements (all 7 fields)
-- tax_amount
ALTER TABLE owner.owner_statements ADD COLUMN tax_amount_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN tax_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET tax_amount_amount = (tax_amount->>'amount')::BIGINT, tax_amount_currency = tax_amount->>'currency' WHERE tax_amount IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN tax_amount;

-- amount_due
ALTER TABLE owner.owner_statements ADD COLUMN amount_due_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN amount_due_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET amount_due_amount = (amount_due->>'amount')::BIGINT, amount_due_currency = amount_due->>'currency' WHERE amount_due IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN amount_due;

-- tax_withheld
ALTER TABLE owner.owner_statements ADD COLUMN tax_withheld_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN tax_withheld_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET tax_withheld_amount = (tax_withheld->>'amount')::BIGINT, tax_withheld_currency = tax_withheld->>'currency' WHERE tax_withheld IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN tax_withheld;

-- net_amount
ALTER TABLE owner.owner_statements ADD COLUMN net_amount_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN net_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET net_amount_amount = (net_amount->>'amount')::BIGINT, net_amount_currency = net_amount->>'currency' WHERE net_amount IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN net_amount;

-- agency_commission
ALTER TABLE owner.owner_statements ADD COLUMN agency_commission_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN agency_commission_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET agency_commission_amount = (agency_commission->>'amount')::BIGINT, agency_commission_currency = agency_commission->>'currency' WHERE agency_commission IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN agency_commission;

-- total_expenses
ALTER TABLE owner.owner_statements ADD COLUMN total_expenses_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN total_expenses_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET total_expenses_amount = (total_expenses->>'amount')::BIGINT, total_expenses_currency = total_expenses->>'currency' WHERE total_expenses IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN total_expenses;

-- gross_rental_income
ALTER TABLE owner.owner_statements ADD COLUMN gross_rental_income_amount BIGINT NOT NULL DEFAULT 0, ADD COLUMN gross_rental_income_currency VARCHAR(3) NOT NULL DEFAULT 'XOF';
UPDATE owner.owner_statements SET gross_rental_income_amount = (gross_rental_income->>'amount')::BIGINT, gross_rental_income_currency = gross_rental_income->>'currency' WHERE gross_rental_income IS NOT NULL;
ALTER TABLE owner.owner_statements DROP COLUMN gross_rental_income;

-- +goose StatementEnd

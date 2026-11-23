-- Migration: Fix owner money column names to match GORM embedded struct pattern
-- Purpose: Rename amount columns to include _amount suffix for GORM compatibility
-- Date: 2025-10-21

-- +goose Up
ALTER TABLE owner.owner_statements
  RENAME COLUMN gross_rental_income TO gross_rental_income_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN total_expenses TO total_expenses_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN agency_commission TO agency_commission_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN net_amount TO net_amount_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN tax_withheld TO tax_withheld_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN amount_due TO amount_due_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN tax_amount TO tax_amount_amount;

-- Owner Rental Incomes
ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN monthly_rent TO monthly_rent_amount;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN rent_received TO rent_received_amount;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN outstanding_amount TO outstanding_amount_amount;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN commission_amount TO commission_amount_amount;

-- Owner Expenses
ALTER TABLE owner.owner_expenses
  RENAME COLUMN amount TO amount_amount;

-- Owner Adjustments
ALTER TABLE owner.owner_adjustments
  RENAME COLUMN amount TO amount_amount;

-- Payment Schedules
ALTER TABLE owner.payment_schedules
  RENAME COLUMN minimum_amount TO minimum_amount_amount;

ALTER TABLE owner.payment_schedules
  RENAME COLUMN hold_threshold TO hold_threshold_amount;

-- +goose Down
ALTER TABLE owner.owner_statements
  RENAME COLUMN gross_rental_income_amount TO gross_rental_income;

ALTER TABLE owner.owner_statements
  RENAME COLUMN total_expenses_amount TO total_expenses;

ALTER TABLE owner.owner_statements
  RENAME COLUMN agency_commission_amount TO agency_commission;

ALTER TABLE owner.owner_statements
  RENAME COLUMN net_amount_amount TO net_amount;

ALTER TABLE owner.owner_statements
  RENAME COLUMN tax_withheld_amount TO tax_withheld;

ALTER TABLE owner.owner_statements
  RENAME COLUMN amount_due_amount TO amount_due;

ALTER TABLE owner.owner_statements
  RENAME COLUMN tax_amount_amount TO tax_amount;

-- Owner Rental Incomes
ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN monthly_rent_amount TO monthly_rent;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN rent_received_amount TO rent_received;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN outstanding_amount_amount TO outstanding_amount;

ALTER TABLE owner.owner_rental_incomes
  RENAME COLUMN commission_amount_amount TO commission_amount;

-- Owner Expenses
ALTER TABLE owner.owner_expenses
  RENAME COLUMN amount_amount TO amount;

-- Owner Adjustments
ALTER TABLE owner.owner_adjustments
  RENAME COLUMN amount_amount TO amount;

-- Payment Schedules
ALTER TABLE owner.payment_schedules
  RENAME COLUMN minimum_amount_amount TO minimum_amount;

ALTER TABLE owner.payment_schedules
  RENAME COLUMN hold_threshold_amount TO hold_threshold;

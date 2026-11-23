-- Migration: Convert tax.tax_installments date columns to TIMESTAMPTZ
-- Purpose: MAAGI stores every instant in UTC and presents it in the user's timezone
--   (docs/api/API_GUIDELINES.md §Dates & Timezones). The TaxInstallment domain already carries
--   DueDate as time.Time and PaymentDate as *time.Time; the bare `date` columns truncated the
--   time component. Converting to TIMESTAMPTZ aligns the table with the sqlc installment repo
--   and the rest of the schema (same step applied to tax_declarations). date → timestamptz
--   casts at midnight in the session timezone, which is UTC in every environment (TZ=UTC).
-- Date: 2026-10-03

-- +goose Up
ALTER TABLE tax.tax_installments
    ALTER COLUMN due_date           TYPE TIMESTAMPTZ USING due_date::timestamptz,
    ALTER COLUMN payment_date       TYPE TIMESTAMPTZ USING payment_date::timestamptz,
    ALTER COLUMN last_reminder_date TYPE TIMESTAMPTZ USING last_reminder_date::timestamptz;

-- +goose Down
ALTER TABLE tax.tax_installments
    ALTER COLUMN due_date           TYPE DATE USING due_date::date,
    ALTER COLUMN payment_date       TYPE DATE USING payment_date::date,
    ALTER COLUMN last_reminder_date TYPE DATE USING last_reminder_date::date;

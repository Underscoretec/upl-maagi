-- Migration: Convert tax.tax_accounts + tax.property_assessments date columns to TIMESTAMPTZ
-- Purpose: MAAGI stores every instant in UTC and presents it in the user's timezone
--   (docs/api/API_GUIDELINES.md §Dates & Timezones). The TaxAccount / PropertyTaxAssessment
--   domains carry these as time.Time / *time.Time; the bare `date` columns truncated the time
--   component. Converting to TIMESTAMPTZ aligns the tables with the sqlc consolidated-tax repo
--   (same step already applied to tax_declarations / tax_installments / tax_notices). date →
--   timestamptz casts at midnight in the session timezone, which is UTC in every env (TZ=UTC).
-- Date: 2026-10-03

-- +goose Up
ALTER TABLE tax.tax_accounts
    ALTER COLUMN tax_period_start     TYPE TIMESTAMPTZ USING tax_period_start::timestamptz,
    ALTER COLUMN tax_period_end       TYPE TIMESTAMPTZ USING tax_period_end::timestamptz,
    ALTER COLUMN last_assessment_date TYPE TIMESTAMPTZ USING last_assessment_date::timestamptz,
    ALTER COLUMN next_payment_due     TYPE TIMESTAMPTZ USING next_payment_due::timestamptz,
    ALTER COLUMN last_audit_date      TYPE TIMESTAMPTZ USING last_audit_date::timestamptz;

ALTER TABLE tax.property_assessments
    ALTER COLUMN assessment_date TYPE TIMESTAMPTZ USING assessment_date::timestamptz,
    ALTER COLUMN issued_date     TYPE TIMESTAMPTZ USING issued_date::timestamptz,
    ALTER COLUMN due_date        TYPE TIMESTAMPTZ USING due_date::timestamptz,
    ALTER COLUMN delinquent_date TYPE TIMESTAMPTZ USING delinquent_date::timestamptz,
    ALTER COLUMN appeal_date     TYPE TIMESTAMPTZ USING appeal_date::timestamptz;

-- +goose Down
ALTER TABLE tax.tax_accounts
    ALTER COLUMN tax_period_start     TYPE DATE USING tax_period_start::date,
    ALTER COLUMN tax_period_end       TYPE DATE USING tax_period_end::date,
    ALTER COLUMN last_assessment_date TYPE DATE USING last_assessment_date::date,
    ALTER COLUMN next_payment_due     TYPE DATE USING next_payment_due::date,
    ALTER COLUMN last_audit_date      TYPE DATE USING last_audit_date::date;

ALTER TABLE tax.property_assessments
    ALTER COLUMN assessment_date TYPE DATE USING assessment_date::date,
    ALTER COLUMN issued_date     TYPE DATE USING issued_date::date,
    ALTER COLUMN due_date        TYPE DATE USING due_date::date,
    ALTER COLUMN delinquent_date TYPE DATE USING delinquent_date::date,
    ALTER COLUMN appeal_date     TYPE DATE USING appeal_date::date;

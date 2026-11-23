-- Migration: Convert tax.tax_legal_proceedings date columns to TIMESTAMPTZ
-- Purpose: MAAGI stores every instant in UTC and presents it in the user's timezone
--   (docs/api/API_GUIDELINES.md §Dates & Timezones). The reshaped TaxLegalProceeding domain carries
--   these as time.Time / *time.Time; the bare `date` columns truncated the time component. Same
--   per-slice UTC step applied to the other tax tables. date → timestamptz casts at midnight in the
--   session timezone, which is UTC in every environment (TZ=UTC). (tax_legal_proceedings is empty
--   on prod, so this is a no-data type change.)
-- Date: 2026-10-03

-- +goose Up
ALTER TABLE tax.tax_legal_proceedings
    ALTER COLUMN filing_date      TYPE TIMESTAMPTZ USING filing_date::timestamptz,
    ALTER COLUMN hearing_date     TYPE TIMESTAMPTZ USING hearing_date::timestamptz,
    ALTER COLUMN decision_date    TYPE TIMESTAMPTZ USING decision_date::timestamptz,
    ALTER COLUMN appeal_deadline  TYPE TIMESTAMPTZ USING appeal_deadline::timestamptz;

-- +goose Down
ALTER TABLE tax.tax_legal_proceedings
    ALTER COLUMN filing_date      TYPE DATE USING filing_date::date,
    ALTER COLUMN hearing_date     TYPE DATE USING hearing_date::date,
    ALTER COLUMN decision_date    TYPE DATE USING decision_date::date,
    ALTER COLUMN appeal_deadline  TYPE DATE USING appeal_deadline::date;

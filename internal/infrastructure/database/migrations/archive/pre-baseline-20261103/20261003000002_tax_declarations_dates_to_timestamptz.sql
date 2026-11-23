-- Migration: Convert tax.tax_declarations date columns to TIMESTAMPTZ
-- Purpose: MAAGI stores every instant in UTC and presents it in the user's timezone
--   (docs/api/API_GUIDELINES.md §Dates & Timezones). The declaration domain already carries
--   these as time.Time / *time.Time; the bare `date` columns truncated the time component and
--   left the timezone ambiguous. Converting to TIMESTAMPTZ (the sqlc/pgx repo then round-trips
--   time.Time directly) aligns the table with reviewed_at (added TIMESTAMPTZ in the preceding
--   reconciliation migration) and the rest of the schema. date → timestamptz casts at midnight
--   in the session timezone, which is UTC in every environment (TZ=UTC).
-- Date: 2026-10-03

-- +goose Up
ALTER TABLE tax.tax_declarations
    ALTER COLUMN period_start    TYPE TIMESTAMPTZ USING period_start::timestamptz,
    ALTER COLUMN period_end      TYPE TIMESTAMPTZ USING period_end::timestamptz,
    ALTER COLUMN filing_date     TYPE TIMESTAMPTZ USING filing_date::timestamptz,
    ALTER COLUMN filing_deadline TYPE TIMESTAMPTZ USING filing_deadline::timestamptz,
    ALTER COLUMN submission_date TYPE TIMESTAMPTZ USING submission_date::timestamptz,
    ALTER COLUMN acceptance_date TYPE TIMESTAMPTZ USING acceptance_date::timestamptz,
    ALTER COLUMN validation_date TYPE TIMESTAMPTZ USING validation_date::timestamptz;

-- +goose Down
ALTER TABLE tax.tax_declarations
    ALTER COLUMN period_start    TYPE DATE USING period_start::date,
    ALTER COLUMN period_end      TYPE DATE USING period_end::date,
    ALTER COLUMN filing_date     TYPE DATE USING filing_date::date,
    ALTER COLUMN filing_deadline TYPE DATE USING filing_deadline::date,
    ALTER COLUMN submission_date TYPE DATE USING submission_date::date,
    ALTER COLUMN acceptance_date TYPE DATE USING acceptance_date::date,
    ALTER COLUMN validation_date TYPE DATE USING validation_date::date;

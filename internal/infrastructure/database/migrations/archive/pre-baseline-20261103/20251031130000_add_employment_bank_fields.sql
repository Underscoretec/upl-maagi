-- +goose Up
-- +goose StatementBegin
-- Add missing employment and banking information fields to renter_profiles
-- Purpose: Support comprehensive employment and banking data persistence

-- Add employment information fields
ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS job_title VARCHAR(255);

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS employer_address VARCHAR(500);

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS employment_start_date DATE;

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS years_employed INTEGER DEFAULT 0;

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS is_current_job BOOLEAN DEFAULT true;

-- Add bank information fields
ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS bank_name VARCHAR(255);

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS account_type VARCHAR(50);

ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS account_exists BOOLEAN DEFAULT false;

-- Add descriptive comments
COMMENT ON COLUMN rental.renter_profiles.job_title IS 'Job title/position at employer';
COMMENT ON COLUMN rental.renter_profiles.employer_address IS 'Employer physical address';
COMMENT ON COLUMN rental.renter_profiles.employment_start_date IS 'Date employment started at current employer';
COMMENT ON COLUMN rental.renter_profiles.years_employed IS 'Number of years employed at current position';
COMMENT ON COLUMN rental.renter_profiles.is_current_job IS 'Whether this is the current employment';
COMMENT ON COLUMN rental.renter_profiles.bank_name IS 'Name of banking institution';
COMMENT ON COLUMN rental.renter_profiles.account_type IS 'Type of bank account (checking, savings)';
COMMENT ON COLUMN rental.renter_profiles.account_exists IS 'Whether renter has verified bank account';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove added columns
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS account_exists;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS account_type;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS bank_name;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS is_current_job;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS years_employed;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS employment_start_date;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS employer_address;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS job_title;

-- +goose StatementEnd

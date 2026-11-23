-- +goose Up
-- +goose StatementBegin
-- Fix Money type representation in renter_profiles table
-- Add currency column to properly store domain.Money value object

-- Add currency column for monthly_income
ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS monthly_income_currency VARCHAR(3) DEFAULT 'XOF';

-- Add tenant_user_id as alias for user_id for compatibility
ALTER TABLE rental.renter_profiles
ADD COLUMN IF NOT EXISTS tenant_user_id UUID;

-- Copy user_id to tenant_user_id if not already set
UPDATE rental.renter_profiles
SET tenant_user_id = user_id
WHERE tenant_user_id IS NULL;

-- Set not null constraint after data is populated
ALTER TABLE rental.renter_profiles
ALTER COLUMN tenant_user_id SET NOT NULL;

-- Add index for tenant_user_id
CREATE INDEX IF NOT EXISTS idx_renter_profiles_tenant_user ON rental.renter_profiles(tenant_user_id);

-- Update comments
COMMENT ON COLUMN rental.renter_profiles.monthly_income IS 'Monthly income amount (used with monthly_income_currency to form Money value object)';
COMMENT ON COLUMN rental.renter_profiles.monthly_income_currency IS 'Currency code for monthly income (ISO 4217, e.g., XOF, USD, EUR)';
COMMENT ON COLUMN rental.renter_profiles.tenant_user_id IS 'Database compatibility column - maps to user_id';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove added columns
DROP INDEX IF EXISTS idx_renter_profiles_tenant_user;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS tenant_user_id;
ALTER TABLE rental.renter_profiles DROP COLUMN IF EXISTS monthly_income_currency;

-- +goose StatementEnd

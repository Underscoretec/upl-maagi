-- +goose Up
-- +goose StatementBegin
-- =====================================================
-- Fix Lease Money Fields Migration
-- =====================================================
-- Convert monthly_rent and security_deposit from DECIMAL to JSONB
-- to match the domain.Money type expectations in Go code
-- =====================================================

-- Add new JSONB columns
ALTER TABLE rental.leases ADD COLUMN monthly_rent_new JSONB;
ALTER TABLE rental.leases ADD COLUMN security_deposit_new JSONB;

-- Migrate existing data from DECIMAL to JSONB format
UPDATE rental.leases 
SET monthly_rent_new = json_build_object('amount', monthly_rent, 'currency', currency),
    security_deposit_new = json_build_object('amount', security_deposit, 'currency', currency);

-- Drop old columns and rename new ones
ALTER TABLE rental.leases DROP COLUMN monthly_rent;
ALTER TABLE rental.leases DROP COLUMN security_deposit;
ALTER TABLE rental.leases RENAME COLUMN monthly_rent_new TO monthly_rent;
ALTER TABLE rental.leases RENAME COLUMN security_deposit_new TO security_deposit;

-- Set NOT NULL constraints
ALTER TABLE rental.leases ALTER COLUMN monthly_rent SET NOT NULL;
ALTER TABLE rental.leases ALTER COLUMN security_deposit SET NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Convert back from JSONB to DECIMAL
ALTER TABLE rental.leases ADD COLUMN monthly_rent_decimal DECIMAL(15, 2);
ALTER TABLE rental.leases ADD COLUMN security_deposit_decimal DECIMAL(15, 2);

-- Extract amount from JSONB
UPDATE rental.leases 
SET monthly_rent_decimal = (monthly_rent->>'amount')::DECIMAL(15, 2),
    security_deposit_decimal = (security_deposit->>'amount')::DECIMAL(15, 2);

-- Drop JSONB columns and rename back
ALTER TABLE rental.leases DROP COLUMN monthly_rent;
ALTER TABLE rental.leases DROP COLUMN security_deposit;
ALTER TABLE rental.leases RENAME COLUMN monthly_rent_decimal TO monthly_rent;
ALTER TABLE rental.leases RENAME COLUMN security_deposit_decimal TO security_deposit;

-- Restore constraints
ALTER TABLE rental.leases ALTER COLUMN monthly_rent SET NOT NULL;
ALTER TABLE rental.leases ALTER COLUMN security_deposit SET DEFAULT 0;
-- +goose StatementEnd
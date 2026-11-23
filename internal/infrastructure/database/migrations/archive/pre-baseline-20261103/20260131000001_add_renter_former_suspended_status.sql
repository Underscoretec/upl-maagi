-- +goose Up
-- Migration: Add 'former' and 'suspended' to renter status check constraint
-- Purpose: Align DB constraint with domain model RenterStatus values
-- Date: 2026-01-31

ALTER TABLE rental.renters
DROP CONSTRAINT IF EXISTS tenant_profiles_status_check;

ALTER TABLE rental.renters
ADD CONSTRAINT renter_profiles_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'blacklisted', 'former'));

-- +goose Down
ALTER TABLE rental.renters
DROP CONSTRAINT IF EXISTS renter_profiles_status_check;

ALTER TABLE rental.renters
ADD CONSTRAINT tenant_profiles_status_check
CHECK (status IN ('active', 'inactive', 'blacklisted'));

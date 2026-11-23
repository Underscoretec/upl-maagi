-- +goose Up
-- Per-lease overrides for the new payment_profile knobs introduced by the
-- lease-payment-cadence + first-payment proposal (basis, frequency, due_day,
-- due_day_overflow, first_payment.deposit_months, first_payment.prepaid_rent_months,
-- first_payment.fee_codes). Null = inherit tenant defaults. Sparse: only fields
-- the operator explicitly overrides are written. The LeaseSettingsResolver merges
-- platform default -> tenant default -> lease override at read time.
--
-- No new RLS surface — additive nullable column on an existing RLS-protected table;
-- the tenant_isolation policy continues to cover it.

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS settings JSONB;

COMMENT ON COLUMN rental.leases.settings IS
    'Per-lease sparse override of payment_profile and related lease-defaults. '
    'Null fields inherit from tenant.organizations.settings.lease_defaults. '
    'Shape: { payment_profile: { basis?, frequency?, due_day?, first_payment?: { deposit_months?, prepaid_rent_months?, fee_codes? } } }. '
    'Resolved by LeaseSettingsResolver at read time; never duplicate the full shape here.';

-- +goose Down
ALTER TABLE rental.leases
    DROP COLUMN IF EXISTS settings;

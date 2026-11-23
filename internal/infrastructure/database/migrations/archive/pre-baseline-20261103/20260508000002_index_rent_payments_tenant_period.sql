-- +goose Up
-- Migration: Performance index on rental.rent_payments(tenant_id, period_end)
-- Purpose: The agency renter_balances rollup query groups rent_payments by tenant and period_end.
--          This index makes the per-renter aggregation efficient on large tenants.
-- Date: 2026-05-08

CREATE INDEX IF NOT EXISTS idx_rent_payments_tenant_period
    ON rental.rent_payments(tenant_id, period_end);

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_tenant_period;

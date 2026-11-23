-- Migration: Add lease.import_grandfathered_at
-- Purpose: Flag leases that entered MAAGI through a path that couldn't
--          enforce the full activation invariant set (legacy import, or
--          pre-fix bulk-status bypass). NULL = lease went through the
--          proper sign + first-payment + activate flow. Non-NULL = relax
--          the activation gate.
-- Strategy: see docs/implementation/agency/workflows/temporal-io-pilot/FOLLOW-UPS.md (F5, strategy 5c)
-- Date: 2026-06-07

-- +goose Up

ALTER TABLE rental.leases
  ADD COLUMN IF NOT EXISTS import_grandfathered_at TIMESTAMPTZ NULL;

COMMENT ON COLUMN rental.leases.import_grandfathered_at IS
  'Set when the lease entered MAAGI through a path that could not enforce the full activation invariant set (legacy import, pre-fix bulk-status bypass). NULL = lease went through the proper sign + first-payment + activate flow. Activation gate skips signed_at + first-payment checks when non-NULL; date-window check still applies.';

-- Partial index for the "needs operator attention" dashboard. Only
-- grandfathered rows are indexed, so it stays tiny on healthy tenants.
CREATE INDEX IF NOT EXISTS idx_leases_grandfathered
  ON rental.leases(tenant_id, import_grandfathered_at)
  WHERE import_grandfathered_at IS NOT NULL;

-- +goose Down

DROP INDEX IF EXISTS rental.idx_leases_grandfathered;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS import_grandfathered_at;

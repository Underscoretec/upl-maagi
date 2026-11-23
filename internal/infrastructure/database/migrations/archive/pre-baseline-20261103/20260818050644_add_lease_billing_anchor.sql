-- +goose Up
-- Migration: Add billing_anchor_date to rental.leases
-- Purpose: IF-11 — inherited (mid-lease) renters. The first period MAAGI is
--          responsible for billing. The rolling generator only issues periods
--          from this anchor forward, so onboarding an existing renter never
--          back-bills periods they already paid under their previous system.
--          NULL = no anchor: bill from the lease's first canonical period (the
--          go-forward default for natively-created leases).
-- Date: 2026-08-18
-- Refs: docs/proposals/agency/financial/invoice/12-onboarding-existing-renters.md (P2)

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS billing_anchor_date TIMESTAMPTZ;

COMMENT ON COLUMN rental.leases.billing_anchor_date IS
    'IF-11 billing anchor: the first period the rolling invoice generator bills. NULL = bill from the first canonical period (native go-forward). Set when onboarding an existing mid-lease renter so pre-onboarding periods are not back-billed.';

-- +goose Down
ALTER TABLE rental.leases DROP COLUMN IF EXISTS billing_anchor_date;

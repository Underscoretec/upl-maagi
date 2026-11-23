-- +goose Up
-- Migration: Leasing consolidation Phase 5a — deposit custody + Upcoming renter state
-- Purpose:
--   (1) Add rental.leases.deposit_custody to disambiguate who holds the security
--       deposit (or why there is none) — SecurityDeposit.Amount == 0 alone is
--       ambiguous (no deposit vs satisfied elsewhere). See
--       rental/domain/lease_deposit_custody.go.
--   (2) Widen the renter status CHECK to allow 'upcoming' — a renter linked to a
--       lease that has not been activated yet (Active is derived on activation).
-- Date: 2026-09-29
--
-- Plain DDL (goose splits on ';'); no StatementBegin/End wrapper (that is only for
-- a single statement with embedded semicolons, e.g. a function/DO body).

-- (1) Deposit custody column. Constant default → fast add (no table rewrite).
ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS deposit_custody VARCHAR(30) NOT NULL DEFAULT 'held_by_agency';

-- Backfill from the recorded deposit amount (security_deposit is jsonb
-- {amount,currency}): a zero deposit means none was required; a positive deposit
-- is assumed held by the agency (the historical behaviour). Leases needing
-- 'held_by_owner' / 'previously_satisfied' are set explicitly going forward.
-- Cast via numeric (not bigint): legacy rows may store the amount as a decimal
-- string (e.g. "700000.00"), which bigint rejects.
UPDATE rental.leases
SET deposit_custody = 'no_deposit_required'
WHERE COALESCE(NULLIF(security_deposit->>'amount', '')::numeric, 0) = 0;

-- (2) Widen the renter status CHECK to include 'upcoming'.
ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS renter_profiles_status_check;
ALTER TABLE rental.renters ADD CONSTRAINT renter_profiles_status_check
    CHECK ((status)::text = ANY ((ARRAY['upcoming','active','inactive','suspended','blacklisted','former']::character varying[])::text[]));

COMMENT ON COLUMN rental.leases.deposit_custody IS 'Who holds the security deposit (held_by_agency|held_by_owner|previously_satisfied|no_deposit_required) — disambiguates amount==0. Only held_by_agency is refundable by the agency at settlement.';

-- +goose Down
-- Narrow the renter status CHECK back; first demote any 'upcoming' rows so the
-- narrower constraint can be re-added.
UPDATE rental.renters SET status = 'active' WHERE status = 'upcoming';
ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS renter_profiles_status_check;
ALTER TABLE rental.renters ADD CONSTRAINT renter_profiles_status_check
    CHECK ((status)::text = ANY ((ARRAY['active','inactive','suspended','blacklisted','former']::character varying[])::text[]));

ALTER TABLE rental.leases DROP COLUMN IF EXISTS deposit_custody;

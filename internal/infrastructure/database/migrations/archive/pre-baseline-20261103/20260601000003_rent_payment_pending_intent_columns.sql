-- +goose Up
-- Wave 2 (Option B) — separate "pending intent" from applied payment state.
--
-- Before this migration, async payments (cheque, bank transfer, bank deposit)
-- were calling RentPayment.RecordPayment() at submit time, which flipped
-- Status=paid and AmountPaid=<cheque amount>. The clearance_status column
-- tracked "did it actually clear" separately, but downstream balance
-- computations that read amount_paid/status saw the uncleared cheque as
-- already-received money. Wrong per proposal.
--
-- These columns store the "claimed but not yet real" intent. ProcessPayment's
-- async path writes them and leaves status/amount_paid untouched. Clear()
-- moves pending_amount → amount_paid + flips status to paid, then zeroes
-- the pending fields.

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS pending_amount NUMERIC NOT NULL DEFAULT 0
    CHECK (pending_amount >= 0);

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS pending_payment_method TEXT NOT NULL DEFAULT '';

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS pending_transaction_id TEXT NOT NULL DEFAULT '';

-- Existing `tenant_isolation` policy on rental.rent_payments covers these
-- additive columns automatically — no policy change needed.

-- +goose Down
ALTER TABLE rental.rent_payments
  DROP COLUMN IF EXISTS pending_amount,
  DROP COLUMN IF EXISTS pending_payment_method,
  DROP COLUMN IF EXISTS pending_transaction_id;

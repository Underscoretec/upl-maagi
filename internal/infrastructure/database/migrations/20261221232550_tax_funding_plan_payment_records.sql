-- Migration: funding plan records of kind payment (property tax redesign P0.4a)
--
-- A plan's records (tax.funding_plan_set_asides) said what the plan put in the owner's tax reserve (set_aside)
-- and gave back (release). P0.4 pays the owner's tax out of the reserve: a payment record says what left the
-- plan's share to pay an instalment, so what the plan holds is set-asides less releases less payments, and a
-- year-close release no longer counts money already paid.
--   * kind payment: amount is what was paid from the reserve under the plan; allocation_id is the tax payment
--     allocation paid (P0.4b) and ledger_transaction_id the reserve payment's ledger transaction. A payment
--     replays safely: its ledger transaction id is unique, like a release's.
-- Additive and idempotent; migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides DROP CONSTRAINT IF EXISTS funding_plan_set_asides_kind_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides ADD CONSTRAINT funding_plan_set_asides_kind_check
    CHECK (kind IN ('set_aside', 'missed_period', 'release', 'payment'));
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.funding_plan_set_asides_ledger_transaction;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_set_asides_ledger_transaction
    ON tax.funding_plan_set_asides (tenant_id, ledger_transaction_id)
    WHERE ledger_transaction_id IS NOT NULL AND kind IN ('release', 'payment');
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN tax.funding_plan_set_asides.kind IS 'set_aside (one allocated rent payment), missed_period (a month of a fixed plan without rent), release (back to the owner''s available funds) or payment (paid from the reserve to the tax authority).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.funding_plan_set_asides WHERE kind = 'payment';
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.funding_plan_set_asides_ledger_transaction;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_set_asides_ledger_transaction
    ON tax.funding_plan_set_asides (tenant_id, ledger_transaction_id) WHERE ledger_transaction_id IS NOT NULL AND kind = 'release';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides DROP CONSTRAINT IF EXISTS funding_plan_set_asides_kind_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides ADD CONSTRAINT funding_plan_set_asides_kind_check
    CHECK (kind IN ('set_aside', 'missed_period', 'release'));
-- +goose StatementEnd

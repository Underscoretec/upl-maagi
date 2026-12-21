-- Migration: a payout ends at Paid (confirmed); the validate step is removed
-- Purpose: financial.disbursement had a last step, validated, after confirmed. It
--   checked nothing and posted nothing, so it is removed: confirmed (Paid, the payee
--   has the money) is the end of a successful payout. Validated rows become confirmed,
--   keeping their validated_at / validated_by, and the status check no longer allows
--   'validated'. Mobile money is paid when sent (application change, no schema).
-- Date: 2026-12-12
-- Data update + constraint swap, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
UPDATE financial.disbursement
SET status       = 'confirmed',
    confirmed_at = COALESCE(confirmed_at, validated_at),
    confirmed_by = COALESCE(confirmed_by, validated_by)
WHERE status = 'validated';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.disbursement DROP CONSTRAINT IF EXISTS disbursement_status_check;
ALTER TABLE financial.disbursement ADD CONSTRAINT disbursement_status_check
    CHECK (status IN ('draft', 'pending_signature', 'deposited', 'confirmed', 'cancelled', 'failed'));
COMMENT ON COLUMN financial.disbursement.status IS
    'Lifecycle state. Transitions: draft → pending_signature → deposited (Sent) → confirmed (Paid, final). Mobile money goes from pending_signature straight to confirmed when sent. Terminal exits: cancelled, failed.';
COMMENT ON COLUMN financial.disbursement.validated_at IS
    'Set on payouts validated before the validate step was removed (2026-12-12); no longer written.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rows moved to confirmed stay confirmed: which ones were validated is not recoverable
-- beyond validated_at. The constraint allows 'validated' again.
ALTER TABLE financial.disbursement DROP CONSTRAINT IF EXISTS disbursement_status_check;
ALTER TABLE financial.disbursement ADD CONSTRAINT disbursement_status_check
    CHECK (status IN ('draft', 'pending_signature', 'deposited', 'confirmed', 'validated', 'cancelled', 'failed'));
-- +goose StatementEnd

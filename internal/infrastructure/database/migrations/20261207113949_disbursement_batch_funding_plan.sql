-- Migration: disbursement batches with a funding plan
-- Purpose: the Payment Center "Prepare a batch" builds a set of owner disbursements on the existing
--   payment batch tables. Each row records its funding plan: the part paid from the owner's own
--   funds (a draft disbursement) and the part paid by an agency advance (an owner advance request
--   the agency owner approves). The batch status is worked out from those records when read, so no
--   new status values are needed. Existing statement-run batches keep kind 'payout_run'.
-- Date: 2026-12-07
-- Idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_batches
    ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'payout_run',
    ADD COLUMN IF NOT EXISTS reference text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS notes text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'payment_batches_kind_check') THEN
        ALTER TABLE financial.payment_batches
            ADD CONSTRAINT payment_batches_kind_check CHECK (kind IN ('payout_run', 'funding_plan'));
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_batch_rows
    ADD COLUMN IF NOT EXISTS from_funds_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS advance_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS method text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS disbursement_id uuid,
    ADD COLUMN IF NOT EXISTS advance_id uuid;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_payment_batches_tenant_kind_created
    ON financial.payment_batches (tenant_id, kind, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN financial.payment_batches.kind IS 'payout_run: statement run batch. funding_plan: a Payment Center batch of owner disbursements, each row funded from the owner''s funds and optionally an agency advance.';
COMMENT ON COLUMN financial.payment_batch_rows.from_funds_amount IS 'Minor units paid from the owner''s own available funds (the draft disbursement).';
COMMENT ON COLUMN financial.payment_batch_rows.advance_amount IS 'Minor units paid by an agency advance (the owner advance request), recovered from later collections.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS financial.idx_payment_batches_tenant_kind_created;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_batch_rows
    DROP COLUMN IF EXISTS advance_id,
    DROP COLUMN IF EXISTS disbursement_id,
    DROP COLUMN IF EXISTS method,
    DROP COLUMN IF EXISTS advance_amount,
    DROP COLUMN IF EXISTS from_funds_amount;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_batches
    DROP CONSTRAINT IF EXISTS payment_batches_kind_check,
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS reference,
    DROP COLUMN IF EXISTS kind;
-- +goose StatementEnd

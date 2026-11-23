-- +goose Up
-- Add applications JSONB to rent_payments — append-only receipt journal.
--
-- Each entry: {receipt_id, received_at, amount{amount,currency}, method,
-- transaction_ref, cheque_bank, cheque_number, cheque_scan_url, notes,
-- recorded_by, recorded_at, late, applied_period_index_chosen_by}.
--
-- paid_amount is denormalised from SUM(applications[].amount.amount) by the
-- trigger in migration 20260605162705 — read paid_amount, write applications.

ALTER TABLE rental.rent_payments
    ADD COLUMN IF NOT EXISTS applications JSONB NOT NULL DEFAULT '[]'::jsonb;

-- jsonb_path_ops is the smaller, faster index class for @> containment
-- queries — exactly what FindApplicationByReceiptID(lease_id, receipt_id)
-- needs (lookup by receipt_id contained in any applications[] entry).
CREATE INDEX IF NOT EXISTS idx_rent_payments_applications_gin
    ON rental.rent_payments USING gin (applications jsonb_path_ops);

COMMENT ON COLUMN rental.rent_payments.applications IS
    'Append-only array of payment receipts applied to this period. Each entry: '
    '{receipt_id, received_at, amount{amount,currency}, method, transaction_ref, '
    'cheque_bank, cheque_number, cheque_scan_url, notes, recorded_by, recorded_at, '
    'late, applied_period_index_chosen_by}. paid_amount = SUM(applications[].amount.amount), '
    'denormalised by trigger trg_rent_payments_paid_amount.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_applications_gin;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS applications;

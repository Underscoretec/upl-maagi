-- +goose Up
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS payment_type VARCHAR(50) NOT NULL DEFAULT 'rent';
CREATE INDEX IF NOT EXISTS idx_rent_payments_payment_type ON rental.rent_payments(payment_type);
COMMENT ON COLUMN rental.rent_payments.payment_type IS 'Payment classification: rent (default), opening_balance (legacy import carry-forward), late_fee, deposit, other';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_payment_type;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS payment_type;

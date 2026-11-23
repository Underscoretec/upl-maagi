-- +goose Up
-- +goose StatementBegin
-- Update the payments.payment_type check constraint to include domain payment types
ALTER TABLE IF EXISTS financial.payments
  DROP CONSTRAINT IF EXISTS payments_payment_type_check;

-- Add a broader allowed set combining legacy 'method'-style values and domain 'purpose' values
ALTER TABLE IF EXISTS financial.payments
  ADD CONSTRAINT payments_payment_type_check CHECK (
    payment_type IN (
      'cash', 'check', 'bank_transfer', 'credit_card', 'mobile_money',
      'other',
      'rent', 'sale', 'deposit', 'commission', 'fee', 'refund', 'maintenance', 'utility', 'insurance'
    )
  );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert to the original (legacy) constraint used when the table was created
ALTER TABLE IF EXISTS financial.payments
  DROP CONSTRAINT IF EXISTS payments_payment_type_check;

ALTER TABLE IF EXISTS financial.payments
  ADD CONSTRAINT payments_payment_type_check CHECK (
    payment_type IN ('cash', 'check', 'bank_transfer', 'credit_card', 'mobile_money', 'other')
  );
-- +goose StatementEnd

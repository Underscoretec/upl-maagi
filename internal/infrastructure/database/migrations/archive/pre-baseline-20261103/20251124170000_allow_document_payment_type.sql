-- +goose Up
-- +goose StatementBegin
-- Include 'document' in the allowed payment_type values for financial.payments
ALTER TABLE IF EXISTS financial.payments
  DROP CONSTRAINT IF EXISTS payments_payment_type_check;

ALTER TABLE IF EXISTS financial.payments
  ADD CONSTRAINT payments_payment_type_check CHECK (
    payment_type IN (
      'cash', 'check', 'bank_transfer', 'credit_card', 'mobile_money', 'other',
      'rent', 'sale', 'deposit', 'commission', 'fee', 'refund', 'maintenance', 'utility', 'insurance',
      'document'
    )
  );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE IF EXISTS financial.payments
  DROP CONSTRAINT IF EXISTS payments_payment_type_check;

-- Recreate constraint without 'document'
ALTER TABLE IF EXISTS financial.payments
  ADD CONSTRAINT payments_payment_type_check CHECK (
    payment_type IN (
      'cash', 'check', 'bank_transfer', 'credit_card', 'mobile_money', 'other',
      'rent', 'sale', 'deposit', 'commission', 'fee', 'refund', 'maintenance', 'utility', 'insurance'
    )
  );
-- +goose StatementEnd

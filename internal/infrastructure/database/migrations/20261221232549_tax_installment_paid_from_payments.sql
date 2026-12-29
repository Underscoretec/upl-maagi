-- Migration: an instalment's paid amount is computed from its payments (property tax redesign P0.4a)
--
-- Before: the record-payment path and the expense.paid reverse handler ADDED their amount to
-- tax.tax_installments.paid_amount, so a redelivered expense.paid paid the instalment twice. After: every payment
-- applied to an instalment is a tax.tax_payments row, and paid_amount is recomputed as the sum of the instalment's
-- completed payments.
--   * tax.tax_payments.installment_id links a payment to the instalment it pays (new payments always carry it).
--     A legacy payment without it still counts for the instalment of a file-less record that matches its tax
--     account, year and quarter, which is how the old path chose the instalment to increment.
--   * tax.tax_payments.property_id becomes optional: a payment of an owner-level instalment has no property (the
--     old record path stored the owner id there instead).
--   * A paid tax expense (financial.expenses, source_type tax, the instalment as source) becomes the payment row
--     the reverse handler now writes, with the same derived id (uuid v5 of
--     'tax_installment_expense_payment:<tenant>:<expense>'), so the amounts already added from expenses keep
--     counting after the switch and a later redelivery of the same event inserts nothing.
-- Additive and idempotent; migration_role-runnable (no SECURITY DEFINER function changes).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.tax_payments ADD COLUMN IF NOT EXISTS installment_id uuid;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP CONSTRAINT IF EXISTS tax_payments_installment_id_fkey;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ADD CONSTRAINT tax_payments_installment_id_fkey
    FOREIGN KEY (installment_id) REFERENCES tax.tax_installments (id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tax_payments_installment
    ON tax.tax_payments (tenant_id, installment_id) WHERE installment_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ALTER COLUMN property_id DROP NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN tax.tax_payments.installment_id IS 'The instalment this payment pays. tax.tax_installments.paid_amount is the sum of its completed payments.';
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO tax.tax_payments (
    id, tenant_id, tax_account_id, installment_id, property_id, payment_number, payment_reference, payment_type,
    payment_amount_amount, payment_amount_currency, payment_date, payment_method, paid_by, status, tax_year,
    quarter, metadata, created_at, updated_at, created_by)
SELECT uuid_generate_v5(uuid_ns_url(), 'tax_installment_expense_payment:' || e.tenant_id::text || ':' || e.id::text),
       e.tenant_id, i.tax_account_id, i.id, NULL, 'EXPENSE-' || e.id::text, 'expense:' || e.id::text, 'installment',
       (e.amount->>'amount')::bigint, COALESCE(NULLIF(e.amount->>'currency', ''), i.amount->>'currency', 'XOF'),
       COALESCE(e.paid_date, e.updated_at::date, CURRENT_DATE), 'other', 'agency', 'completed', i.tax_year,
       CASE WHEN i.installment_number BETWEEN 1 AND 4 THEN i.installment_number END,
       jsonb_build_object('source', 'expense', 'expense_id', e.id), now(), now(), i.created_by
FROM financial.expenses e
JOIN tax.tax_installments i ON i.id = e.source_id AND i.tenant_id = e.tenant_id
WHERE e.source_type = 'tax' AND e.status = 'paid' AND (e.amount->>'amount')::bigint > 0
ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.tax_payments WHERE installment_id IS NOT NULL AND payment_reference LIKE 'expense:%';
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.idx_tax_payments_installment;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP CONSTRAINT IF EXISTS tax_payments_installment_id_fkey;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP COLUMN IF EXISTS installment_id;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_payments SET property_id = tax_account_id WHERE property_id IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ALTER COLUMN property_id SET NOT NULL;
-- +goose StatementEnd

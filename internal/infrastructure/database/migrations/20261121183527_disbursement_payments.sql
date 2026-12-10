-- Migration: disbursement payments (a payout paid in several payments)
-- Purpose: a payout works out what the payee is due; paying it can take several
--   payments (part by mobile money now, the rest by bank transfer later, or
--   numbered instalments). Each row is one payment: its amount, the channel
--   (payment-method code from the agency catalog), who received it, when, and
--   its reference. transaction_id links the ledger transaction the payment
--   posted. Existing payouts already posted to the ledger get one payment row
--   each, so every posted payout has at least one payment.
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.disbursement_payments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL,
    disbursement_id uuid NOT NULL REFERENCES financial.disbursement (id) ON DELETE CASCADE,
    amount          jsonb NOT NULL,
    channel         text NOT NULL,
    channel_detail  text NOT NULL DEFAULT '',
    recipient_type  text NOT NULL DEFAULT 'owner'
                    CHECK (recipient_type IN ('owner', 'third_party', 'vendor', 'renter', 'other')),
    recipient_name  text NOT NULL DEFAULT '',
    paid_at         timestamptz NOT NULL,
    reference       text NOT NULL DEFAULT '',
    document_id     uuid,
    transaction_id  uuid,
    created_at      timestamptz NOT NULL DEFAULT now(),
    created_by      uuid NOT NULL
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_disbursement_payments_disbursement
    ON financial.disbursement_payments (tenant_id, disbursement_id, paid_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_disbursement_payments_transaction
    ON financial.disbursement_payments (tenant_id, transaction_id)
    WHERE transaction_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.disbursement_payments ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.disbursement_payments FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.disbursement_payments;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.disbursement_payments
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT ON financial.disbursement_payments TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.disbursement_payments TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
-- One payment per payout already posted to the ledger. Historical methods are
-- kept as written (mobile_money, wire_swift) even where the catalog now has a
-- more specific code; only new payments are checked against the catalog.
INSERT INTO financial.disbursement_payments
    (tenant_id, disbursement_id, amount, channel, recipient_type, paid_at, reference,
     document_id, transaction_id, created_at, created_by)
SELECT d.tenant_id, d.id, d.amount, d.method,
       CASE d.payee_type WHEN 'owner' THEN 'owner' WHEN 'vendor' THEN 'vendor'
                         WHEN 'renter' THEN 'renter' ELSE 'other' END,
       COALESCE(d.deposited_at, d.validated_at, d.created_at),
       COALESCE(NULLIF(d.deposit_reference, ''), d.reference, ''),
       d.deposit_document_id, d.ledger_transaction_id,
       COALESCE(d.deposited_at, d.created_at), d.created_by
FROM financial.disbursement d
WHERE d.ledger_transaction_id IS NOT NULL
  AND d.status IN ('deposited', 'confirmed', 'validated')
  AND NOT EXISTS (
        SELECT 1 FROM financial.disbursement_payments p
        WHERE p.tenant_id = d.tenant_id AND p.disbursement_id = d.id);
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE financial.disbursement_payments IS
    'Payments that settle a disbursement: one or more per payout, each with its own channel, recipient, date, reference and ledger transaction.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.disbursement_payments;
-- +goose StatementEnd

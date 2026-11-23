-- Migration: Convert financial.transactions.amount from numeric → jsonb
-- Purpose: The Transaction GORM model declares Amount as sharedDomain.Money
--          with `gorm:"type:json"`, matching commission_amount, tax_amount,
--          and net_amount on the same table (all jsonb). The `amount` column
--          is the only Money-typed field still using the legacy numeric type,
--          causing every event-driven-ledger CreateTransaction to fail with:
--            pq: invalid input syntax for type numeric:
--                "{\"amount\":30000,\"currency\":\"XOF\"}"
--          The Money struct serialises as {amount,currency} JSON; numeric
--          rejects it.
--
--          The conversion is safe today: COUNT(*) FROM financial.transactions
--          returned 0 across all tenants at 2026-05-19, so no real data is
--          rewritten. The USING clause guards against future re-runs.
-- Date:    2026-05-19

-- +goose Up
ALTER TABLE financial.transactions
    ALTER COLUMN amount TYPE jsonb
    USING jsonb_build_object(
        'amount',   COALESCE(amount, 0),
        'currency', COALESCE(currency, 'XOF')
    );

COMMENT ON COLUMN financial.transactions.amount IS
    'Money value, serialised as {amount, currency}. The Amount integer is in the smallest currency unit per ISO 4217 (XOF: units, USD: cents). The denormalised `currency` varchar column is retained for query convenience.';

-- +goose Down
-- Reverse: extract numeric amount back out of the jsonb. If a Money value
-- carries a currency different from the row's denormalised `currency`
-- column the down migration would silently lose it — operators should not
-- run Down once real data exists.
ALTER TABLE financial.transactions
    ALTER COLUMN amount TYPE numeric
    USING COALESCE((amount->>'amount')::numeric, 0);

ALTER TABLE financial.transactions
    ALTER COLUMN amount SET DEFAULT 0;

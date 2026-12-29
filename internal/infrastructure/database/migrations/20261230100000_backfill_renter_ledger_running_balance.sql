-- +goose Up
-- +goose StatementBegin
-- Migration: Backfill the running balance on renter ledger entries
-- Purpose: renter entries were stored with balance 0. Rebuild each one as the
--          account's current balance minus the effect of the entries after it,
--          so the latest entry always equals the account balance.
-- Date: 2026-12-30
WITH deltas AS (
    SELECT le.id, le.account_id, le.tenant_id,
           COALESCE(le.amount->>'currency', 'XOF') AS currency,
           CASE
               WHEN (le.amount->>'amount')::bigint < 0 THEN (le.amount->>'amount')::bigint
               WHEN le.entry_type IN ('charge', 'debit') THEN (le.amount->>'amount')::bigint
               ELSE -(le.amount->>'amount')::bigint
           END AS delta,
           le.occurred_at, le.posted_at
    FROM financial.ledger_entries le
    WHERE le.account_type = 'renter'
), running AS (
    SELECT d.id, d.currency,
           ra.balance AS account_balance,
           SUM(d.delta) OVER (PARTITION BY d.account_id) AS total_delta,
           SUM(d.delta) OVER (PARTITION BY d.account_id ORDER BY d.occurred_at, d.posted_at, d.id) AS cumulative
    FROM deltas d
    JOIN financial.renter_accounts ra ON ra.id = d.account_id AND ra.tenant_id = d.tenant_id
)
UPDATE financial.ledger_entries le
SET balance = jsonb_build_object(
        'amount', (r.account_balance->>'amount')::bigint - (r.total_delta - r.cumulative),
        'currency', r.currency)
FROM running r
WHERE le.id = r.id
  AND COALESCE((le.balance->>'amount')::bigint, 0) = 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd

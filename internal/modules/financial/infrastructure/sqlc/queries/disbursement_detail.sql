-- History detail of one disbursement: the ledger entries it posted and the owner statement it is on.

-- name: ListDisbursementLedgerEntries :many
-- Legs of the disbursement's own ledger transaction and of each partial payment's.
SELECT le.id,
       le.account_type::text AS account_type,
       le.entry_type::text AS entry_type,
       COALESCE(le.category, '')::text AS category,
       COALESCE(le.agency_bucket, '')::text AS agency_bucket,
       (le.amount->>'amount')::bigint AS amount,
       COALESCE(le.amount->>'currency', 'XOF')::text AS currency,
       le.occurred_at
FROM financial.ledger_entries le
WHERE le.tenant_id = sqlc.arg(tenant_id)
  AND le.transaction_id IN (
      SELECT d.ledger_transaction_id FROM financial.disbursement d
      WHERE d.id = sqlc.arg(disbursement_id) AND d.tenant_id = sqlc.arg(tenant_id) AND d.ledger_transaction_id IS NOT NULL
      UNION
      SELECT p.transaction_id FROM financial.disbursement_payments p
      WHERE p.disbursement_id = sqlc.arg(disbursement_id) AND p.tenant_id = sqlc.arg(tenant_id) AND p.transaction_id IS NOT NULL)
ORDER BY le.occurred_at, le.leg_index NULLS LAST, le.account_type;

-- name: GetDisbursementOwnerStatement :many
-- The owner statement a payout belongs to: the owner's latest statement revision whose period
-- contains the day the money left. (owner_statements.payment_id points at owner payments, not at
-- disbursements, so the period is the link.)
SELECT s.id,
       COALESCE(s.statement_number, '')::text AS statement_number,
       s.period_start_date,
       s.period_end_date,
       COALESCE(s.status, '')::text AS status
FROM financial.disbursement d
JOIN owner.owner_statements s
  ON s.tenant_id = d.tenant_id AND s.owner_id = d.payee_id AND s.deleted_at IS NULL
WHERE d.id = sqlc.arg(disbursement_id) AND d.tenant_id = sqlc.arg(tenant_id) AND d.payee_type = 'owner'
  AND COALESCE(d.deposited_at, d.confirmed_at, d.validated_at) BETWEEN s.period_start_date AND s.period_end_date
ORDER BY s.revision_number DESC, s.period_end_date DESC
LIMIT 1;

-- owner_tax_reserve_statement.sql — the "Property tax" section of the owner statement (property tax redesign
-- P0.4d): the owner's tax reserve over a period, read from the legs of the tax_reserve owner bucket. financial.
-- ledger_entries and financial.owner_accounts are FORCE RLS; every query also filters on tenant_id.
--
-- Sign convention of the bucket legs: a set-aside is positive (owner_tax_reserve), a release and a payment to the
-- tax authority are negative (owner_tax_reserve_release, owner_tax_reserve_payment). The reserve is their sum.

-- name: GetOwnerTaxReserveSummary :one
-- The reserve at the start of the period (everything before it), what was set aside, released and paid to the
-- authority in it, and the reserve at its end. opening + set_aside - released - paid = closing.
SELECT
  COALESCE(SUM((le.amount->>'amount')::bigint) FILTER (WHERE le.occurred_at < sqlc.arg('period_start')::timestamptz), 0)::bigint AS opening,
  COALESCE(SUM((le.amount->>'amount')::bigint) FILTER (
      WHERE le.category = 'owner_tax_reserve' AND le.occurred_at >= sqlc.arg('period_start')::timestamptz
        AND le.occurred_at <= sqlc.arg('period_end')::timestamptz), 0)::bigint AS set_aside,
  COALESCE(-SUM((le.amount->>'amount')::bigint) FILTER (
      WHERE le.category = 'owner_tax_reserve_release' AND le.occurred_at >= sqlc.arg('period_start')::timestamptz
        AND le.occurred_at <= sqlc.arg('period_end')::timestamptz), 0)::bigint AS released,
  COALESCE(-SUM((le.amount->>'amount')::bigint) FILTER (
      WHERE le.category = 'owner_tax_reserve_payment' AND le.occurred_at >= sqlc.arg('period_start')::timestamptz
        AND le.occurred_at <= sqlc.arg('period_end')::timestamptz), 0)::bigint AS paid,
  COALESCE(SUM((le.amount->>'amount')::bigint) FILTER (WHERE le.occurred_at <= sqlc.arg('period_end')::timestamptz), 0)::bigint AS closing,
  COUNT(*) FILTER (WHERE le.occurred_at <= sqlc.arg('period_end')::timestamptz)::bigint AS movement_count,
  COALESCE(NULLIF(MAX(le.amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.ledger_entries le
JOIN financial.owner_accounts oa ON oa.id = le.account_id AND oa.tenant_id = le.tenant_id
WHERE le.tenant_id = sqlc.arg('tenant_id')
  AND oa.owner_id = sqlc.arg('owner_id')
  AND le.account_type = 'owner'
  AND le.owner_bucket = 'tax_reserve';

-- name: ListOwnerTaxReservePayments :many
-- The payments out of the owner's reserve in the period, one per leg: the leg's source is the tax payment
-- allocation it paid. amount is positive.
SELECT le.id, le.source_id, le.occurred_at, (-(le.amount->>'amount')::bigint)::bigint AS amount,
       COALESCE(NULLIF(le.amount->>'currency', ''), 'XOF')::text AS currency
FROM financial.ledger_entries le
JOIN financial.owner_accounts oa ON oa.id = le.account_id AND oa.tenant_id = le.tenant_id
WHERE le.tenant_id = sqlc.arg('tenant_id')
  AND oa.owner_id = sqlc.arg('owner_id')
  AND le.account_type = 'owner'
  AND le.owner_bucket = 'tax_reserve'
  AND le.category = 'owner_tax_reserve_payment'
  AND le.occurred_at >= sqlc.arg('period_start')::timestamptz
  AND le.occurred_at <= sqlc.arg('period_end')::timestamptz
ORDER BY le.occurred_at, le.id;

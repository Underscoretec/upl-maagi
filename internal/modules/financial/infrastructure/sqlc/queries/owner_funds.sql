-- Owner funds before disbursement (docs/proposals/agency/payments/owner-funds-before-payout.md).
--
-- Read model over financial.ledger_entries: per owner, what was brought forward from before the
-- period, what was collected in it, what was taken off, and what is available to disburse.
--
-- Sign convention on owner legs: debit legs are stored as a positive magnitude and reduce the
-- balance; every other entry type is stored signed (payouts are negative). This is the same rule
-- that reproduces financial.owner_accounts.balance.
--
-- The period starts just after the owner's last disbursement posted to the ledger
-- (owner_period_payout), or at the start of the as-of month when there is none. The ledger only
-- holds cleared money; renter payments still waiting to clear are summed separately from
-- financial.payments and never reduce the balance.
--
-- An approved recovery plan (owner_recovery_plans.sql) defers the instalments not yet due, and money set
-- aside for the owner's property tax (owner_bucket = tax_reserve) is ring-fenced:
-- Available = balance + deferred − in progress − tax reserved.
-- Setting money aside or releasing it posts two owner legs that net to zero, so the balance does not move;
-- those legs are neither deductions nor adjustments (the reserve is shown on its own).
--
-- Every leg falls in one bucket so the figures always add up
-- (brought_forward + collected − deductions + adjustments = balance):
--   opening    — an imported opening balance; always brought forward, whatever its date
--   collection — rent collected (rent_income, rent_collection) and rent paid from the renter's
--                credit (credit_application); the agency commission on both is added back so
--                collected is the gross amount
--   other      — everything else: negative legs are deductions, positive legs adjustments

-- name: ListOwnerFundsSummaries :many
WITH acc AS (
    SELECT oa.id, oa.owner_id, oa.owner_name, oa.currency, oa.primary_bank_account_id,
           COALESCE(o.owner_code, '') AS owner_code,
           COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                         THEN NULLIF(o.salutation, '') END, '') AS owner_salutation
    FROM financial.owner_accounts oa
    LEFT JOIN owner.owners o ON o.id = oa.owner_id
    WHERE oa.tenant_id = sqlc.arg(tenant_id)
      AND oa.status <> 'closed'
      AND (sqlc.narg('owner_id')::uuid IS NULL OR oa.owner_id = sqlc.narg('owner_id')::uuid)
), legs AS (
    SELECT le.account_id, le.occurred_at, le.category, le.source_id, le.owner_bucket,
           (le.category IN ('owner_tax_reserve', 'owner_tax_reserve_release')) AS is_reserve_move,
           CASE WHEN le.entry_type = 'debit' THEN -(le.amount->>'amount')::bigint
                ELSE (le.amount->>'amount')::bigint END AS signed,
           CASE WHEN le.source_type = 'owner_opening_balance' THEN 'opening'
                WHEN le.category IN ('rent_income', 'rent_collection', 'credit_application')
                     AND le.entry_type <> 'debit' THEN 'collection'
                ELSE 'other' END AS bucket
    FROM financial.ledger_entries le
    JOIN acc ON acc.id = le.account_id
    WHERE le.tenant_id = sqlc.arg(tenant_id)
      AND le.account_type = 'owner'
      AND le.occurred_at <= sqlc.arg(as_of)::timestamptz
), period AS (
    SELECT acc.id AS account_id,
           COALESCE(
               (SELECT MAX(l.occurred_at) + interval '1 microsecond' FROM legs l
                 WHERE l.account_id = acc.id AND l.category = 'owner_period_payout'),
               date_trunc('month', sqlc.arg(as_of)::timestamptz)
           )::timestamptz AS period_start
    FROM acc
), commission AS (
    SELECT a.source_id, SUM((a.amount->>'amount')::bigint)::bigint AS amount
    FROM financial.ledger_entries a
    WHERE a.tenant_id = sqlc.arg(tenant_id)
      AND a.account_type = 'agency'
      AND ((a.category = 'commission_income' AND a.source_type = 'agency_commission')
        -- commission taken when renter credit pays rent
        OR (a.category = 'credit_application' AND a.source_type = 'renter_credit_application'
            AND a.agency_bucket = 'commission' AND a.entry_type = 'credit'))
    GROUP BY a.source_id
)
SELECT
    acc.id AS account_id,
    acc.owner_id,
    acc.owner_name::text AS owner_name,
    acc.owner_salutation::text AS owner_salutation,
    acc.owner_code::text AS owner_code,
    COALESCE(NULLIF(acc.currency, ''), 'XOF')::text AS currency,
    -- Bank details live on party accounts (the owner_accounts column is no longer kept up to date).
    EXISTS (SELECT 1 FROM financial.party_accounts pa
            WHERE pa.tenant_id = sqlc.arg(tenant_id) AND pa.holder_type = 'owner' AND pa.holder_id = acc.owner_id
              AND pa.kind = 'bank_transfer' AND pa.active AND pa.deleted_at IS NULL
              AND 'payout' = ANY(pa.purposes))::boolean AS has_primary_bank,
    p.period_start,
    (SELECT COUNT(*) FROM property.properties pp
      WHERE pp.tenant_id = sqlc.arg(tenant_id) AND pp.owner_id = acc.owner_id)::int AS property_count,
    COALESCE(SUM(l.signed) FILTER (WHERE l.occurred_at < p.period_start OR l.bucket = 'opening'), 0)::bigint AS brought_forward,
    COALESCE(SUM(l.signed) FILTER (WHERE l.occurred_at >= p.period_start
        AND l.bucket = 'collection'), 0)::bigint AS collected_net,
    COALESCE(SUM(c.amount) FILTER (WHERE l.occurred_at >= p.period_start
        AND l.bucket = 'collection'), 0)::bigint AS commission,
    COALESCE(SUM(l.signed) FILTER (WHERE l.occurred_at >= p.period_start
        AND l.bucket = 'other' AND l.signed > 0 AND NOT l.is_reserve_move), 0)::bigint AS adjustments,
    COALESCE(-SUM(l.signed) FILTER (WHERE l.occurred_at >= p.period_start
        AND l.bucket <> 'opening' AND l.signed < 0 AND NOT l.is_reserve_move), 0)::bigint AS debits,
    COALESCE(SUM(l.signed), 0)::bigint AS balance,
    COALESCE(SUM(l.signed) FILTER (WHERE l.owner_bucket = 'tax_reserve'), 0)::bigint AS tax_reserved,
    COALESCE((
        SELECT SUM((d.amount->>'amount')::bigint - COALESCE((
            SELECT SUM((dp.amount->>'amount')::bigint) FROM financial.disbursement_payments dp
             WHERE dp.tenant_id = d.tenant_id AND dp.disbursement_id = d.id
               AND dp.paid_at <= sqlc.arg(as_of)::timestamptz), 0))
        FROM financial.disbursement d
        WHERE d.tenant_id = sqlc.arg(tenant_id)
          AND d.payee_type = 'owner'
          AND d.payee_id = acc.owner_id
          AND d.created_at <= sqlc.arg(as_of)::timestamptz
          AND (d.status IN ('draft', 'pending_signature')
               OR LEAST(d.deposited_at, d.confirmed_at, d.validated_at, d.cancelled_at, d.failed_at)
                  > sqlc.arg(as_of)::timestamptz)
    ), 0)::bigint AS in_progress,
    COALESCE((
        SELECT SUM(COALESCE((py.amount_json->>'amount')::bigint, 0))
        FROM financial.payments py
        JOIN financial.invoices i ON i.id = py.invoice_id AND i.tenant_id = py.tenant_id
        JOIN rental.leases ls ON ls.id = i.lease_id
        JOIN property.properties pr ON pr.id = ls.property_id
        WHERE py.tenant_id = sqlc.arg(tenant_id)
          AND py.payment_date <= sqlc.arg(as_of)::timestamptz
          AND (py.status IN ('pending', 'processing', 'on_hold')
               OR (py.status = 'completed' AND py.completed_at > sqlc.arg(as_of)::timestamptz))
          AND pr.owner_id = acc.owner_id
    ), 0)::bigint AS not_cleared,
    -- Instalments of an approved recovery plan not yet due on the as-of date: owed, but not now.
    COALESCE((
        SELECT SUM(i.amount)
        FROM financial.owner_recovery_plans rp
        JOIN financial.owner_recovery_plan_instalments i ON i.plan_id = rp.id AND i.tenant_id = rp.tenant_id
        WHERE rp.tenant_id = sqlc.arg(tenant_id)
          AND rp.owner_id = acc.owner_id
          AND rp.status IN ('approved', 'cancelled')
          AND rp.decided_at <= sqlc.arg(as_of)::timestamptz
          AND (rp.cancelled_at IS NULL OR rp.cancelled_at > sqlc.arg(as_of)::timestamptz)
          AND i.due_on > (sqlc.arg(as_of)::timestamptz AT TIME ZONE 'UTC')::date
    ), 0)::bigint AS deferred
FROM acc
JOIN period p ON p.account_id = acc.id
LEFT JOIN legs l ON l.account_id = acc.id
LEFT JOIN commission c ON c.source_id = l.source_id
    AND l.category IN ('rent_income', 'rent_collection')
GROUP BY acc.id, acc.owner_id, acc.owner_name, acc.owner_salutation, acc.owner_code, acc.currency, acc.primary_bank_account_id, p.period_start
ORDER BY acc.owner_name;

-- name: ListOwnerFundsLines :many
-- Every owner leg in [period_start, as_of], with the renter payment behind each collection:
-- rent month paid (invoice period), renter, unit, method, date received, and the agency
-- commission taken on it.
SELECT
    le.id,
    le.occurred_at,
    le.category::text AS category,
    le.entry_type::text AS entry_type,
    COALESCE(le.source_type, '')::text AS source_type,
    COALESCE(le.description, '')::text AS description,
    (CASE WHEN le.entry_type = 'debit' THEN -(le.amount->>'amount')::bigint
          ELSE (le.amount->>'amount')::bigint END)::bigint AS signed_amount,
    COALESCE((
        SELECT SUM((a.amount->>'amount')::bigint) FROM financial.ledger_entries a
         WHERE a.tenant_id = le.tenant_id AND a.account_type = 'agency'
           AND ((a.category = 'commission_income' AND a.source_type = 'agency_commission')
             OR (a.category = 'credit_application' AND a.source_type = 'renter_credit_application'
                 AND a.agency_bucket = 'commission' AND a.entry_type = 'credit'))
           AND a.source_id = le.source_id
           AND le.category IN ('rent_income', 'rent_collection', 'credit_application')
    ), 0)::bigint AS commission,
    i.period_start AS rent_period_start,
    COALESCE(i.client_name, '')::text AS renter_name,
    COALESCE(CASE WHEN COALESCE(rr.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                  THEN NULLIF(rr.salutation, '') END, '')::text AS renter_salutation,
    COALESCE(pr.title, '')::text AS property_title,
    COALESCE(u.unit_number, '')::text AS unit_number,
    COALESCE(NULLIF(pa.method, ''), py.payment_method, '')::text AS method,
    py.payment_date AS received_on
FROM financial.ledger_entries le
LEFT JOIN financial.payment_allocations pa
       ON le.category IN ('rent_income', 'rent_collection') AND pa.id = le.source_id AND pa.tenant_id = le.tenant_id
LEFT JOIN financial.payments py ON py.id = pa.payment_id AND py.tenant_id = pa.tenant_id
LEFT JOIN financial.invoices i ON i.id = pa.invoice_id AND i.tenant_id = pa.tenant_id
LEFT JOIN rental.renters rr ON rr.id = i.client_id AND rr.tenant_id = i.tenant_id
LEFT JOIN rental.leases ls ON ls.id = i.lease_id
LEFT JOIN property.properties pr ON pr.id = COALESCE(ls.property_id, le.property_id)
LEFT JOIN property.units u ON u.id = ls.unit_id
WHERE le.tenant_id = sqlc.arg(tenant_id)
  AND le.account_id = sqlc.arg(account_id)
  AND le.account_type = 'owner'
  AND le.occurred_at >= sqlc.arg(period_start)::timestamptz
  AND le.occurred_at <= sqlc.arg(as_of)::timestamptz
  AND COALESCE(le.source_type, '') <> 'owner_opening_balance' -- counted in brought forward
ORDER BY le.occurred_at, le.id;

-- name: ListOwnerOpenDisbursements :many
-- The owner's disbursements not yet posted to the ledger (draft, awaiting signature) on the as-of
-- date, net of any partial payments recorded by then. A disbursement counts when it was created by
-- that date and only left draft / awaiting signature after it.
SELECT
    d.id,
    d.created_at,
    d.status::text AS status,
    COALESCE(d.method, '')::text AS method,
    ((d.amount->>'amount')::bigint - COALESCE((
        SELECT SUM((dp.amount->>'amount')::bigint) FROM financial.disbursement_payments dp
         WHERE dp.tenant_id = d.tenant_id AND dp.disbursement_id = d.id
           AND dp.paid_at <= sqlc.arg(as_of)::timestamptz), 0))::bigint AS remaining
FROM financial.disbursement d
WHERE d.tenant_id = sqlc.arg(tenant_id)
  AND d.payee_type = 'owner'
  AND d.payee_id = sqlc.arg(owner_id)
  AND d.created_at <= sqlc.arg(as_of)::timestamptz
  AND (d.status IN ('draft', 'pending_signature')
       OR LEAST(d.deposited_at, d.confirmed_at, d.validated_at, d.cancelled_at, d.failed_at)
          > sqlc.arg(as_of)::timestamptz)
ORDER BY d.created_at;

-- name: ListOwnerUnclearedPayments :many
-- Renter payments for the owner's properties that were received but not yet cleared on the as-of
-- date (a cheque waiting for settlement): still waiting today, or cleared after that date.
SELECT
    py.id,
    py.payment_date,
    COALESCE(py.payment_method, '')::text AS method,
    COALESCE((py.amount_json->>'amount')::bigint, 0)::bigint AS amount,
    COALESCE(i.client_name, '')::text AS renter_name,
    COALESCE(CASE WHEN COALESCE(rr.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                  THEN NULLIF(rr.salutation, '') END, '')::text AS renter_salutation,
    COALESCE(pr.title, '')::text AS property_title,
    COALESCE(u.unit_number, '')::text AS unit_number,
    i.period_start AS rent_period_start
FROM financial.payments py
JOIN financial.invoices i ON i.id = py.invoice_id AND i.tenant_id = py.tenant_id
LEFT JOIN rental.renters rr ON rr.id = i.client_id AND rr.tenant_id = i.tenant_id
JOIN rental.leases ls ON ls.id = i.lease_id
JOIN property.properties pr ON pr.id = ls.property_id
LEFT JOIN property.units u ON u.id = ls.unit_id
WHERE py.tenant_id = sqlc.arg(tenant_id)
  AND py.payment_date <= sqlc.arg(as_of)::timestamptz
  AND (py.status IN ('pending', 'processing', 'on_hold')
       OR (py.status = 'completed' AND py.completed_at > sqlc.arg(as_of)::timestamptz))
  AND pr.owner_id = sqlc.arg(owner_id)
ORDER BY py.payment_date, py.id;

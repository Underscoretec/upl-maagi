-- owner ledger cluster — expenses CRUD, owner balance aggregates, payment-batch
-- settle, and the lease→statement lookup (sqlc). Bound via RunInTenantTx/InTenantTx.
-- owner_expenses.amount (jsonb) → domain.Money; metadata → json.RawMessage. The
-- OwnerExpense struct has no owner_id/expense_date fields (both NOT NULL in the
-- table) — CreateExpense derives them (owner from the statement, date from
-- invoice_date/created_at), so the reads project only the struct's columns.

-- name: GetExpensesByStatement :many
SELECT e.id, e.statement_id, e.property_id, COALESCE(e.property_address,'') AS property_address,
       e.expense_type, COALESCE(e.category,'') AS category, COALESCE(e.description,'') AS description,
       e.amount, COALESCE(e.invoice_reference,'') AS invoice_reference, e.invoice_date,
       COALESCE(e.vendor_name,'') AS vendor_name, e.vendor_id,
       COALESCE(e.is_approved,false) AS is_approved, e.approved_by, e.approved_at,
       COALESCE(e.notes,'') AS notes, e.tenant_id,
       COALESCE(e.created_at,now()) AS created_at, COALESCE(e.updated_at,now()) AS updated_at,
       e.created_by, e.updated_by, COALESCE(e.metadata,'{}'::jsonb) AS metadata
FROM owner.owner_expenses e
WHERE e.statement_id = $1 AND e.tenant_id = $2
ORDER BY e.created_at ASC;

-- name: GetExpensesByOwnerPeriod :many
SELECT e.id, e.statement_id, e.property_id, COALESCE(e.property_address,'') AS property_address,
       e.expense_type, COALESCE(e.category,'') AS category, COALESCE(e.description,'') AS description,
       e.amount, COALESCE(e.invoice_reference,'') AS invoice_reference, e.invoice_date,
       COALESCE(e.vendor_name,'') AS vendor_name, e.vendor_id,
       COALESCE(e.is_approved,false) AS is_approved, e.approved_by, e.approved_at,
       COALESCE(e.notes,'') AS notes, e.tenant_id,
       COALESCE(e.created_at,now()) AS created_at, COALESCE(e.updated_at,now()) AS updated_at,
       e.created_by, e.updated_by, COALESCE(e.metadata,'{}'::jsonb) AS metadata
FROM owner.owner_expenses e
JOIN owner.owner_statements os ON e.statement_id = os.id
WHERE os.tenant_id = $1 AND os.owner_id = $2
  AND os.period_start_date >= $3 AND os.period_end_date <= $4
ORDER BY e.created_at ASC;

-- name: ApproveExpense :execrows
UPDATE owner.owner_expenses
SET is_approved = true, approved_by = $3, approved_at = $4, updated_at = $4
WHERE id = $1 AND tenant_id = $2;

-- name: GetStatementOwnerID :one
SELECT owner_id FROM owner.owner_statements WHERE id = $1 AND tenant_id = $2;

-- name: CreateExpense :exec
INSERT INTO owner.owner_expenses (
    id, owner_id, statement_id, property_id, property_address, expense_type, category,
    description, amount, invoice_reference, invoice_date, vendor_name, vendor_id,
    is_approved, approved_by, approved_at, notes, metadata, tenant_id,
    created_at, updated_at, created_by, updated_by, expense_date
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24);

-- name: BalancePaidAggregate :one
SELECT COALESCE(SUM((amount_due->>'amount')::bigint), 0)::bigint AS total_paid,
       MAX(paid_date)::timestamptz AS last_statement_date
FROM owner.owner_statements
WHERE tenant_id = $1 AND owner_id = $2 AND status = 'paid' AND deleted_at IS NULL;

-- name: BalancePendingIncome :one
SELECT COALESCE(SUM((amount_due->>'amount')::bigint), 0)::bigint
FROM owner.owner_statements
WHERE tenant_id = $1 AND owner_id = $2
  AND status IN ('issued','finalized','sent','viewed') AND deleted_at IS NULL;

-- name: BalancePendingExpenses :one
SELECT COALESCE(SUM((e.amount->>'amount')::bigint), 0)::bigint
FROM owner.owner_expenses e
JOIN owner.owner_statements os ON e.statement_id = os.id
WHERE os.tenant_id = $1 AND os.owner_id = $2 AND e.is_approved = false;

-- name: CountActiveOwnerships :one
SELECT COUNT(*)
FROM owner.property_owners
WHERE owner_id = $1 AND (end_date IS NULL OR end_date > CURRENT_DATE);

-- name: MarkStatementPaid :execrows
UPDATE owner.owner_statements
SET status = 'paid', paid_date = $3, payment_reference = $4, payment_method = 'bank_transfer', updated_at = now()
WHERE id = $1 AND tenant_id = $2;

-- name: FindIssuedStatementForLeasePayment :one
-- Resolves leaseID → property_id (via unit, else direct) → property_owners owner(s)
-- → the published statement whose period covers paidDate. (Fixed: was the ghost
-- table owner.property_ownerships; the real table is owner.property_owners.)
SELECT os.id
FROM owner.owner_statements os
WHERE os.tenant_id = @tenant_id
  AND os.status IN ('issued','sent','viewed','finalized')
  AND os.period_start_date <= @paid_date
  AND os.period_end_date   >= @paid_date
  AND os.deleted_at IS NULL
  AND os.owner_id IN (
      SELECT po.owner_id
      FROM owner.property_owners po
      WHERE po.tenant_id = @tenant_id
        AND po.is_active = true
        AND po.property_id = (
            SELECT COALESCE(
                (SELECT pu.property_id
                 FROM property.units pu
                 JOIN rental.leases l ON l.unit_id = pu.id
                 WHERE l.id = @lease_id AND l.tenant_id = @tenant_id
                 LIMIT 1),
                (SELECT l.property_id
                 FROM rental.leases l
                 WHERE l.id = @lease_id AND l.tenant_id = @tenant_id
                 LIMIT 1)
            )
        )
  )
ORDER BY os.created_at DESC
LIMIT 1;

-- owner.owner_rental_incomes + owner.owner_adjustments — static CRUD (sqlc).
-- Money columns (jsonb) → domain.Money via column overrides. Bound via
-- database.RunInTenantTx / InTenantTx. by-period variants join owner_statements.

-- name: GetRentalIncomes :many
SELECT ri.id, ri.statement_id, ri.property_id, ri.property_address,
       COALESCE(ri.property_reference,'') AS property_reference,
       ri.rent_period, ri.days_in_period, ri.paid_date,
       COALESCE(ri.payment_reference,'') AS payment_reference,
       ri.renter_id, COALESCE(ri.renter_name,'') AS renter_name,
       ri.commission_type, COALESCE(ri.commission_rate,0) AS commission_rate,
       COALESCE(ri.notes,'') AS notes, ri.tenant_id,
       COALESCE(ri.created_at,now()) AS created_at, COALESCE(ri.updated_at,now()) AS updated_at,
       ri.created_by, ri.updated_by,
       ri.monthly_rent, ri.rent_received, ri.outstanding_amount, ri.commission_amount
FROM owner.owner_rental_incomes ri
WHERE ri.statement_id = $1 AND ri.tenant_id = $2
ORDER BY ri.created_at ASC;

-- name: GetRentalIncomesByPeriod :many
SELECT ri.id, ri.statement_id, ri.property_id, ri.property_address,
       COALESCE(ri.property_reference,'') AS property_reference,
       ri.rent_period, ri.days_in_period, ri.paid_date,
       COALESCE(ri.payment_reference,'') AS payment_reference,
       ri.renter_id, COALESCE(ri.renter_name,'') AS renter_name,
       ri.commission_type, COALESCE(ri.commission_rate,0) AS commission_rate,
       COALESCE(ri.notes,'') AS notes, ri.tenant_id,
       COALESCE(ri.created_at,now()) AS created_at, COALESCE(ri.updated_at,now()) AS updated_at,
       ri.created_by, ri.updated_by,
       ri.monthly_rent, ri.rent_received, ri.outstanding_amount, ri.commission_amount
FROM owner.owner_rental_incomes ri
JOIN owner.owner_statements os ON ri.statement_id = os.id
WHERE os.tenant_id = $1 AND os.owner_id = $2
  AND os.period_start_date >= $3 AND os.period_end_date <= $4
ORDER BY ri.created_at ASC;

-- name: CreateRentalIncome :exec
INSERT INTO owner.owner_rental_incomes
    (id, statement_id, property_id, property_address, property_reference, rent_period,
     days_in_period, paid_date, payment_reference, renter_id, renter_name, commission_type,
     commission_rate, notes, tenant_id, created_at, updated_at, created_by, updated_by,
     monthly_rent, rent_received, outstanding_amount, commission_amount)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23);

-- name: GetAdjustments :many
SELECT adj.id, adj.statement_id, adj.adjustment_type, adj.description, adj.is_credit,
       adj.reference_id, COALESCE(adj.reference_type,'') AS reference_type,
       COALESCE(adj.is_approved,false) AS is_approved,
       adj.approved_by, adj.approved_at, adj.reason, COALESCE(adj.notes,'') AS notes,
       adj.tenant_id, COALESCE(adj.created_at,now()) AS created_at, COALESCE(adj.updated_at,now()) AS updated_at,
       adj.created_by, adj.updated_by, adj.amount
FROM owner.owner_adjustments adj
WHERE adj.statement_id = $1 AND adj.tenant_id = $2
ORDER BY adj.created_at ASC;

-- name: GetAdjustmentsByPeriod :many
SELECT adj.id, adj.statement_id, adj.adjustment_type, adj.description, adj.is_credit,
       adj.reference_id, COALESCE(adj.reference_type,'') AS reference_type,
       COALESCE(adj.is_approved,false) AS is_approved,
       adj.approved_by, adj.approved_at, adj.reason, COALESCE(adj.notes,'') AS notes,
       adj.tenant_id, COALESCE(adj.created_at,now()) AS created_at, COALESCE(adj.updated_at,now()) AS updated_at,
       adj.created_by, adj.updated_by, adj.amount
FROM owner.owner_adjustments adj
JOIN owner.owner_statements os ON adj.statement_id = os.id
WHERE os.tenant_id = $1 AND os.owner_id = $2
  AND os.period_start_date >= $3 AND os.period_end_date <= $4
ORDER BY adj.created_at ASC;

-- name: CreateAdjustment :exec
INSERT INTO owner.owner_adjustments
    (id, statement_id, adjustment_type, description, is_credit, reference_id, reference_type,
     is_approved, approved_by, approved_at, reason, notes, tenant_id, created_at, updated_at,
     created_by, updated_by, amount)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18);

-- name: ApproveAdjustment :execrows
UPDATE owner.owner_adjustments
SET is_approved=true, approved_by=$3, approved_at=$4, updated_at=$4
WHERE id=$1 AND tenant_id=$2;

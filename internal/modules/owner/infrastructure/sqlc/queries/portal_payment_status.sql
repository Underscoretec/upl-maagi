-- owner.renter_payment_status — portal payment-status CRUD (sqlc). RLS-forced;
-- bound via RunInTenantTx/InTenantTx. Note the column is renter_display_name (maps
-- to the domain RenterDisplayName); monthly_rent_amount is numeric (int64 minor
-- units in Go); payment_date is `timestamp` (no tz). Dynamic list uses sqlc.narg +
-- a whitelisted CASE sort.

-- name: GetPaymentStatusByID :one
SELECT id, owner_id, property_id, renter_id, renter_display_name,
       COALESCE(unit_number,'') AS unit_number, lease_start_date, lease_end_date,
       monthly_rent_amount, COALESCE(monthly_rent_currency,'XOF') AS monthly_rent_currency,
       month_year, payment_status, payment_date, COALESCE(days_overdue,0) AS days_overdue,
       created_at, updated_at, tenant_id, created_by, updated_by
FROM owner.renter_payment_status
WHERE id = $1 AND tenant_id = $2;

-- name: GetOverduePayments :many
SELECT id, owner_id, property_id, renter_id, renter_display_name,
       COALESCE(unit_number,'') AS unit_number, lease_start_date, lease_end_date,
       monthly_rent_amount, COALESCE(monthly_rent_currency,'XOF') AS monthly_rent_currency,
       month_year, payment_status, payment_date, COALESCE(days_overdue,0) AS days_overdue,
       created_at, updated_at, tenant_id, created_by, updated_by
FROM owner.renter_payment_status
WHERE tenant_id = $1 AND owner_id = $2 AND payment_status = 'overdue'
ORDER BY days_overdue DESC, month_year DESC;

-- name: CountPaymentStatusesByOwner :one
SELECT COUNT(*)
FROM owner.renter_payment_status
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('payment_status')::text IS NULL OR payment_status = sqlc.narg('payment_status'))
  AND (sqlc.narg('month_year_from')::date IS NULL OR month_year >= sqlc.narg('month_year_from'))
  AND (sqlc.narg('month_year_to')::date IS NULL OR month_year <= sqlc.narg('month_year_to'));

-- name: ListPaymentStatusesByOwner :many
SELECT id, owner_id, property_id, renter_id, renter_display_name,
       COALESCE(unit_number,'') AS unit_number, lease_start_date, lease_end_date,
       monthly_rent_amount, COALESCE(monthly_rent_currency,'XOF') AS monthly_rent_currency,
       month_year, payment_status, payment_date, COALESCE(days_overdue,0) AS days_overdue,
       created_at, updated_at, tenant_id, created_by, updated_by
FROM owner.renter_payment_status
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('payment_status')::text IS NULL OR payment_status = sqlc.narg('payment_status'))
  AND (sqlc.narg('month_year_from')::date IS NULL OR month_year >= sqlc.narg('month_year_from'))
  AND (sqlc.narg('month_year_to')::date IS NULL OR month_year <= sqlc.narg('month_year_to'))
ORDER BY
  CASE WHEN @sort_by::text = 'created_at'    AND @sort_desc::bool     THEN created_at END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at'    AND NOT @sort_desc::bool THEN created_at END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'days_overdue'  AND @sort_desc::bool     THEN days_overdue END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'days_overdue'  AND NOT @sort_desc::bool THEN days_overdue END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'payment_status' AND @sort_desc::bool     THEN payment_status END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'payment_status' AND NOT @sort_desc::bool THEN payment_status END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'month_year'    AND NOT @sort_desc::bool THEN month_year END ASC NULLS LAST,
  month_year DESC
LIMIT @lim OFFSET @off;

-- name: CreatePaymentStatus :exec
INSERT INTO owner.renter_payment_status (
    id, owner_id, property_id, renter_id, renter_display_name, unit_number,
    lease_start_date, lease_end_date, monthly_rent_amount, monthly_rent_currency,
    month_year, payment_status, payment_date, days_overdue,
    created_at, updated_at, tenant_id, created_by, updated_by
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19);

-- name: UpdatePaymentStatus :execrows
UPDATE owner.renter_payment_status SET
    owner_id=$2, property_id=$3, renter_id=$4, renter_display_name=$5, unit_number=$6,
    lease_start_date=$7, lease_end_date=$8, monthly_rent_amount=$9, monthly_rent_currency=$10,
    month_year=$11, payment_status=$12, payment_date=$13, days_overdue=$14,
    updated_at=$15, updated_by=$16
WHERE id=$1 AND tenant_id=$17;

-- name: DeletePaymentStatus :execrows
DELETE FROM owner.renter_payment_status WHERE id = $1 AND tenant_id = $2;

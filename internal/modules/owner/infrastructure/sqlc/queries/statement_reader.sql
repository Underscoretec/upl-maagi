-- Owner-statement ad-hoc reads (sqlc). Both are static; bound via
-- database.RunInTenantTx on the pgx pilot pool. owner.owner_statements is
-- RLS-forced; rental.leases is read cross-module (tenant-scoped in the predicate).

-- name: StatementExistsForBatchAndOwner :one
SELECT COUNT(*)
FROM owner.owner_statements
WHERE tenant_id = $1
  AND payment_batch_id = $2
  AND owner_id = $3
  AND period_start_date = $4
  AND deleted_at IS NULL;

-- name: ActiveLeasePropertyIDs :many
SELECT DISTINCT l.property_id::text AS property_id
FROM rental.leases l
WHERE l.property_id = ANY($1::uuid[])
  AND l.status = 'active'
  AND l.tenant_id = $2;

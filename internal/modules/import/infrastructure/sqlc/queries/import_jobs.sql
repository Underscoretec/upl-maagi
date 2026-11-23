-- Import module sqlc queries (GORM-exit). import.import_jobs is FORCE RLS;
-- every query runs tenant-scoped inside database.InTenantTx. The `version` column is
-- unused (domain Version is gorm:"-") so it is never read/written — it keeps its default.
-- The three jsonb columns are []byte here; the repo (un)marshals them to the domain types.

-- name: InsertImportJob :exec
INSERT INTO import.import_jobs (
    id, tenant_id, type, file_name, total_records, processed_records,
    successful_records, failed_records, skipped_records, status,
    validation_errors, error_details, started_at, completed_at, options,
    created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19
);

-- name: UpdateImportJob :exec
-- updated_at is bumped to NOW() (GORM autoUpdateTime parity); created_at is untouched.
UPDATE import.import_jobs SET
    type = $3, file_name = $4, total_records = $5, processed_records = $6,
    successful_records = $7, failed_records = $8, skipped_records = $9, status = $10,
    validation_errors = $11, error_details = $12, started_at = $13, completed_at = $14,
    options = $15, updated_at = NOW(), updated_by = $16
WHERE id = $1 AND tenant_id = $2;

-- name: GetImportJobByID :one
SELECT * FROM import.import_jobs
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteImportJob :execrows
DELETE FROM import.import_jobs WHERE id = $1 AND tenant_id = $2;

-- name: CountImportJobs :one
SELECT COUNT(*) FROM import.import_jobs WHERE tenant_id = $1;

-- name: ListImportJobs :many
-- Serves List (all filters), GetByStatus, and GetByType. Optional filters via narg;
-- limit NULL = all rows, offset defaults to 0.
SELECT * FROM import.import_jobs
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type'))
  AND (sqlc.narg('created_by')::uuid IS NULL OR created_by = sqlc.narg('created_by'))
  AND (sqlc.narg('date_from')::text IS NULL OR created_at >= sqlc.narg('date_from')::timestamp)
  AND (sqlc.narg('date_to')::text IS NULL OR created_at <= sqlc.narg('date_to')::timestamp)
ORDER BY created_at DESC
LIMIT sqlc.narg('lim')::int OFFSET sqlc.arg('off')::int;

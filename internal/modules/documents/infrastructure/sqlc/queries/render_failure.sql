-- Documents module — documents.render_failures.
-- FORCE RLS + tenant_isolation policy scope every row to the caller's tenant.
-- One row per document (kind + entity + variant) whose render job failed its last attempt.

-- name: UpsertRenderFailure :exec
INSERT INTO documents.render_failures (tenant_id, kind, entity_id, variant, label, error_code, attempts, failed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now())
ON CONFLICT (tenant_id, kind, entity_id, variant) DO UPDATE
SET label = EXCLUDED.label,
    error_code = EXCLUDED.error_code,
    attempts = EXCLUDED.attempts,
    failed_at = now(),
    retried_at = NULL;

-- name: DeleteRenderFailure :exec
DELETE FROM documents.render_failures
WHERE tenant_id = $1 AND kind = $2 AND entity_id = $3 AND variant = $4;

-- name: ListRenderFailures :many
SELECT * FROM documents.render_failures
WHERE tenant_id = $1
ORDER BY failed_at DESC
LIMIT $2;

-- name: FindRenderFailure :one
SELECT * FROM documents.render_failures
WHERE tenant_id = $1 AND id = $2;

-- name: MarkRenderFailureRetried :execrows
UPDATE documents.render_failures
SET retried_at = now()
WHERE tenant_id = $1 AND id = $2;

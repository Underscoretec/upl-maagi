-- name: CreateOcrJob :exec
-- Mirrors GORMJobStore.Create (status defaults to pending at the call site).
INSERT INTO ocr.ocr_jobs (
    id, tenant_id, file_id, document_type, status, provider, language,
    metadata, created_at, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetOcrJobByID :one
-- RLS scopes tenant; id lookup only (matches the GORM Where("id = ?").First()).
SELECT id, tenant_id, file_id, document_type, status, provider, language,
       latency_ms, cost_credits, result_json, error, metadata, created_at,
       finished_at, created_by
FROM ocr.ocr_jobs
WHERE id = $1;

-- name: UpdateOcrJobStatus :execrows
-- Mirrors GORMJobStore.UpdateStatus: sets status + error always; provider only
-- when non-empty (COALESCE(NULLIF($4,''), provider) keeps the existing provider
-- when the caller passes "").
UPDATE ocr.ocr_jobs
SET status = $2,
    error = $3,
    provider = COALESCE(NULLIF($4::text, ''), provider)
WHERE id = $1;

-- name: CompleteOcrJob :execrows
-- Mirrors GORMJobStore.Complete: status=completed + result_json + finished_at.
UPDATE ocr.ocr_jobs
SET status = 'completed',
    result_json = $2,
    finished_at = $3
WHERE id = $1;

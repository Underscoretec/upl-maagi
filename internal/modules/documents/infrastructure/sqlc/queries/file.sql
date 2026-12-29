-- Documents/files sub-module — storage.files.
-- FORCE RLS + tenant_isolation (tenant_id = app.current_tenant_id) scope every
-- row to the caller's tenant. Methods without a tenantID parameter resolve the
-- tenant from ctx (database.TenantFromContext) and open an InTenantTx, so RLS is
-- applied exactly as the GORM request path had it. `version` (AggregateRoot,
-- gorm:"-") is never written — it stays at its DB DEFAULT 1, mirroring GORM.
-- The four enum columns are mapped to Go string via sqlc overrides.

-- name: GetFileByID :one
-- Mirrors FileRepository.GetByID (id + not-deleted).
SELECT * FROM storage.files
WHERE id = $1 AND file_status <> $2;

-- name: GetFileByFileName :one
-- Mirrors FileRepository.GetByFileName.
SELECT * FROM storage.files
WHERE file_name = $1 AND file_status <> $2;

-- name: GetFilesByEntity :many
-- Mirrors FileRepository.GetByEntity.
SELECT * FROM storage.files
WHERE entity_type = $1 AND entity_id = $2 AND tenant_id = $3 AND file_status = $4
ORDER BY created_at DESC;

-- name: GetFilesByCategory :many
-- Mirrors FileRepository.GetByCategory.
SELECT * FROM storage.files
WHERE file_category = $1 AND tenant_id = $2 AND file_status = $3
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: GetFilesByUploader :many
-- Mirrors FileRepository.GetByUploader.
SELECT * FROM storage.files
WHERE uploaded_by = $1 AND tenant_id = $2 AND file_status = $3
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: GetExpiredFiles :many
-- Mirrors FileRepository.GetExpiredFiles (RLS scopes to the ctx tenant, exactly
-- as the GORM request path did).
SELECT * FROM storage.files
WHERE expires_at IS NOT NULL AND expires_at < $1 AND file_status = $2;

-- name: GetQuarantinedFiles :many
-- Mirrors FileRepository.GetQuarantinedFiles (deleted files for the tenant).
SELECT * FROM storage.files
WHERE tenant_id = $1 AND file_status = $2
ORDER BY created_at DESC;

-- name: GetFileTotalUsageStats :one
-- Mirrors FileRepository.GetUsageStatsByTenant step 1 (totals).
SELECT COUNT(*)::bigint AS total_files, COALESCE(SUM(file_size), 0)::bigint AS total_size
FROM storage.files
WHERE tenant_id = $1 AND file_status = $2;

-- name: GetFileUsageStatsByType :many
-- Mirrors FileRepository.GetUsageStatsByTenant step 2 (per file_type breakdown).
SELECT file_type, COUNT(*)::bigint AS count, COALESCE(SUM(file_size), 0)::bigint AS size
FROM storage.files
WHERE tenant_id = $1 AND file_status = $2
GROUP BY file_type;

-- name: CreateFile :exec
-- Mirrors FileRepository.Create (db.Create(file)). `version` is omitted
-- (gorm:"-"); zero timestamps are stamped now() in the mapper to reproduce
-- GORM's autoCreateTime.
INSERT INTO storage.files (
    id, tenant_id, original_name, file_name, file_size, mime_type, content_type,
    storage_provider, storage_path, storage_url, storage_bucket, object_key,
    etag, version_id, region, file_type, file_category, file_status,
    width, height, thumbnail_url, is_public, access_key, entity_type, entity_id,
    uploaded_by, uploaded_at, last_accessed_at, expires_at, is_scanned,
    scan_result, checksum, created_at, updated_at, created_by, updated_by,
    is_encrypted, encryption_iv, encryption_key_version, encryption_algorithm,
    original_file_size, security_classification, classification_reason,
    classification_set_by, classification_set_at, metadata, in_documents_hub
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24, $25,
    $26, $27, $28, $29, $30,
    $31, $32, $33, $34, $35, $36,
    $37, $38, $39, $40,
    $41, $42, $43,
    $44, $45, $46, $47
);

-- name: UpdateFile :execrows
-- Mirrors FileRepository.Update (db.Save(file); WHERE id, RLS scopes tenant).
-- Full-column SET minus the immutable id/created_at and the unwritten version.
-- updated_at is stamped now() in the mapper (GORM autoUpdateTime).
UPDATE storage.files
SET
    tenant_id = $2,
    original_name = $3,
    file_name = $4,
    file_size = $5,
    mime_type = $6,
    content_type = $7,
    storage_provider = $8,
    storage_path = $9,
    storage_url = $10,
    storage_bucket = $11,
    object_key = $12,
    etag = $13,
    version_id = $14,
    region = $15,
    file_type = $16,
    file_category = $17,
    file_status = $18,
    width = $19,
    height = $20,
    thumbnail_url = $21,
    is_public = $22,
    access_key = $23,
    entity_type = $24,
    entity_id = $25,
    uploaded_by = $26,
    uploaded_at = $27,
    last_accessed_at = $28,
    expires_at = $29,
    is_scanned = $30,
    scan_result = $31,
    checksum = $32,
    updated_at = $33,
    created_by = $34,
    updated_by = $35,
    is_encrypted = $36,
    encryption_iv = $37,
    encryption_key_version = $38,
    encryption_algorithm = $39,
    original_file_size = $40,
    security_classification = $41,
    classification_reason = $42,
    classification_set_by = $43,
    classification_set_at = $44,
    metadata = $45
WHERE id = $1;

-- name: SoftDeleteFile :execrows
-- Mirrors FileRepository.Delete (set file_status = deleted by id; RLS scopes tenant).
UPDATE storage.files
SET file_status = $2
WHERE id = $1;

-- name: HardDeleteFile :execrows
-- Mirrors FileRepository.HardDelete (Unscoped delete by id; RLS scopes tenant).
DELETE FROM storage.files
WHERE id = $1;

-- name: SearchFilesByTenant :many
-- One page of a tenant's active files: the Documents Hub's (files flagged
-- in_documents_hub), or one entity's files when entity_type is set; searched
-- by name
-- and by the people and places they concern (accent-insensitive, see
-- app.search_key), filtered by the type of the document a file is the PDF of,
-- sorted server-side. A generated PDF is named after its document number
-- (unique per tenant). type_mode '' keeps all files, 'in' keeps the PDFs of
-- documents of doc_types, 'other' keeps every file that is not one. The
-- document numbers are an uncorrelated subquery: hashed once per query (a
-- correlated EXISTS behind the OR priced the generic plan into JIT, 0.5 s).
SELECT f.* FROM storage.files f
WHERE f.tenant_id = sqlc.arg('tenant_id') AND f.file_status = sqlc.arg('file_status')
  AND (sqlc.arg('entity_type')::text = ''
       OR (f.entity_type = sqlc.arg('entity_type')::text AND f.entity_id = sqlc.narg('entity_id')::uuid)
       -- a prospect's files also include those of the lease it became (first invoice, receipt, ...)
       OR (sqlc.arg('entity_type')::text = 'prospect' AND f.entity_type = 'lease' AND f.entity_id IN (
            SELECT l.id FROM rental.leases l JOIN rental.renters r ON r.id = l.renter_id
            WHERE r.prospect_id = sqlc.narg('entity_id')::uuid)))
  AND (sqlc.arg('entity_type')::text <> '' OR f.in_documents_hub)
  AND (sqlc.arg('type_mode')::text = ''
       OR (sqlc.arg('type_mode')::text = 'in') = (
            regexp_replace(COALESCE(NULLIF(f.original_name, ''), f.file_name), '\.pdf$', '') IN (
                SELECT d.document_number FROM documents.documents d
                WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.document_type = ANY (sqlc.arg('doc_types')::text[]))))
  AND (sqlc.arg('query')::text = ''
       OR app.search_key(COALESCE(NULLIF(f.original_name, ''), f.file_name)) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'person_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'property_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'lease_number') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%')
ORDER BY
  CASE WHEN sqlc.arg('sort_by')::text = 'name' AND sqlc.arg('sort_asc')::boolean THEN f.file_name END ASC,
  CASE WHEN sqlc.arg('sort_by')::text = 'name' AND NOT sqlc.arg('sort_asc')::boolean THEN f.file_name END DESC,
  CASE WHEN sqlc.arg('sort_by')::text = 'size' AND sqlc.arg('sort_asc')::boolean THEN f.file_size END ASC,
  CASE WHEN sqlc.arg('sort_by')::text = 'size' AND NOT sqlc.arg('sort_asc')::boolean THEN f.file_size END DESC,
  CASE WHEN sqlc.arg('sort_by')::text = 'date' AND sqlc.arg('sort_asc')::boolean THEN f.created_at END ASC,
  f.created_at DESC, f.id DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: CountFilesByTenantSearch :one
-- Total behind SearchFilesByTenant (same filters).
SELECT count(*) FROM storage.files f
WHERE f.tenant_id = sqlc.arg('tenant_id') AND f.file_status = sqlc.arg('file_status')
  AND (sqlc.arg('entity_type')::text = ''
       OR (f.entity_type = sqlc.arg('entity_type')::text AND f.entity_id = sqlc.narg('entity_id')::uuid)
       -- a prospect's files also include those of the lease it became (first invoice, receipt, ...)
       OR (sqlc.arg('entity_type')::text = 'prospect' AND f.entity_type = 'lease' AND f.entity_id IN (
            SELECT l.id FROM rental.leases l JOIN rental.renters r ON r.id = l.renter_id
            WHERE r.prospect_id = sqlc.narg('entity_id')::uuid)))
  AND (sqlc.arg('entity_type')::text <> '' OR f.in_documents_hub)
  AND (sqlc.arg('type_mode')::text = ''
       OR (sqlc.arg('type_mode')::text = 'in') = (
            regexp_replace(COALESCE(NULLIF(f.original_name, ''), f.file_name), '\.pdf$', '') IN (
                SELECT d.document_number FROM documents.documents d
                WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.document_type = ANY (sqlc.arg('doc_types')::text[]))))
  AND (sqlc.arg('query')::text = ''
       OR app.search_key(COALESCE(NULLIF(f.original_name, ''), f.file_name)) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'person_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'property_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
       OR app.search_key(f.metadata->'entity_context'->>'lease_number') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%');

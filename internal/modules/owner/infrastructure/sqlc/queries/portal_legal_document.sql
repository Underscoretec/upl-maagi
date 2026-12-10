-- owner.legal_documents — portal legal-document CRUD + full-text search (sqlc).
-- RLS-forced; bound via RunInTenantTx/InTenantTx. metadata/tags jsonb →
-- json.RawMessage. The table has no created_by/updated_by columns (the domain
-- Entity fields are not persisted here). Dynamic list uses sqlc.narg + CASE sort.

-- name: GetLegalDocumentByID :one
SELECT id, owner_id, property_id, document_type, document_title,
       COALESCE(document_description,'') AS document_description, file_url,
       COALESCE(file_size,0) AS file_size, COALESCE(mime_type,'') AS mime_type,
       COALESCE(file_hash,'') AS file_hash, COALESCE(uploaded_at,now()) AS uploaded_at,
       uploaded_by, COALESCE(metadata,'{}'::jsonb) AS metadata, COALESCE(tags,'[]'::jsonb) AS tags,
       COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       tenant_id, COALESCE(version,1) AS version
FROM owner.legal_documents
WHERE id = $1 AND tenant_id = $2;

-- name: SearchLegalDocuments :many
SELECT id, owner_id, property_id, document_type, document_title,
       COALESCE(document_description,'') AS document_description, file_url,
       COALESCE(file_size,0) AS file_size, COALESCE(mime_type,'') AS mime_type,
       COALESCE(file_hash,'') AS file_hash, COALESCE(uploaded_at,now()) AS uploaded_at,
       uploaded_by, COALESCE(metadata,'{}'::jsonb) AS metadata, COALESCE(tags,'[]'::jsonb) AS tags,
       COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       tenant_id, COALESCE(version,1) AS version
FROM owner.legal_documents
WHERE tenant_id = $1 AND owner_id = $2
  AND to_tsvector('french'::regconfig, app.search_key((document_title)::text || ' ' || COALESCE(document_description, ''))) @@ plainto_tsquery('french'::regconfig, app.search_key(sqlc.arg('query')::text))
ORDER BY uploaded_at DESC
LIMIT 50;

-- name: CountLegalDocumentsByOwner :one
SELECT COUNT(*)
FROM owner.legal_documents
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('document_type')::text IS NULL OR document_type = sqlc.narg('document_type'))
  AND (sqlc.narg('uploaded_from')::timestamptz IS NULL OR uploaded_at >= sqlc.narg('uploaded_from'))
  AND (sqlc.narg('uploaded_to')::timestamptz IS NULL OR uploaded_at <= sqlc.narg('uploaded_to'));

-- name: ListLegalDocumentsByOwner :many
SELECT id, owner_id, property_id, document_type, document_title,
       COALESCE(document_description,'') AS document_description, file_url,
       COALESCE(file_size,0) AS file_size, COALESCE(mime_type,'') AS mime_type,
       COALESCE(file_hash,'') AS file_hash, COALESCE(uploaded_at,now()) AS uploaded_at,
       uploaded_by, COALESCE(metadata,'{}'::jsonb) AS metadata, COALESCE(tags,'[]'::jsonb) AS tags,
       COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       tenant_id, COALESCE(version,1) AS version
FROM owner.legal_documents
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('document_type')::text IS NULL OR document_type = sqlc.narg('document_type'))
  AND (sqlc.narg('uploaded_from')::timestamptz IS NULL OR uploaded_at >= sqlc.narg('uploaded_from'))
  AND (sqlc.narg('uploaded_to')::timestamptz IS NULL OR uploaded_at <= sqlc.narg('uploaded_to'))
ORDER BY
  CASE WHEN @sort_by::text = 'document_title' AND @sort_desc::bool     THEN document_title END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'document_title' AND NOT @sort_desc::bool THEN document_title END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'document_type'  AND @sort_desc::bool     THEN document_type END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'document_type'  AND NOT @sort_desc::bool THEN document_type END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at'     AND @sort_desc::bool     THEN created_at END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at'     AND NOT @sort_desc::bool THEN created_at END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'uploaded_at'    AND NOT @sort_desc::bool THEN uploaded_at END ASC NULLS LAST,
  uploaded_at DESC
LIMIT @lim OFFSET @off;

-- name: CreateLegalDocument :exec
INSERT INTO owner.legal_documents (
    id, owner_id, property_id, document_type, document_title, document_description,
    file_url, file_size, mime_type, file_hash, uploaded_at, uploaded_by,
    metadata, tags, created_at, updated_at, tenant_id, version
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18);

-- name: UpdateLegalDocument :execrows
UPDATE owner.legal_documents SET
    owner_id=$2, property_id=$3, document_type=$4, document_title=$5, document_description=$6,
    file_url=$7, file_size=$8, mime_type=$9, file_hash=$10, uploaded_at=$11, uploaded_by=$12,
    metadata=$13, tags=$14, updated_at=$15
WHERE id=$1 AND tenant_id=$16;

-- name: DeleteLegalDocument :execrows
DELETE FROM owner.legal_documents WHERE id = $1 AND tenant_id = $2;

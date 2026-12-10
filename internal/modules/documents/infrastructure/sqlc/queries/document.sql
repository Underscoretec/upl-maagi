-- Documents module — documents.documents.
-- RLS on the RunInTenantTx/InTenantTx connection scopes every row to the
-- caller's tenant; the explicit tenant_id predicates below mirror the GORM
-- path's `tenant_id = ?` (a redundant second layer over RLS, kept for parity).
-- The variable-shape List()/Count() are NOT sqlc queries — they build a dynamic
-- WHERE + whitelisted ORDER BY in the repo via raw pgx over
-- DocumentsDocument (see document_repository.go).

-- name: GetDocumentByID :one
-- Mirrors DocumentRepository.FindByID (id + tenant_id lookup).
SELECT * FROM documents.documents
WHERE id = $1 AND tenant_id = $2;

-- name: GetDocumentByNumber :one
-- Mirrors DocumentRepository.FindByNumber.
SELECT * FROM documents.documents
WHERE document_number = $1 AND tenant_id = $2;

-- name: FindLatestDocumentByRelatedEntity :one
-- Mirrors DocumentRepository.FindLatestByRelatedEntity: most-recent non-voided
-- document for (tenant, related_entity, document_type), created_at DESC.
SELECT * FROM documents.documents
WHERE tenant_id = $1
  AND related_entity = $2
  AND document_type = $3
  AND status <> $4
ORDER BY created_at DESC
LIMIT 1;

-- name: CreateDocument :exec
-- Mirrors DocumentRepository.Create (plain db.Create; the domain sets
-- created_at/updated_at/generated_at at construction, so GORM's
-- autoCreateTime/autoUpdateTime were no-ops — the values are written as-is).
INSERT INTO documents.documents (
    id, tenant_id, document_number, document_type, template_id, template_version,
    title, description, language, html_content, pdf_path, file_size_bytes,
    status, generated_at, sent_at, archived_at, related_entity, generated_by,
    created_at, updated_at, entity_context, current_revision
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22
);

-- name: UpdateDocument :execrows
-- Mirrors DocumentRepository.Update: full-column UPDATE (the aggregate is
-- loaded-then-modified, so every field is populated — same result GORM's
-- .Updates(&model) produced) except the immutable id/tenant_id/created_at.
-- WHERE id + tenant_id, matching the GORM path. updated_at is taken from the
-- aggregate (the domain lifecycle methods stamp it).
UPDATE documents.documents
SET
    document_number = $3,
    document_type = $4,
    template_id = $5,
    template_version = $6,
    title = $7,
    description = $8,
    language = $9,
    html_content = $10,
    pdf_path = $11,
    file_size_bytes = $12,
    status = $13,
    generated_at = $14,
    sent_at = $15,
    archived_at = $16,
    related_entity = $17,
    generated_by = $18,
    updated_at = $19,
    entity_context = $20,
    current_revision = $21
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteDocument :execrows
-- Mirrors DocumentRepository.Delete (hard delete by id + tenant_id).
DELETE FROM documents.documents
WHERE id = $1 AND tenant_id = $2;

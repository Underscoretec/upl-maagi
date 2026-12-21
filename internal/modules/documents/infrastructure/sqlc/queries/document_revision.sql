-- Documents module — documents.document_revisions.
-- One row per render of a document (see the document_revisions migration).
-- Bound to an InTenantTx connection, so RLS scopes every row to the caller's
-- tenant; the tenant_id predicates are a second layer, as in document.sql.

-- name: CreateDocumentRevision :exec
INSERT INTO documents.document_revisions (
    id, tenant_id, document_id, revision, status, reason,
    template_id, template_version_id, template_version, engine, renderer,
    branding_hash, render_input, pdf_path, pdf_sha256, pdf_size,
    failure_code, created_by, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14, $15, $16,
    $17, $18, $19, $20
);

-- name: ListDocumentRevisions :many
-- A document's revisions, newest first.
SELECT * FROM documents.document_revisions
WHERE tenant_id = $1 AND document_id = $2
ORDER BY revision DESC;

-- name: GetLatestDocumentRevision :one
SELECT * FROM documents.document_revisions
WHERE tenant_id = $1 AND document_id = $2
ORDER BY revision DESC
LIMIT 1;

-- name: GetDocumentRevision :one
SELECT * FROM documents.document_revisions
WHERE tenant_id = $1 AND id = $2;

-- name: FinishDocumentRevision :execrows
-- Records how a revision's render ended: ready with its PDF, or failed with a
-- code. Only a revision still rendering changes; once ready or failed it stays.
UPDATE documents.document_revisions
SET status = $3, renderer = $4, branding_hash = $5, pdf_path = $6,
    pdf_sha256 = $7, pdf_size = $8, failure_code = $9, updated_at = $10
WHERE tenant_id = $1 AND id = $2 AND status = 'rendering';

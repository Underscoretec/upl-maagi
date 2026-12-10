-- Documents module — documents.template_versions.
-- This table has NO tenant_id column and NO RLS policy (scoped via template_id
-- FK). The TemplateVersionRepository interface carries no tenantID, so the repo
-- runs these through an ambient tx (when inside a service unit-of-work) or a
-- RunInSystemTx (SET LOCAL ROLE, no tenant GUC) standalone — see the repo.
-- header_template/footer_template/published_by are not DB columns (the domain
-- carries them in-memory only); deprecated_at is a column the GORM path never
-- wrote (left to its NULL default), so it is omitted here too.

-- name: FindTemplateVersionByID :one
SELECT * FROM documents.template_versions
WHERE id = $1;

-- name: FindTemplateVersionsByTemplateID :many
SELECT * FROM documents.template_versions
WHERE template_id = $1
ORDER BY version_number DESC;

-- name: FindTemplateVersionByTemplateAndVersion :one
SELECT * FROM documents.template_versions
WHERE template_id = $1 AND version_number = $2;

-- name: GetLatestPublishedTemplateVersion :one
SELECT * FROM documents.template_versions
WHERE template_id = $1 AND status = 'published'
ORDER BY version_number DESC
LIMIT 1;

-- name: CreateTemplateVersion :exec
INSERT INTO documents.template_versions (
    id, template_id, version_number, html_template, css_content,
    changelog, status, published_at, created_at, created_by,
    engine
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11
);

-- name: UpdateTemplateVersion :execrows
-- Mirrors TemplateVersionRepository.Update (WHERE id; full-column SET minus the
-- immutable id/template_id/created_at).
UPDATE documents.template_versions
SET
    version_number = $2,
    html_template = $3,
    css_content = $4,
    changelog = $5,
    status = $6,
    published_at = $7,
    created_by = $8,
    engine = $9
WHERE id = $1;

-- name: DeleteTemplateVersion :execrows
-- Mirrors TemplateVersionRepository.Delete (drafts only).
DELETE FROM documents.template_versions
WHERE id = $1 AND status = 'draft';

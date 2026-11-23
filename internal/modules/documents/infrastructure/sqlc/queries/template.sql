-- Documents module — documents.templates.
-- The RLS policy (tenant_isolation) permits rows where
--   tenant_id = app.current_tenant() OR tenant_id = <system tenant> OR tenant_id IS NULL,
-- so under RunInTenantTx the caller sees its own + system templates, exactly as
-- the GORM path did. The explicit predicates below mirror the GORM queries.
-- List()/Count() are dynamic (variable WHERE + whitelisted ORDER BY) and live in
-- the repo as raw pgx over DocumentsTemplate.

-- name: FindTemplateByID :one
-- Mirrors TemplateRepository.FindByID: own tenant, system tenant, or legacy NULL.
SELECT * FROM documents.templates
WHERE id = $1
  AND (tenant_id = $2 OR tenant_id = $3 OR tenant_id IS NULL);

-- name: GetTenantDefaultTemplate :one
-- Mirrors TemplateRepository.GetDefault step 1 (tenant-specific default).
SELECT * FROM documents.templates
WHERE tenant_id = $1 AND document_type = $2 AND is_default = true AND is_active = true
LIMIT 1;

-- name: GetSystemDefaultTemplate :one
-- Mirrors TemplateRepository.GetDefault step 2 (system default; system tenant or legacy NULL).
SELECT * FROM documents.templates
WHERE (tenant_id = $1 OR tenant_id IS NULL)
  AND document_type = $2 AND is_default = true AND is_active = true
LIMIT 1;

-- name: GetTenantTemplateByVariant :one
-- Mirrors TemplateRepository.GetByVariant step 1 (tenant-specific variant).
SELECT * FROM documents.templates
WHERE tenant_id = $1 AND document_type = $2 AND variant = $3 AND is_active = true
LIMIT 1;

-- name: GetSystemTemplateByVariant :one
-- Mirrors TemplateRepository.GetByVariant step 2 (system variant; system tenant or legacy NULL).
SELECT * FROM documents.templates
WHERE (tenant_id = $1 OR tenant_id IS NULL)
  AND document_type = $2 AND variant = $3 AND is_active = true
LIMIT 1;

-- name: GetTemplateByIDAndTenant :one
-- Load step for SetAsDefault (tenant-scoped, non-system).
SELECT * FROM documents.templates
WHERE id = $1 AND tenant_id = $2;

-- name: CreateTemplate :exec
-- Mirrors TemplateRepository.Create's mapped column set. id/tenant_id may be the
-- system tenant for system templates; unmapped columns (e.g. logo defaults) rely
-- on their DB defaults exactly as the GORM insert did.
INSERT INTO documents.templates (
    id, tenant_id, document_type, name, description, category, variant,
    is_default, is_active, html_template, css_content, is_system_template,
    version_number, supported_languages, created_at, updated_at,
    created_by, updated_by, current_version_id, based_on_template_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19, $20
);

-- name: UpdateTemplate :execrows
-- Mirrors TemplateRepository.Update for a NON-system template (WHERE id + tenant_id).
-- Full-column SET minus immutable id/tenant_id/created_at/created_by.
UPDATE documents.templates
SET
    document_type = $3,
    name = $4,
    description = $5,
    category = $6,
    variant = $7,
    is_default = $8,
    is_active = $9,
    html_template = $10,
    css_content = $11,
    is_system_template = $12,
    version_number = $13,
    supported_languages = $14,
    updated_at = $15,
    updated_by = $16,
    current_version_id = $17,
    based_on_template_id = $18
WHERE id = $1 AND tenant_id = $2;

-- name: UpdateTemplateByID :execrows
-- Mirrors TemplateRepository.Update for a SYSTEM template (WHERE id only — the
-- GORM path drops the tenant filter when template.IsSystemTemplate is true).
UPDATE documents.templates
SET
    document_type = $2,
    name = $3,
    description = $4,
    category = $5,
    variant = $6,
    is_default = $7,
    is_active = $8,
    html_template = $9,
    css_content = $10,
    is_system_template = $11,
    version_number = $12,
    supported_languages = $13,
    updated_at = $14,
    updated_by = $15,
    current_version_id = $16,
    based_on_template_id = $17
WHERE id = $1;

-- name: UnsetOtherTemplateDefaults :exec
-- SetAsDefault step 2: clear is_default on the tenant's other templates of the
-- same document_type (mirrors the GORM unset).
UPDATE documents.templates
SET is_default = false, updated_by = $3
WHERE tenant_id = $1 AND document_type = $2 AND id <> $4 AND is_default = true;

-- name: SetTemplateAsDefault :exec
-- SetAsDefault step 3: mark the requested template default (tenant-scoped).
UPDATE documents.templates
SET is_default = true, updated_by = $3
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteTemplate :execrows
-- Mirrors TemplateRepository.Delete (cannot delete system templates).
DELETE FROM documents.templates
WHERE id = $1 AND tenant_id = $2 AND is_system_template = false;

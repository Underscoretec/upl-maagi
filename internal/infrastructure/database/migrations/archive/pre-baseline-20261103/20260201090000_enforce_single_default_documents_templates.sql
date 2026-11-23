-- +goose Up
-- +goose StatementBegin

-- Enforce: at most one default template per document_type
-- - For tenant templates: one per (tenant_id, document_type)
-- - For system templates (tenant_id IS NULL): one per (document_type)

-- 1) Cleanup: if multiple defaults exist, keep the most recently updated one.

WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY tenant_id, document_type
            ORDER BY updated_at DESC, created_at DESC, id DESC
        ) AS rn
    FROM documents_management.templates
    WHERE tenant_id IS NOT NULL AND is_default = true
)
UPDATE documents_management.templates t
SET is_default = false
FROM ranked r
WHERE t.id = r.id AND r.rn > 1;

WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY document_type
            ORDER BY updated_at DESC, created_at DESC, id DESC
        ) AS rn
    FROM documents_management.templates
    WHERE tenant_id IS NULL AND is_default = true
)
UPDATE documents_management.templates t
SET is_default = false
FROM ranked r
WHERE t.id = r.id AND r.rn > 1;

-- 2) Add unique partial indexes to enforce the invariant.

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_default_template_per_tenant_document_type
ON documents_management.templates(tenant_id, document_type)
WHERE tenant_id IS NOT NULL AND is_default = true;

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_default_system_template_per_document_type
ON documents_management.templates(document_type)
WHERE tenant_id IS NULL AND is_default = true;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS documents_management.idx_unique_default_template_per_tenant_document_type;
DROP INDEX IF EXISTS documents_management.idx_unique_default_system_template_per_document_type;

-- +goose StatementEnd

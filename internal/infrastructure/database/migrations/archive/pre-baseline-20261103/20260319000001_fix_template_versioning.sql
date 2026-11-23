-- Migration: Fix template versioning inconsistencies
-- Purpose: Correct version_number defaults and sync version counters to match
--          actual published template_versions records. Also migrates system
--          templates from NULL tenant_id to the system tenant ID and updates
--          the RLS isolation policy accordingly.
-- Date: 2026-03-19

-- +goose Up

-- 1. Fix column default: version_number should start at 0 (pre-publish state),
--    not 1, so the first published version correctly becomes version 1.
ALTER TABLE documents_management.templates
    ALTER COLUMN version_number SET DEFAULT 0;

-- 2. Fix v2 bug: templates that were incorrectly bumped to version 2 but have
--    only one actual version record should be corrected back to 1.
UPDATE documents_management.templates t
SET version_number = 1,
    updated_at     = NOW()
WHERE t.is_system_template = false
  AND t.version_number = 2
  AND (
      SELECT COUNT(*)
      FROM documents_management.template_versions tv
      WHERE tv.template_id = t.id
  ) = 1;

-- 3. Sync version_number to match the highest published version for each custom
--    template.  Uses DISTINCT ON to pick the latest published version per
--    template in a single pass.
UPDATE documents_management.templates t
SET version_number = sub.actual_version,
    updated_at     = NOW()
FROM (
    SELECT DISTINCT ON (tv.template_id)
           tv.template_id,
           tv.version_number AS actual_version
    FROM documents_management.template_versions tv
    WHERE tv.status = 'published'
    ORDER BY tv.template_id, tv.version_number DESC
) sub
WHERE t.id = sub.template_id
  AND t.is_system_template = false
  AND t.version_number != sub.actual_version;

-- 4. Sync current_version_id: for templates that have at least one published
--    version but no current_version_id set, point them at the latest published
--    version.
UPDATE documents_management.templates t
SET current_version_id = sub.version_id,
    updated_at         = NOW()
FROM (
    SELECT DISTINCT ON (tv.template_id)
           tv.template_id,
           tv.id AS version_id
    FROM documents_management.template_versions tv
    WHERE tv.status = 'published'
    ORDER BY tv.template_id, tv.version_number DESC
) sub
WHERE t.id = sub.template_id
  AND t.current_version_id IS NULL;

-- 5. Migrate system templates whose tenant_id is NULL to the system tenant so
--    that RLS policies can use a single, consistent tenant_id check.
UPDATE documents_management.templates
SET tenant_id  = '00000000-0000-0000-0000-000000000001',
    updated_at = NOW()
WHERE tenant_id IS NULL
  AND is_system_template = true;

-- 6. Update the tenant-isolation RLS policy so that system templates (owned by
--    the system tenant) are visible to all tenants, replacing the previous
--    tenant_id IS NULL check with an explicit system-tenant UUID match.
--    The existing policy is named "tenant_isolation" (from migration 20260318000006).
--    Uses app.current_tenant() which handles missing GUC gracefully (returns NULL).
DROP POLICY IF EXISTS tenant_isolation ON documents_management.templates;

CREATE POLICY tenant_isolation ON documents_management.templates
    FOR ALL
    USING  (tenant_id = app.current_tenant() OR tenant_id = '00000000-0000-0000-0000-000000000001'::uuid OR tenant_id IS NULL)
    WITH CHECK (tenant_id = app.current_tenant() OR tenant_id = '00000000-0000-0000-0000-000000000001'::uuid OR tenant_id IS NULL);

-- +goose Down

-- Reverse RLS policy to the previous behaviour (NULL = system template).
DROP POLICY IF EXISTS tenant_isolation ON documents_management.templates;

CREATE POLICY tenant_isolation ON documents_management.templates
    FOR ALL
    USING  (tenant_id = app.current_tenant() OR tenant_id IS NULL)
    WITH CHECK (tenant_id = app.current_tenant() OR tenant_id IS NULL);

-- Restore system templates to NULL tenant_id.
UPDATE documents_management.templates
SET tenant_id  = NULL,
    updated_at = NOW()
WHERE tenant_id = '00000000-0000-0000-0000-000000000001'
  AND is_system_template = true;

-- Restore column default to 1.
ALTER TABLE documents_management.templates
    ALTER COLUMN version_number SET DEFAULT 1;

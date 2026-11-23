-- Migration: Merge owner_statement_v3 as version 2 of owner_statement
-- Purpose: owner_statement_v3 was imported as a separate template but is actually
--          a newer version of owner_statement. This migration collapses them into
--          a single template with two versions (v1 = original, v2 = v3 content).
--          No-op in production (guarded by template ID existence check).
-- Date: 2026-03-19

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    v_owner_tmpl_id    UUID := '27ff4997-c8b7-411d-959d-a60d38a3c420';
    v_v3_tmpl_id       UUID := 'b0afc12a-0acb-4f2c-a45c-5bafb3bb38d8';
    v_new_version_id   UUID;
    v_v3_html          TEXT;
    v_v3_css           TEXT;
    v_v3_created_by    UUID;
    v_v3_tenant_id     UUID;
BEGIN
    -- Verify both templates exist
    IF NOT EXISTS (SELECT 1 FROM documents_management.templates WHERE id = v_owner_tmpl_id)
       OR NOT EXISTS (SELECT 1 FROM documents_management.templates WHERE id = v_v3_tmpl_id) THEN
        RAISE NOTICE 'owner_statement or owner_statement_v3 not found — skipping merge';
        RETURN;
    END IF;

    -- Get the content from owner_statement_v3's latest version
    SELECT tv.html_template, tv.css_content, tv.created_by
    INTO v_v3_html, v_v3_css, v_v3_created_by
    FROM documents_management.template_versions tv
    WHERE tv.template_id = v_v3_tmpl_id
    ORDER BY tv.version_number DESC
    LIMIT 1;

    -- If no version record exists, fall back to the template's own content
    IF v_v3_html IS NULL THEN
        SELECT t.html_template, t.css_content, t.created_by
        INTO v_v3_html, v_v3_css, v_v3_created_by
        FROM documents_management.templates t
        WHERE t.id = v_v3_tmpl_id;
    END IF;

    -- Create v2 record under the original owner_statement
    v_new_version_id := gen_random_uuid();

    INSERT INTO documents_management.template_versions (
        id, template_id, version_number,
        html_template, css_content,
        changelog, status, published_at,
        created_at, created_by
    ) VALUES (
        v_new_version_id, v_owner_tmpl_id, 2,
        v_v3_html, v_v3_css,
        'Migrated from owner_statement_v3 template',
        'published', NOW(),
        NOW(), v_v3_created_by
    );

    -- Unset default on owner_statement_v3 before deleting (unique index constraint)
    UPDATE documents_management.templates
    SET is_default = false, updated_at = NOW()
    WHERE id = v_v3_tmpl_id;

    -- Delete owner_statement_v3's version records
    DELETE FROM documents_management.template_versions
    WHERE template_id = v_v3_tmpl_id;

    -- Delete the owner_statement_v3 template
    DELETE FROM documents_management.templates
    WHERE id = v_v3_tmpl_id;

    -- Update owner_statement to point to v2 as active, set as default
    UPDATE documents_management.templates
    SET version_number    = 2,
        current_version_id = v_new_version_id,
        html_template      = v_v3_html,
        css_content        = v_v3_css,
        is_default         = true,
        updated_at         = NOW()
    WHERE id = v_owner_tmpl_id;

    RAISE NOTICE 'Merged owner_statement_v3 as v2 of owner_statement (version_id: %)', v_new_version_id;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
DECLARE
    v_owner_tmpl_id  UUID := '27ff4997-c8b7-411d-959d-a60d38a3c420';
    v_v3_tmpl_id     UUID := 'b0afc12a-0acb-4f2c-a45c-5bafb3bb38d8';
    v_v2_html        TEXT;
    v_v2_css         TEXT;
    v_v2_created_by  UUID;
    v_v2_version_id  UUID;
    v_tenant_id      UUID;
    v_v1_version_id  UUID;
BEGIN
    -- Get v2 content before removing it
    SELECT tv.id, tv.html_template, tv.css_content, tv.created_by
    INTO v_v2_version_id, v_v2_html, v_v2_css, v_v2_created_by
    FROM documents_management.template_versions tv
    WHERE tv.template_id = v_owner_tmpl_id AND tv.version_number = 2;

    IF v_v2_version_id IS NULL THEN
        RAISE NOTICE 'No v2 found for owner_statement — skipping rollback';
        RETURN;
    END IF;

    -- Get the tenant_id from owner_statement
    SELECT tenant_id INTO v_tenant_id
    FROM documents_management.templates WHERE id = v_owner_tmpl_id;

    -- Get v1 version ID to restore as active
    SELECT tv.id INTO v_v1_version_id
    FROM documents_management.template_versions tv
    WHERE tv.template_id = v_owner_tmpl_id AND tv.version_number = 1;

    -- Recreate owner_statement_v3 as separate template
    INSERT INTO documents_management.templates (
        id, tenant_id, document_type, name, description, category,
        html_template, css_content, is_system_template, is_default,
        is_active, version_number, created_at, updated_at, created_by
    ) VALUES (
        v_v3_tmpl_id, v_tenant_id, 'statement', 'owner_statement_v3',
        'Owner statement v3', 'Financial',
        v_v2_html, v_v2_css, false, true, true, 1,
        NOW(), NOW(), v_v2_created_by
    );

    -- Create version record for the restored template
    INSERT INTO documents_management.template_versions (
        id, template_id, version_number,
        html_template, css_content,
        changelog, status, published_at,
        created_at, created_by
    ) VALUES (
        gen_random_uuid(), v_v3_tmpl_id, 1,
        v_v2_html, v_v2_css,
        'Restored from owner_statement v2 during migration rollback',
        'published', NOW(),
        NOW(), v_v2_created_by
    );

    -- Remove v2 from owner_statement
    DELETE FROM documents_management.template_versions
    WHERE id = v_v2_version_id;

    -- Revert owner_statement to v1
    UPDATE documents_management.templates
    SET version_number     = 1,
        current_version_id = v_v1_version_id,
        is_default         = false,
        updated_at         = NOW()
    WHERE id = v_owner_tmpl_id;

    RAISE NOTICE 'Restored owner_statement_v3 as separate template';
END $$;
-- +goose StatementEnd

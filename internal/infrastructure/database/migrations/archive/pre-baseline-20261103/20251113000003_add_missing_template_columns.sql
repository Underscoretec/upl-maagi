-- +goose Up
-- Add missing columns to templates table for Documents Module

-- Add based_on_template_id column for template cloning
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS based_on_template_id UUID REFERENCES documents_management.templates(id) ON DELETE SET NULL;

-- Add category column for template categorization
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS category VARCHAR(100);

-- Add is_system_template flag
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS is_system_template BOOLEAN DEFAULT false;

-- Add supported_languages as TEXT array for i18n support
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS supported_languages TEXT[] DEFAULT ARRAY['en']::TEXT[];

-- Add updated_by for audit trail
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Add current_version_id to track the active version
ALTER TABLE documents_management.templates ADD COLUMN IF NOT EXISTS current_version_id UUID REFERENCES documents_management.template_versions(id) ON DELETE SET NULL;

-- Rename current_version to version_number (code expects version_number)
ALTER TABLE documents_management.templates RENAME COLUMN current_version TO version_number;

-- Add indexes for new columns
CREATE INDEX IF NOT EXISTS idx_templates_based_on ON documents_management.templates(based_on_template_id) WHERE based_on_template_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_templates_category ON documents_management.templates(category) WHERE category IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_templates_system ON documents_management.templates(is_system_template) WHERE is_system_template = true;

-- Rename columns to match domain model naming (handlebars_template -> html_template, css_styles -> css_content)
ALTER TABLE documents_management.templates RENAME COLUMN handlebars_template TO html_template;
ALTER TABLE documents_management.templates RENAME COLUMN css_styles TO css_content;

-- Update template_versions table columns to match
ALTER TABLE documents_management.template_versions RENAME COLUMN handlebars_template TO html_template;
ALTER TABLE documents_management.template_versions RENAME COLUMN css_styles TO css_content;

-- Comments for documentation
COMMENT ON COLUMN documents_management.templates.based_on_template_id IS 'Reference to the template this was cloned from';
COMMENT ON COLUMN documents_management.templates.category IS 'Template category (e.g., default, luxury, budget)';
COMMENT ON COLUMN documents_management.templates.is_system_template IS 'Read-only system template flag';
COMMENT ON COLUMN documents_management.templates.supported_languages IS 'Array of supported language codes (ISO 639-1)';
COMMENT ON COLUMN documents_management.templates.current_version_id IS 'Reference to the currently active template version';
COMMENT ON COLUMN documents_management.templates.version_number IS 'Current version number of the template';

-- +goose Down
-- Remove added columns and indexes

DROP INDEX IF EXISTS documents_management.idx_templates_system;
DROP INDEX IF EXISTS documents_management.idx_templates_category;
DROP INDEX IF EXISTS documents_management.idx_templates_based_on;

ALTER TABLE documents_management.template_versions RENAME COLUMN css_content TO css_styles;
ALTER TABLE documents_management.template_versions RENAME COLUMN html_template TO handlebars_template;

ALTER TABLE documents_management.templates RENAME COLUMN css_content TO css_styles;
ALTER TABLE documents_management.templates RENAME COLUMN html_template TO handlebars_template;

ALTER TABLE documents_management.templates RENAME COLUMN version_number TO current_version;

ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS current_version_id;
ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS updated_by;
ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS supported_languages;
ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS is_system_template;
ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS category;
ALTER TABLE documents_management.templates DROP COLUMN IF EXISTS based_on_template_id;


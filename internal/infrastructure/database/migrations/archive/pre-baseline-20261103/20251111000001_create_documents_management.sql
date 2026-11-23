-- +goose Up

-- +goose StatementBegin

-- Migration: Create Documents Management Module
-- Date: 2025-11-11
-- Description: Creates comprehensive documents management system with templates, versioning, and branding

-- Create documents_management schema
CREATE SCHEMA IF NOT EXISTS documents_management;

-- Documents table
CREATE TABLE documents_management.documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    document_number VARCHAR(50) NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    template_id UUID NOT NULL,
    template_version INT NOT NULL,

    -- Metadata
    title VARCHAR(255),
    description TEXT,
    language VARCHAR(5) DEFAULT 'en',

    -- Content
    html_content TEXT,
    pdf_path VARCHAR(500),
    file_size_bytes BIGINT,

    -- Status
    status VARCHAR(20) DEFAULT 'generated',
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    sent_at TIMESTAMP,
    archived_at TIMESTAMP,

    -- Relationships
    related_entity VARCHAR(100),
    generated_by UUID NOT NULL,

    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(tenant_id, document_number)
);

-- Indexes for documents table
CREATE INDEX idx_documents_tenant ON documents_management.documents(tenant_id);
CREATE INDEX idx_documents_type ON documents_management.documents(document_type);
CREATE INDEX idx_documents_status ON documents_management.documents(status);
CREATE INDEX idx_documents_related ON documents_management.documents(related_entity);
CREATE INDEX idx_documents_generated_at ON documents_management.documents(generated_at DESC);
CREATE INDEX idx_documents_template ON documents_management.documents(template_id);

-- Templates table
CREATE TABLE documents_management.templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    name VARCHAR(255) NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    description TEXT,
    
    -- Template content
    handlebars_template TEXT NOT NULL,
    css_styles TEXT,
    
    -- Current version tracking
    current_version INT DEFAULT 1,
    is_default BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    UNIQUE(tenant_id, name)
);

-- Indexes for templates table
CREATE INDEX idx_templates_tenant ON documents_management.templates(tenant_id);
CREATE INDEX idx_templates_type ON documents_management.templates(document_type);
CREATE INDEX idx_templates_default ON documents_management.templates(is_default) WHERE is_default = true;
CREATE INDEX idx_templates_active ON documents_management.templates(is_active) WHERE is_active = true;

-- Template versions table
CREATE TABLE documents_management.template_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES documents_management.templates(id) ON DELETE CASCADE,
    version_number INT NOT NULL,
    
    -- Version content
    handlebars_template TEXT NOT NULL,
    css_styles TEXT,
    changelog TEXT,
    
    -- Version metadata
    status VARCHAR(20) DEFAULT 'active',
    published_at TIMESTAMP,
    deprecated_at TIMESTAMP,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    UNIQUE(template_id, version_number)
);

-- Indexes for template_versions table
CREATE INDEX idx_template_versions_template ON documents_management.template_versions(template_id);
CREATE INDEX idx_template_versions_status ON documents_management.template_versions(status);

-- Brand settings table
CREATE TABLE documents_management.brand_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE,
    
    -- Company information
    company_name VARCHAR(255),
    company_tagline VARCHAR(255),
    company_email VARCHAR(255),
    company_phone VARCHAR(50),
    company_website VARCHAR(255),
    company_address TEXT,
    tax_id VARCHAR(100),
    
    -- Visual branding
    primary_color VARCHAR(7),
    secondary_color VARCHAR(7),
    logo_url VARCHAR(500),
    logo_position VARCHAR(20) DEFAULT 'left',
    
    -- Footer configuration
    footer_text TEXT,
    show_page_numbers BOOLEAN DEFAULT true,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by UUID NOT NULL
);

-- Index for brand_settings table
CREATE INDEX idx_brand_settings_tenant ON documents_management.brand_settings(tenant_id);

-- Template variables table
CREATE TABLE documents_management.template_variables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES documents_management.templates(id) ON DELETE CASCADE,
    
    -- Variable definition
    variable_name VARCHAR(100) NOT NULL,
    variable_type VARCHAR(50) NOT NULL,
    description TEXT,
    is_required BOOLEAN DEFAULT false,
    default_value TEXT,
    
    -- Validation
    validation_rules JSONB,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(template_id, variable_name)
);

-- Indexes for template_variables table
CREATE INDEX idx_template_variables_template ON documents_management.template_variables(template_id);
CREATE INDEX idx_template_variables_required ON documents_management.template_variables(is_required) WHERE is_required = true;

-- Document sequences table (for auto-incrementing document numbers per tenant)
CREATE TABLE documents_management.document_sequences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    prefix VARCHAR(20),
    current_number INT DEFAULT 0,
    padding_length INT DEFAULT 6,
    
    -- Audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(tenant_id, document_type, prefix)
);

-- Indexes for document_sequences table
CREATE INDEX idx_document_sequences_tenant ON documents_management.document_sequences(tenant_id);
CREATE INDEX idx_document_sequences_type ON documents_management.document_sequences(document_type);

-- Create function for updating updated_at timestamps
CREATE OR REPLACE FUNCTION documents_management.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for updated_at columns
CREATE TRIGGER update_documents_updated_at
    BEFORE UPDATE ON documents_management.documents
    FOR EACH ROW
    EXECUTE FUNCTION documents_management.update_updated_at_column();

CREATE TRIGGER update_templates_updated_at
    BEFORE UPDATE ON documents_management.templates
    FOR EACH ROW
    EXECUTE FUNCTION documents_management.update_updated_at_column();

CREATE TRIGGER update_brand_settings_updated_at
    BEFORE UPDATE ON documents_management.brand_settings
    FOR EACH ROW
    EXECUTE FUNCTION documents_management.update_updated_at_column();

CREATE TRIGGER update_document_sequences_updated_at
    BEFORE UPDATE ON documents_management.document_sequences
    FOR EACH ROW
    EXECUTE FUNCTION documents_management.update_updated_at_column();

-- Add comments for documentation
COMMENT ON SCHEMA documents_management IS 'Documents management module for multi-tenant document generation with templates and versioning';
COMMENT ON TABLE documents_management.documents IS 'Stores generated documents (invoices, leases, contracts, etc.)';
COMMENT ON TABLE documents_management.templates IS 'Document templates with versioning support';
COMMENT ON TABLE documents_management.template_versions IS 'Version history for templates';
COMMENT ON TABLE documents_management.brand_settings IS 'Per-tenant branding configuration';
COMMENT ON TABLE documents_management.template_variables IS 'Variable definitions for templates';
COMMENT ON TABLE documents_management.document_sequences IS 'Manages auto-incrementing document numbers per tenant';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop tables in reverse order
DROP TABLE IF EXISTS documents_management.document_sequences;
DROP TABLE IF EXISTS documents_management.template_variables;
DROP TABLE IF EXISTS documents_management.brand_settings;
DROP TABLE IF EXISTS documents_management.template_versions;
DROP TABLE IF EXISTS documents_management.templates;
DROP TABLE IF EXISTS documents_management.documents;

-- Drop function
DROP FUNCTION IF EXISTS documents_management.update_updated_at_column();

-- Drop schema
DROP SCHEMA IF EXISTS documents_management CASCADE;

-- +goose StatementEnd

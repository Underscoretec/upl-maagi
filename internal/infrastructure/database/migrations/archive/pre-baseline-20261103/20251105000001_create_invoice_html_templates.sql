-- +goose Up
-- +goose StatementBegin

-- Create or ensure the update_updated_at_column function exists
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create invoice HTML templates table
CREATE TABLE financial.invoice_html_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Template details
    name VARCHAR(255) NOT NULL,
    description TEXT,
    html_content TEXT NOT NULL,
    
    -- Template metadata
    category VARCHAR(50) DEFAULT 'invoice' CHECK (category IN ('invoice', 'receipt', 'quote', 'estimate', 'credit_note')),
    is_active BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false,
    
    -- File storage reference (if template is stored in file storage)
    file_storage_id UUID,
    file_storage_path VARCHAR(500),
    
    -- Template configuration
    config JSONB DEFAULT '{}', -- Can store additional config like page size, orientation, etc.
    
    -- Preview data
    preview_data JSONB DEFAULT '{}', -- Sample data for template preview
    
    -- Usage tracking
    usage_count INTEGER DEFAULT 0,
    last_used_at TIMESTAMP WITH TIME ZONE,
    
    -- Timestamps and audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints (minimal to avoid dependency issues)
    CONSTRAINT unique_template_name_per_tenant UNIQUE (tenant_id, name, deleted_at)
);

-- Create a unique partial index to ensure only one default template per tenant/category
-- This enforces the business rule at the database level without using a CHECK constraint with subquery
CREATE UNIQUE INDEX idx_unique_default_template_per_tenant_category 
ON financial.invoice_html_templates(tenant_id, category) 
WHERE is_default = true AND deleted_at IS NULL;

-- Create indexes
CREATE INDEX idx_invoice_html_templates_tenant_id ON financial.invoice_html_templates(tenant_id);
CREATE INDEX idx_invoice_html_templates_category ON financial.invoice_html_templates(category);
CREATE INDEX idx_invoice_html_templates_is_active ON financial.invoice_html_templates(is_active);
CREATE INDEX idx_invoice_html_templates_is_default ON financial.invoice_html_templates(is_default);
CREATE INDEX idx_invoice_html_templates_created_by ON financial.invoice_html_templates(created_by);
CREATE INDEX idx_invoice_html_templates_deleted_at ON financial.invoice_html_templates(deleted_at);
CREATE INDEX idx_invoice_html_templates_file_storage_id ON financial.invoice_html_templates(file_storage_id);

-- Create trigger for updated_at
CREATE TRIGGER update_invoice_html_templates_updated_at
    BEFORE UPDATE ON financial.invoice_html_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Note: Default template will be seeded from application code after first user/tenant is created

-- Add comments
COMMENT ON TABLE financial.invoice_html_templates IS 'Stores custom HTML templates for invoice PDF generation with chromedp';
COMMENT ON COLUMN financial.invoice_html_templates.html_content IS 'Full HTML template content with Go template syntax for dynamic data';
COMMENT ON COLUMN financial.invoice_html_templates.config IS 'PDF generation configuration (page size, orientation, margins, etc.)';
COMMENT ON COLUMN financial.invoice_html_templates.preview_data IS 'Sample data for template preview and testing';
COMMENT ON COLUMN financial.invoice_html_templates.file_storage_id IS 'Reference to files table if template is stored in file storage';
COMMENT ON COLUMN financial.invoice_html_templates.usage_count IS 'Number of times this template has been used to generate invoices';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS update_invoice_html_templates_updated_at ON financial.invoice_html_templates;
DROP TABLE IF EXISTS financial.invoice_html_templates;

-- +goose StatementEnd

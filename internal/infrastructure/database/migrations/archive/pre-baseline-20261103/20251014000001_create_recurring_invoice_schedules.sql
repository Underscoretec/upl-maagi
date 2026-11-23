-- +goose Up
-- +goose StatementBegin

-- Create recurring invoice schedules table first
CREATE TABLE financial.recurring_invoice_schedules (
    -- Primary key and tenant isolation
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Schedule identification
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Client information
    client_id UUID NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    client_email VARCHAR(255),
    client_phone VARCHAR(50),
    
    -- Invoice template details
    invoice_title VARCHAR(255) NOT NULL,
    invoice_description TEXT,
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Schedule configuration
    frequency VARCHAR(50) NOT NULL CHECK (frequency IN ('weekly', 'biweekly', 'monthly', 'quarterly', 'semiannual', 'annually')),
    interval_value INTEGER NOT NULL DEFAULT 1, -- Every X frequencies
    start_date DATE NOT NULL,
    end_date DATE,
    next_generation_date TIMESTAMP WITH TIME ZONE NOT NULL,
    
    -- Invoice generation settings
    days_in_advance INTEGER DEFAULT 0, -- Generate X days before due
    due_days_offset INTEGER DEFAULT 30, -- Invoice due X days after generation
    auto_send BOOLEAN DEFAULT FALSE,
    
    -- Status and limits
    status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'completed', 'cancelled')),
    max_occurrences INTEGER, -- Null = unlimited
    current_occurrence INTEGER DEFAULT 0,
    
    -- Related entities
    property_id UUID,
    contract_id UUID,
    project_id UUID,
    
    -- Invoice line items template (JSON array of InvoiceItemTemplate)
    items_template JSONB DEFAULT '[]',
    
    -- Tax and payment settings
    tax_rate DECIMAL(5, 2) DEFAULT 0,
    payment_terms TEXT,
    payment_methods JSONB DEFAULT '[]',
    
    -- Template and branding
    template VARCHAR(100),
    language VARCHAR(10) DEFAULT 'fr',
    notes TEXT,
    terms TEXT,
    
    -- Generation tracking
    last_generated_at TIMESTAMP WITH TIME ZONE,
    last_invoice_id UUID,
    total_generated INTEGER DEFAULT 0,
    
    -- Error tracking
    last_error TEXT,
    failure_count INTEGER DEFAULT 0,
    
    -- Metadata and tags
    tags JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps and audit fields (following shared domain pattern)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    
    -- Foreign key constraints
    CONSTRAINT fk_recurring_schedules_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_recurring_schedules_client FOREIGN KEY (client_id) REFERENCES user_management.users(id) ON DELETE CASCADE,
    CONSTRAINT fk_recurring_schedules_property FOREIGN KEY (property_id) REFERENCES property.properties(id) ON DELETE SET NULL,
    CONSTRAINT fk_recurring_schedules_created_by FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_recurring_schedules_updated_by FOREIGN KEY (updated_by) REFERENCES user_management.users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_recurring_schedules_last_invoice FOREIGN KEY (last_invoice_id) REFERENCES financial.invoices(id) ON DELETE SET NULL
);

-- Create indexes for performance
CREATE INDEX idx_recurring_schedules_tenant_id ON financial.recurring_invoice_schedules(tenant_id);
CREATE INDEX idx_recurring_schedules_client_id ON financial.recurring_invoice_schedules(client_id);
CREATE INDEX idx_recurring_schedules_property_id ON financial.recurring_invoice_schedules(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_recurring_schedules_status ON financial.recurring_invoice_schedules(status);
CREATE INDEX idx_recurring_schedules_frequency ON financial.recurring_invoice_schedules(frequency);
CREATE INDEX idx_recurring_schedules_next_generation ON financial.recurring_invoice_schedules(next_generation_date) WHERE status = 'active';
CREATE INDEX idx_recurring_schedules_created_at ON financial.recurring_invoice_schedules(created_at);
CREATE INDEX idx_recurring_schedules_deleted_at ON financial.recurring_invoice_schedules(deleted_at) WHERE deleted_at IS NOT NULL;

-- Add recurring schedule fields to invoices table
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS recurring_schedule_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS schedule_occurrence INTEGER DEFAULT NULL;

-- Add foreign key constraint to invoices table
ALTER TABLE financial.invoices ADD CONSTRAINT fk_invoices_recurring_schedule 
    FOREIGN KEY (recurring_schedule_id) REFERENCES financial.recurring_invoice_schedules(id) ON DELETE SET NULL;

-- Create indexes on invoices table for recurring schedule relationships
CREATE INDEX idx_invoices_recurring_schedule_id ON financial.invoices(recurring_schedule_id) WHERE recurring_schedule_id IS NOT NULL;
CREATE INDEX idx_invoices_schedule_occurrence ON financial.invoices(schedule_occurrence) WHERE schedule_occurrence IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes from invoices table
DROP INDEX IF EXISTS financial.idx_invoices_schedule_occurrence;
DROP INDEX IF EXISTS financial.idx_invoices_recurring_schedule_id;

-- Remove foreign key constraint and columns from invoices table
ALTER TABLE financial.invoices DROP CONSTRAINT IF EXISTS fk_invoices_recurring_schedule;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS schedule_occurrence;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS recurring_schedule_id;

-- Drop indexes on recurring schedules table
DROP INDEX IF EXISTS financial.idx_recurring_schedules_deleted_at;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_created_at;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_next_generation;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_frequency;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_status;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_property_id;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_client_id;
DROP INDEX IF EXISTS financial.idx_recurring_schedules_tenant_id;

-- Drop recurring invoice schedules table
DROP TABLE IF EXISTS financial.recurring_invoice_schedules;

-- +goose StatementEnd

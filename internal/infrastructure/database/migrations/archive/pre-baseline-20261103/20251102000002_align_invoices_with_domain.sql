-- +goose Up
-- +goose StatementBegin

-- First, add missing columns to align with the Invoice domain model

-- Add missing aggregate root fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS external_id VARCHAR(255);

-- Add missing invoice fields that domain model expects
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS title VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_name VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_email VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_phone VARCHAR(50);

-- Add embedded address fields for client
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_street VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_city VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_region VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_postal_code VARCHAR(50);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS client_country VARCHAR(100);

-- Add embedded address fields for billing
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_street VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_city VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_region VARCHAR(255);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_postal_code VARCHAR(50);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS billing_country VARCHAR(100);

-- Add JSON fields for Money types (domain model uses JSON for Money)
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS subtotal_amount JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tax_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS discount_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS total_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS paid_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS outstanding_amount JSONB DEFAULT '{"amount":0,"currency":"XOF"}';

-- Add status history as JSONB
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS status_history JSONB DEFAULT '[]';

-- Add date fields that domain model expects
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS sent_date TIMESTAMP WITH TIME ZONE;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS cancelled_date TIMESTAMP WITH TIME ZONE;

-- Add relationship fields for recurring schedules
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS contract_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS project_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS recurring_schedule_id UUID;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS schedule_occurrence INTEGER;

-- Add payment and tax fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS payments JSONB DEFAULT '[]';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS payment_methods JSONB DEFAULT '[]';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tax_rate DECIMAL(5,2) DEFAULT 0;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tax_type VARCHAR(100);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tax_registration VARCHAR(255);

-- Add template and communication fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS template VARCHAR(100);
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS language VARCHAR(10) DEFAULT 'fr';
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS terms TEXT;

-- Add reminder fields
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS reminders_sent INTEGER DEFAULT 0;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS last_reminder_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS next_reminder_at TIMESTAMP WITH TIME ZONE;

-- Add tags
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS tags JSONB DEFAULT '[]';

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_invoices_version ON financial.invoices(version);
CREATE INDEX IF NOT EXISTS idx_invoices_external_id ON financial.invoices(external_id) WHERE external_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_client_id ON financial.invoices(client_id) WHERE client_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_recurring_schedule_id ON financial.invoices(recurring_schedule_id) WHERE recurring_schedule_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_contract_id ON financial.invoices(contract_id) WHERE contract_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_project_id ON financial.invoices(project_id) WHERE project_id IS NOT NULL;

-- Add foreign key constraints for new relationships (with proper error handling)
DO $$
BEGIN
    -- Add client foreign key constraint if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoices_client'
    ) THEN
        ALTER TABLE financial.invoices ADD CONSTRAINT fk_invoices_client 
            FOREIGN KEY (client_id) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;

    -- Add recurring schedule foreign key constraint if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoices_recurring_schedule'
    ) THEN
        ALTER TABLE financial.invoices ADD CONSTRAINT fk_invoices_recurring_schedule 
            FOREIGN KEY (recurring_schedule_id) REFERENCES financial.recurring_invoice_schedules(id) ON DELETE SET NULL;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove foreign key constraints
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_invoices_recurring_schedule') THEN
        ALTER TABLE financial.invoices DROP CONSTRAINT fk_invoices_recurring_schedule;
    END IF;
    
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_invoices_client') THEN
        ALTER TABLE financial.invoices DROP CONSTRAINT fk_invoices_client;
    END IF;
END $$;

-- Remove indexes
DROP INDEX IF EXISTS financial.idx_invoices_project_id;
DROP INDEX IF EXISTS financial.idx_invoices_contract_id;
DROP INDEX IF EXISTS financial.idx_invoices_recurring_schedule_id;
DROP INDEX IF EXISTS financial.idx_invoices_client_id;
DROP INDEX IF EXISTS financial.idx_invoices_external_id;
DROP INDEX IF EXISTS financial.idx_invoices_version;

-- Remove added columns
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS tags;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS next_reminder_at;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS last_reminder_at;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS reminders_sent;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS terms;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS language;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS template;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS tax_registration;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS tax_type;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS tax_rate;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS payment_methods;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS payments;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS schedule_occurrence;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS recurring_schedule_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS project_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS contract_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS cancelled_date;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS sent_date;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS status_history;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS outstanding_amount;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS paid_amount_json;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS total_amount_json;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS discount_amount_json;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS tax_amount_json;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS subtotal_amount;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS billing_country;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS billing_postal_code;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS billing_region;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS billing_city;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS billing_street;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_country;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_postal_code;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_region;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_city;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_street;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_phone;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_email;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_name;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS client_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS title;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS external_id;
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS version;

-- +goose StatementEnd
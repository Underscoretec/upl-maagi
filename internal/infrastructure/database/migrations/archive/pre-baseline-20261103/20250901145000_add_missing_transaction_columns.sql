-- +goose Up
-- Add missing columns to financial.transactions table to match domain model

-- Add commission and agent-related columns
ALTER TABLE financial.transactions 
ADD COLUMN IF NOT EXISTS commission_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2) DEFAULT 0.0,
ADD COLUMN IF NOT EXISTS commission_status VARCHAR(50) DEFAULT 'pending',
ADD COLUMN IF NOT EXISTS commission_due_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS commission_paid_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS commission_payment_id UUID;

-- Add client and agent information
ALTER TABLE financial.transactions 
ADD COLUMN IF NOT EXISTS client_id UUID,
ADD COLUMN IF NOT EXISTS client_name VARCHAR(255),
ADD COLUMN IF NOT EXISTS agent_id UUID,
ADD COLUMN IF NOT EXISTS agent_name VARCHAR(255);

-- Add property information if not exists
ALTER TABLE financial.transactions 
ADD COLUMN IF NOT EXISTS property_title VARCHAR(500);

-- Add additional amount fields as JSON
ALTER TABLE financial.transactions 
ADD COLUMN IF NOT EXISTS tax_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}',
ADD COLUMN IF NOT EXISTS net_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';

-- Add status history and other missing fields
ALTER TABLE financial.transactions 
ADD COLUMN IF NOT EXISTS status_history JSONB DEFAULT '[]',
ADD COLUMN IF NOT EXISTS effective_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS external_reference VARCHAR(255),
ADD COLUMN IF NOT EXISTS source VARCHAR(50) DEFAULT 'manual',
ADD COLUMN IF NOT EXISTS approved_by UUID,
ADD COLUMN IF NOT EXISTS approved_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS notes TEXT,
ADD COLUMN IF NOT EXISTS tags JSONB DEFAULT '[]';

-- For now, keep the existing numeric amount column and add commission_amount as JSONB
-- We'll handle the repository queries to work with both formats

-- Set default values for existing records (add this after adding columns)
UPDATE financial.transactions 
SET commission_amount = '{"amount": 0, "currency": "XOF"}'::jsonb
WHERE commission_amount IS NULL;

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_transactions_commission_status ON financial.transactions(commission_status);
CREATE INDEX IF NOT EXISTS idx_transactions_client_id ON financial.transactions(client_id);
CREATE INDEX IF NOT EXISTS idx_transactions_agent_id ON financial.transactions(agent_id);
CREATE INDEX IF NOT EXISTS idx_transactions_effective_date ON financial.transactions(effective_date);

-- Add foreign key constraints if the related tables exist
-- (Skipping foreign key constraints to avoid migration failures if referenced tables don't exist)

-- +goose Down
-- Remove added columns in reverse order
ALTER TABLE financial.transactions 
DROP COLUMN IF EXISTS tags,
DROP COLUMN IF EXISTS notes,
DROP COLUMN IF EXISTS approved_at,
DROP COLUMN IF EXISTS approved_by,
DROP COLUMN IF EXISTS source,
DROP COLUMN IF EXISTS external_reference,
DROP COLUMN IF EXISTS cancelled_at,
DROP COLUMN IF EXISTS completed_at,
DROP COLUMN IF EXISTS effective_date,
DROP COLUMN IF EXISTS status_history,
DROP COLUMN IF EXISTS net_amount,
DROP COLUMN IF EXISTS tax_amount,
DROP COLUMN IF EXISTS property_title,
DROP COLUMN IF EXISTS agent_name,
DROP COLUMN IF EXISTS agent_id,
DROP COLUMN IF EXISTS client_name,
DROP COLUMN IF EXISTS client_id,
DROP COLUMN IF EXISTS commission_payment_id,
DROP COLUMN IF EXISTS commission_paid_date,
DROP COLUMN IF EXISTS commission_due_date,
DROP COLUMN IF EXISTS commission_status,
DROP COLUMN IF EXISTS commission_rate,
DROP COLUMN IF EXISTS commission_amount;

-- Drop indexes
DROP INDEX IF EXISTS idx_transactions_effective_date;
DROP INDEX IF EXISTS idx_transactions_agent_id;
DROP INDEX IF EXISTS idx_transactions_client_id;
DROP INDEX IF EXISTS idx_transactions_commission_status;
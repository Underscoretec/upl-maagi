-- +goose Up
-- +goose StatementBegin
-- Add tenant_id column to rental.rent_payments table
-- This column was missing from the original migration but is required by the domain model
-- The tenant_id can be derived from the lease

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Update existing records to get tenant_id from their associated lease
UPDATE rental.rent_payments rp
SET tenant_id = l.tenant_id
FROM rental.leases l
WHERE rp.lease_id = l.id
AND rp.tenant_id IS NULL;

-- Add NOT NULL constraint and index after populating data
ALTER TABLE rental.rent_payments
ALTER COLUMN tenant_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_rent_payments_tenant ON rental.rent_payments(tenant_id);

-- Add created_by and updated_by columns if missing (required by Entity struct)
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS created_by UUID;

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Set default values for ALL existing records (not just where NULL)
UPDATE rental.rent_payments
SET created_by = COALESCE(created_by, tenant_id),
    updated_by = COALESCE(updated_by, tenant_id);

ALTER TABLE rental.rent_payments
ALTER COLUMN created_by SET NOT NULL,
ALTER COLUMN updated_by SET NOT NULL;

-- Add amount columns as JSONB (required by domain model)
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS amount_due JSONB DEFAULT '{"amount": 0, "currency": "XOF"}'::JSONB,
ADD COLUMN IF NOT EXISTS amount_paid JSONB DEFAULT '{"amount": 0, "currency": "XOF"}'::JSONB,
ADD COLUMN IF NOT EXISTS late_fee_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}'::JSONB;

-- Migrate existing data from decimal columns to JSONB
UPDATE rental.rent_payments
SET amount_due = jsonb_build_object('amount', COALESCE(total_amount * 100, 0)::BIGINT, 'currency', 'XOF'),
    amount_paid = jsonb_build_object('amount', COALESCE(paid_amount * 100, 0)::BIGINT, 'currency', 'XOF'),
    late_fee_amount = jsonb_build_object('amount', COALESCE(late_fee * 100, 0)::BIGINT, 'currency', 'XOF')
WHERE amount_due = '{"amount": 0, "currency": "XOF"}'::JSONB;

-- Add other columns required by domain model
ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS paid_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS late_fee_applied BOOLEAN DEFAULT FALSE,
ADD COLUMN IF NOT EXISTS financial_transaction_id UUID,
ADD COLUMN IF NOT EXISTS external_transaction_id VARCHAR(255),
ADD COLUMN IF NOT EXISTS processor_response TEXT,
ADD COLUMN IF NOT EXISTS failure_reason TEXT,
ADD COLUMN IF NOT EXISTS notes TEXT,
ADD COLUMN IF NOT EXISTS receipt_url VARCHAR(500);

-- Update paid_date from payment_date for existing records
UPDATE rental.rent_payments
SET paid_date = payment_date::TIMESTAMP WITH TIME ZONE
WHERE payment_date IS NOT NULL AND paid_date IS NULL;

-- Update late_fee_applied based on late_fee
UPDATE rental.rent_payments
SET late_fee_applied = TRUE
WHERE late_fee > 0 AND late_fee_applied = FALSE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS rental.idx_rent_payments_tenant;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS created_by;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS updated_by;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS amount_due;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS amount_paid;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS late_fee_amount;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS paid_date;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS late_fee_applied;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS financial_transaction_id;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS external_transaction_id;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS processor_response;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS failure_reason;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS notes;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS receipt_url;
-- +goose StatementEnd

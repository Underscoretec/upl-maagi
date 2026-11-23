-- +goose Up
-- +goose StatementBegin

-- Add missing Entity fields to invoice_items table
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS created_by UUID;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS updated_by UUID;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Set default values for existing records (use the invoice's values)
UPDATE financial.invoice_items 
SET 
    created_by = i.created_by,
    updated_by = i.updated_by,
    tenant_id = i.tenant_id
FROM financial.invoices i 
WHERE financial.invoice_items.invoice_id = i.id 
  AND financial.invoice_items.created_by IS NULL;

-- Make the columns NOT NULL after setting default values
ALTER TABLE financial.invoice_items ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE financial.invoice_items ALTER COLUMN updated_by SET NOT NULL;
ALTER TABLE financial.invoice_items ALTER COLUMN tenant_id SET NOT NULL;

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_invoice_items_created_by ON financial.invoice_items(created_by);
CREATE INDEX IF NOT EXISTS idx_invoice_items_tenant_id ON financial.invoice_items(tenant_id);

-- Add foreign key constraints with proper error handling
DO $$
BEGIN
    -- Add created_by foreign key constraint if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoice_items_created_by'
    ) THEN
        ALTER TABLE financial.invoice_items ADD CONSTRAINT fk_invoice_items_created_by 
            FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;

    -- Add updated_by foreign key constraint if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoice_items_updated_by'
    ) THEN
        ALTER TABLE financial.invoice_items ADD CONSTRAINT fk_invoice_items_updated_by 
            FOREIGN KEY (updated_by) REFERENCES user_management.users(id) ON DELETE RESTRICT;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the added columns
ALTER TABLE financial.invoice_items DROP CONSTRAINT IF EXISTS fk_invoice_items_created_by;
ALTER TABLE financial.invoice_items DROP CONSTRAINT IF EXISTS fk_invoice_items_updated_by;
DROP INDEX IF EXISTS idx_invoice_items_created_by;
DROP INDEX IF EXISTS idx_invoice_items_tenant_id;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS created_by;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS updated_by;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS tenant_id;

-- +goose StatementEnd
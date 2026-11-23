-- +goose Up
-- +goose StatementBegin

-- Add all missing columns to align invoice_items with domain model

-- First, make original numeric columns nullable since we're using JSON columns
ALTER TABLE financial.invoice_items ALTER COLUMN item_type DROP NOT NULL;
ALTER TABLE financial.invoice_items ALTER COLUMN unit_price DROP NOT NULL;

-- Add JSON Money columns for Money types
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS unit_price_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS total_price JSONB DEFAULT '{"amount":0,"currency":"XOF"}';
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS tax_amount_json JSONB DEFAULT '{"amount":0,"currency":"XOF"}';

-- Add missing categorization fields
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS category VARCHAR(255);
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS product_code VARCHAR(255);

-- Add missing relationship fields
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS property_id UUID;
ALTER TABLE financial.invoice_items ADD COLUMN IF NOT EXISTS service_id UUID;

-- Populate the JSON fields from existing decimal fields for existing records
UPDATE financial.invoice_items 
SET 
    unit_price_json = json_build_object('amount', COALESCE(unit_price * 100, 0)::bigint, 'currency', 'XOF'),
    total_price = json_build_object('amount', COALESCE(total * 100, 0)::bigint, 'currency', 'XOF'),
    tax_amount_json = json_build_object('amount', COALESCE(tax_amount * 100, 0)::bigint, 'currency', 'XOF'),
    category = COALESCE(item_type, 'general')
WHERE unit_price_json = '{"amount":0,"currency":"XOF"}';

-- Set default values for nullable fields to avoid NULL constraint issues
UPDATE financial.invoice_items SET item_type = 'general' WHERE item_type IS NULL;
UPDATE financial.invoice_items SET unit_price = 0 WHERE unit_price IS NULL;

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_invoice_items_property_id ON financial.invoice_items(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoice_items_service_id ON financial.invoice_items(service_id) WHERE service_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoice_items_category ON financial.invoice_items(category) WHERE category IS NOT NULL;

-- Add foreign key constraints for relationships
DO $$
BEGIN
    -- Add property_id foreign key constraint if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoice_items_property_id'
    ) THEN
        -- Note: Assuming property table exists, adjust reference as needed
        -- ALTER TABLE financial.invoice_items ADD CONSTRAINT fk_invoice_items_property_id 
        --     FOREIGN KEY (property_id) REFERENCES property_management.properties(id) ON DELETE SET NULL;
        -- Commenting out until we confirm the property table structure
    END IF;

    -- Add service_id foreign key constraint if it doesn't exist  
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_invoice_items_service_id'
    ) THEN
        -- Note: Assuming service table exists, adjust reference as needed
        -- ALTER TABLE financial.invoice_items ADD CONSTRAINT fk_invoice_items_service_id 
        --     FOREIGN KEY (service_id) REFERENCES service_management.services(id) ON DELETE SET NULL;
        -- Commenting out until we confirm the service table structure
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the added columns
DROP INDEX IF EXISTS idx_invoice_items_property_id;
DROP INDEX IF EXISTS idx_invoice_items_service_id;
DROP INDEX IF EXISTS idx_invoice_items_category;

ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS unit_price_json;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS total_price;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS tax_amount_json;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS category;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS product_code;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS property_id;
ALTER TABLE financial.invoice_items DROP COLUMN IF EXISTS service_id;

-- +goose StatementEnd
-- +goose Up
-- +goose StatementBegin
-- Add inactive status to property.property_status enum if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'inactive' AND enumtypid = 'property.property_status'::regtype) THEN
        ALTER TYPE property.property_status ADD VALUE 'inactive';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down  
-- +goose StatementBegin
-- Note: PostgreSQL doesn't support removing enum values directly
-- This would require recreating the enum which is dangerous in production
-- Leave as no-op for now
-- +goose StatementEnd
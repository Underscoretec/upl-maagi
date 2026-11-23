-- +goose Up
-- +goose StatementBegin
-- Add terminated status to property.property_status enum
-- Purpose: Represent properties where the management contract has been terminated
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'terminated' AND enumtypid = 'property.property_status'::regtype) THEN
        ALTER TYPE property.property_status ADD VALUE 'terminated';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- PostgreSQL doesn't support removing enum values directly
-- +goose StatementEnd

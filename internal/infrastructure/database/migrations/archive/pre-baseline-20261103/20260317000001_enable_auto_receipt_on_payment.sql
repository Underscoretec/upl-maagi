-- +goose Up
-- Migration: Enable auto_receipt_on_payment by default
-- Purpose: Receipt generation on payment is standard accounting behavior
-- Date: 2026-03-17

-- Update existing tenants to enable auto-receipt
UPDATE documents_management.document_automation_settings
SET auto_receipt_on_payment = true,
    updated_at = NOW()
WHERE auto_receipt_on_payment = false;

-- Change default for new tenants
ALTER TABLE documents_management.document_automation_settings
ALTER COLUMN auto_receipt_on_payment SET DEFAULT true;

-- +goose Down
ALTER TABLE documents_management.document_automation_settings
ALTER COLUMN auto_receipt_on_payment SET DEFAULT false;

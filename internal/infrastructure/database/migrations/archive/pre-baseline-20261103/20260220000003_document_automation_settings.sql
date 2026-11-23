-- +goose Up
-- +goose StatementBegin

-- Migration: Create document_automation_settings table
-- Purpose: Per-tenant settings controlling automatic document generation
--          triggered by rental domain events (payment received, lease activated, overdue).
-- Date: 2026-02-20

CREATE TABLE IF NOT EXISTS documents_management.document_automation_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE,
    auto_receipt_on_payment BOOLEAN NOT NULL DEFAULT false,
    auto_send_receipt_to_renter BOOLEAN NOT NULL DEFAULT false,
    auto_invoice_on_lease_activation BOOLEAN NOT NULL DEFAULT false,
    auto_overdue_notice BOOLEAN NOT NULL DEFAULT false,
    overdue_notice_delay_days INTEGER NOT NULL DEFAULT 3,
    default_document_language VARCHAR(5) NOT NULL DEFAULT 'fr',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index on tenant_id for fast lookups (unique constraint already creates one, but explicit for clarity)
CREATE INDEX IF NOT EXISTS idx_document_automation_settings_tenant_id
    ON documents_management.document_automation_settings(tenant_id);

-- RLS policy for tenant isolation
ALTER TABLE documents_management.document_automation_settings ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON documents_management.document_automation_settings
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

COMMENT ON TABLE documents_management.document_automation_settings IS 'Per-tenant automation settings for event-driven document generation';
COMMENT ON COLUMN documents_management.document_automation_settings.auto_receipt_on_payment IS 'Generate receipt when rent payment is recorded';
COMMENT ON COLUMN documents_management.document_automation_settings.auto_send_receipt_to_renter IS 'Email the generated receipt to the renter';
COMMENT ON COLUMN documents_management.document_automation_settings.auto_invoice_on_lease_activation IS 'Generate invoice when a lease is activated';
COMMENT ON COLUMN documents_management.document_automation_settings.auto_overdue_notice IS 'Generate notice when a payment becomes overdue';
COMMENT ON COLUMN documents_management.document_automation_settings.overdue_notice_delay_days IS 'Days after due date before generating overdue notice (default 3)';
COMMENT ON COLUMN documents_management.document_automation_settings.default_document_language IS 'Language for auto-generated documents (en or fr, default fr)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON documents_management.document_automation_settings;
DROP TABLE IF EXISTS documents_management.document_automation_settings;

-- +goose StatementEnd

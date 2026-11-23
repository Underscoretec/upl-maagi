-- +goose Up
-- +goose StatementBegin

-- Migration: Grant permissions on document_automation_settings to maagi_app role
-- Purpose: The table was created in 20260220000001 but maagi_app needs explicit grants
--          to read/write automation settings via the API.
-- Date: 2026-02-20

-- Grant to maagi_app (application role, subject to RLS)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON documents_management.document_automation_settings TO maagi_app';
        EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA documents_management TO maagi_app';
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'REVOKE ALL ON documents_management.document_automation_settings FROM maagi_app';
    END IF;
END $$;

-- +goose StatementEnd

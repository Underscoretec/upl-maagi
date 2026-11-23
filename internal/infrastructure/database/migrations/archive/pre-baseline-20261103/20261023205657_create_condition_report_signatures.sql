-- +goose Up
-- Migration: Two-party signatures for the move-in/move-out condition report.
-- Purpose: s1 of docs/proposals/agency/move-out-inspection-and-settlement.md — the
--   état des lieux is co-signed by both the renter (locataire) and the agency
--   (mandataire). The existing single condition_reports.signed_by/signed_at is
--   kept for back-compat; this child table is the going-forward source of truth,
--   one row per signing party. Typed acknowledgement is the baseline (role +
--   signatory_name + signed_at); a drawn image or an uploaded signed PDF may be
--   attached via signature_file_id (files module); e-sign is a later method.
-- Date: 2026-10-23
--
-- Conventions mirror rental.move_events: forced RLS via app.current_tenant(),
-- app_user CRUD via rental-schema default privileges (no inline GRANT). Idempotent
-- DDL; migration_role-runnable.

CREATE TABLE IF NOT EXISTS rental.condition_report_signatures (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    condition_report_id UUID NOT NULL REFERENCES rental.condition_reports(id) ON DELETE CASCADE,
    role                VARCHAR(10) NOT NULL,
    method              VARCHAR(16) NOT NULL DEFAULT 'typed',
    signatory_name      TEXT NOT NULL DEFAULT '',
    signed_by           UUID,
    signature_file_id   UUID,
    signed_at           TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by          UUID NOT NULL,
    CONSTRAINT condition_report_signatures_role_check CHECK (role IN ('renter', 'agency')),
    CONSTRAINT condition_report_signatures_method_check CHECK (method IN ('typed', 'drawn', 'uploaded_pdf', 'esign')),
    -- One signature per role per report (re-signing updates in place via upsert).
    CONSTRAINT condition_report_signatures_unique_role UNIQUE (condition_report_id, role)
);

CREATE INDEX IF NOT EXISTS idx_condition_report_signatures_report
    ON rental.condition_report_signatures (condition_report_id);

-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE 'ALTER TABLE rental.condition_report_signatures ENABLE ROW LEVEL SECURITY';
    EXECUTE 'ALTER TABLE rental.condition_report_signatures FORCE ROW LEVEL SECURITY';
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'rental' AND tablename = 'condition_report_signatures' AND policyname = 'tenant_isolation'
    ) THEN
        EXECUTE 'CREATE POLICY tenant_isolation ON rental.condition_report_signatures FOR ALL USING (tenant_id = app.current_tenant())';
    END IF;
END $$;
-- +goose StatementEnd

COMMENT ON TABLE rental.condition_report_signatures IS
    'Two-party signatures (renter + agency) on a move-in/move-out condition report. Typed acknowledgement baseline; optional drawn/uploaded-PDF via signature_file_id; e-sign later.';

-- +goose Down
DROP TABLE IF EXISTS rental.condition_report_signatures;

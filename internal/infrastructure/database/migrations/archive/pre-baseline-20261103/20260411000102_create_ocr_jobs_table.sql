-- Migration: Create ocr.ocr_jobs table
-- Purpose: Phase 10 — persist OCR extraction jobs for async processing,
--          audit logging, and provider cost tracking.
--          Every OCR request creates a row here so the UI can poll for
--          status and the system can replay or audit past extractions.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS ocr.ocr_jobs (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID          NOT NULL,

    -- Source document
    file_id       UUID          NOT NULL,  -- references documents.files(id) — FK omitted to avoid cross-schema dep
    document_type VARCHAR(50)   NOT NULL,

    -- Lifecycle
    status        VARCHAR(20)   NOT NULL DEFAULT 'pending',
    provider      VARCHAR(50),            -- "selfhosted_paddleocr", "google_vision", etc.
    language      VARCHAR(10),            -- extraction language hint

    -- Performance and cost tracking
    latency_ms    INTEGER,
    cost_credits  NUMERIC(10,4) NOT NULL DEFAULT 0,  -- 0 for self-hosted

    -- Output — stored as JSONB for future schema evolution
    result_json   JSONB,         -- serialised OCRResult; null until status = completed
    error         TEXT,          -- populated when status = failed

    -- Caller context (expense_id, work_order_id, etc.) — never contains PII
    metadata      JSONB         NOT NULL DEFAULT '{}'::jsonb,

    -- Audit
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    finished_at   TIMESTAMPTZ,
    created_by    UUID          NOT NULL,

    CONSTRAINT chk_ocr_jobs_status CHECK (status IN (
        'pending', 'processing', 'completed', 'failed'
    )),
    CONSTRAINT chk_ocr_jobs_document_type CHECK (document_type IN (
        'receipt',
        'cheque',
        'maintenance_estimate',
        'maintenance_invoice',
        'signed_form',
        'id_document',
        'bank_statement'
    ))
);

COMMENT ON TABLE ocr.ocr_jobs IS 'Audit log of every OCR extraction job. Shaped for future merge into inference_jobs when the AI module lands (§9bis.13).';
COMMENT ON COLUMN ocr.ocr_jobs.file_id IS 'Reference to the document hub file being extracted. Soft-reference (no FK) to avoid cross-schema coupling.';
COMMENT ON COLUMN ocr.ocr_jobs.cost_credits IS '0 for self-hosted PaddleOCR; positive for paid cloud providers respecting the daily_budget_per_tenant cap.';
COMMENT ON COLUMN ocr.ocr_jobs.result_json IS 'Serialised OCRResult including raw_text and extracted fields. Full text is retained for audit; UI uses the typed fields only.';
COMMENT ON COLUMN ocr.ocr_jobs.metadata IS 'Caller-supplied context (expense_id, work_order_id, etc.). Never contains PII — redacted copy only.';

-- Indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_ocr_jobs_tenant_status
    ON ocr.ocr_jobs(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_ocr_jobs_tenant_file
    ON ocr.ocr_jobs(tenant_id, file_id);

CREATE INDEX IF NOT EXISTS idx_ocr_jobs_created_at
    ON ocr.ocr_jobs(tenant_id, created_at DESC);

-- Row-Level Security — tenant isolation using the same pattern as other MAAGI tables.
ALTER TABLE ocr.ocr_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE ocr.ocr_jobs FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'ocr'
          AND tablename  = 'ocr_jobs'
          AND policyname = 'tenant_isolation'
    ) THEN
        CREATE POLICY tenant_isolation ON ocr.ocr_jobs
            FOR ALL USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;

-- Grant table access to the application role.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maggi_app') THEN
        GRANT SELECT, INSERT, UPDATE ON ocr.ocr_jobs TO maggi_app;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON ocr.ocr_jobs;
ALTER TABLE ocr.ocr_jobs DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS ocr.ocr_jobs;

-- +goose StatementEnd

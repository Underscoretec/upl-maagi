-- Migration: Create ocr.ocr_cache table
-- Purpose: Phase 10 — hash-based result cache so the same document is never
--          extracted twice. Keyed by (tenant_id, file_hash, document_type).
--          TTL is enforced at the application layer (default 365 days).
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS ocr.ocr_cache (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID        NOT NULL,

    -- Cache key: sha256 hex of the file content
    -- Per-tenant to avoid cross-tenant data leakage even though OCR results
    -- themselves don't directly contain tenant-specific fields.
    file_hash     VARCHAR(64) NOT NULL,
    document_type VARCHAR(50) NOT NULL,

    -- Extracted result
    result_json   JSONB       NOT NULL,  -- serialised OCRResult

    -- TTL — enforced by the Go cache implementation; rows past the TTL are ignored.
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Unique constraint ensures ON CONFLICT DO NOTHING works for concurrent races.
    CONSTRAINT uq_ocr_cache_key UNIQUE (tenant_id, file_hash, document_type)
);

COMMENT ON TABLE ocr.ocr_cache IS 'Hash-keyed OCR result cache. Eliminates redundant provider calls for re-uploaded identical documents.';
COMMENT ON COLUMN ocr.ocr_cache.file_hash IS 'SHA-256 hex of file content — provider-agnostic content fingerprint.';
COMMENT ON COLUMN ocr.ocr_cache.result_json IS 'Cached OCRResult. Treated as immutable once written.';

-- Lookup index (tenant + hash + type) — covered by the unique constraint but
-- adding a partial index helps queries that filter by created_at for TTL.
CREATE INDEX IF NOT EXISTS idx_ocr_cache_lookup
    ON ocr.ocr_cache(tenant_id, file_hash, document_type, created_at DESC);

-- Row-Level Security
ALTER TABLE ocr.ocr_cache ENABLE ROW LEVEL SECURITY;
ALTER TABLE ocr.ocr_cache FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'ocr'
          AND tablename  = 'ocr_cache'
          AND policyname = 'tenant_isolation'
    ) THEN
        CREATE POLICY tenant_isolation ON ocr.ocr_cache
            FOR ALL USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;

-- Grant table access to the application role.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maggi_app') THEN
        GRANT SELECT, INSERT ON ocr.ocr_cache TO maggi_app;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON ocr.ocr_cache;
ALTER TABLE ocr.ocr_cache DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS ocr.ocr_cache;

-- +goose StatementEnd

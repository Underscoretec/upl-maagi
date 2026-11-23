-- Migration: Create ocr schema
-- Purpose: Phase 10 — shared OCR infrastructure. Separate schema because OCR
--          is a cross-module service (expenses, payments, maintenance, verification).
--          Location mirrors the Go package at internal/shared/infrastructure/ocr/.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

CREATE SCHEMA IF NOT EXISTS ocr;

-- Grant usage to the application role so RLS policies can evaluate.
-- The role name follows the legacy naming convention used throughout the codebase.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maggi_app') THEN
        GRANT USAGE ON SCHEMA ocr TO maggi_app;
    END IF;
END $$;

COMMENT ON SCHEMA ocr IS 'Shared OCR service infrastructure — Phase 10. Handles extraction for expenses, payments, maintenance, and future AI module.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP SCHEMA IF EXISTS ocr CASCADE;

-- +goose StatementEnd

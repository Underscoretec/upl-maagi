-- +goose Up
-- +goose StatementBegin

-- Migration: Add stamp columns to brand_settings
-- Purpose: Support uploaded company seal/stamp images on branded document templates
-- Date: 2026-02-24

ALTER TABLE documents_management.brand_settings
    ADD COLUMN IF NOT EXISTS stamp_url    TEXT,
    ADD COLUMN IF NOT EXISTS stamp_width  INT DEFAULT 120,
    ADD COLUMN IF NOT EXISTS stamp_height INT DEFAULT 120;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE documents_management.brand_settings
    DROP COLUMN IF EXISTS stamp_url,
    DROP COLUMN IF EXISTS stamp_width,
    DROP COLUMN IF EXISTS stamp_height;

-- +goose StatementEnd

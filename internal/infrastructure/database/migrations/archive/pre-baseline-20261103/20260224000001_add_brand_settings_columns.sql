-- +goose Up
-- +goose StatementBegin

-- Migration: Add missing columns to brand_settings
-- Purpose: The domain model and GORM mapping expect columns that were never
--          created in the original 20251111 migration (logo_width, logo_height,
--          accent_color, text_color, background_color, typography, layout,
--          watermark, and footer_font_size).
-- Date: 2026-02-24

ALTER TABLE documents_management.brand_settings
    ADD COLUMN IF NOT EXISTS logo_width        INT DEFAULT 200,
    ADD COLUMN IF NOT EXISTS logo_height       INT DEFAULT 100,
    ADD COLUMN IF NOT EXISTS accent_color      VARCHAR(7) DEFAULT '#FF6B35',
    ADD COLUMN IF NOT EXISTS text_color        VARCHAR(7) DEFAULT '#212121',
    ADD COLUMN IF NOT EXISTS background_color  VARCHAR(7) DEFAULT '#FFFFFF',
    ADD COLUMN IF NOT EXISTS primary_font      VARCHAR(100) DEFAULT 'Roboto',
    ADD COLUMN IF NOT EXISTS secondary_font    VARCHAR(100) DEFAULT 'Open Sans',
    ADD COLUMN IF NOT EXISTS font_size         INT DEFAULT 11,
    ADD COLUMN IF NOT EXISTS page_size         VARCHAR(20) DEFAULT 'A4',
    ADD COLUMN IF NOT EXISTS page_orientation  VARCHAR(20) DEFAULT 'portrait',
    ADD COLUMN IF NOT EXISTS margin_top        INT DEFAULT 20,
    ADD COLUMN IF NOT EXISTS margin_bottom     INT DEFAULT 20,
    ADD COLUMN IF NOT EXISTS margin_left       INT DEFAULT 15,
    ADD COLUMN IF NOT EXISTS margin_right      INT DEFAULT 15,
    ADD COLUMN IF NOT EXISTS watermark_enabled BOOLEAN DEFAULT false,
    ADD COLUMN IF NOT EXISTS watermark_text    VARCHAR(50),
    ADD COLUMN IF NOT EXISTS watermark_opacity DECIMAL(3,2) DEFAULT 0.1,
    ADD COLUMN IF NOT EXISTS footer_font_size  INT DEFAULT 9;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE documents_management.brand_settings
    DROP COLUMN IF EXISTS logo_width,
    DROP COLUMN IF EXISTS logo_height,
    DROP COLUMN IF EXISTS accent_color,
    DROP COLUMN IF EXISTS text_color,
    DROP COLUMN IF EXISTS background_color,
    DROP COLUMN IF EXISTS primary_font,
    DROP COLUMN IF EXISTS secondary_font,
    DROP COLUMN IF EXISTS font_size,
    DROP COLUMN IF EXISTS page_size,
    DROP COLUMN IF EXISTS page_orientation,
    DROP COLUMN IF EXISTS margin_top,
    DROP COLUMN IF EXISTS margin_bottom,
    DROP COLUMN IF EXISTS margin_left,
    DROP COLUMN IF EXISTS margin_right,
    DROP COLUMN IF EXISTS watermark_enabled,
    DROP COLUMN IF EXISTS watermark_text,
    DROP COLUMN IF EXISTS watermark_opacity,
    DROP COLUMN IF EXISTS footer_font_size;

-- +goose StatementEnd

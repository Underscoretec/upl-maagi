-- Migration: property drafts, landmark and virtual tour URL
-- Purpose: a draft property may be saved before its owner is known, and a
--   property carries a landmark and a virtual tour link.
-- Date: 2026-12-22

-- +goose Up
-- +goose StatementBegin
ALTER TABLE property.properties ALTER COLUMN owner_id DROP NOT NULL;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS landmark character varying(255);
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS virtual_tour_url text;
-- +goose StatementEnd
-- +goose StatementBegin
COMMENT ON COLUMN property.properties.landmark IS 'Nearby landmark that helps find the property';
-- +goose StatementEnd
-- +goose StatementBegin
COMMENT ON COLUMN property.properties.virtual_tour_url IS 'Link to a virtual tour of the property';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE property.properties DROP COLUMN IF EXISTS virtual_tour_url;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE property.properties DROP COLUMN IF EXISTS landmark;
-- +goose StatementEnd
-- +goose StatementBegin
-- NOT NULL on owner_id comes back only when no draft is left without an owner.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM property.properties WHERE owner_id IS NULL) THEN
        ALTER TABLE property.properties ALTER COLUMN owner_id SET NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

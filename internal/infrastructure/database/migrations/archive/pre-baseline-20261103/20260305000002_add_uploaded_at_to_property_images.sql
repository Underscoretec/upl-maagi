-- +goose Up
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- +goose Down
ALTER TABLE property.property_images DROP COLUMN IF EXISTS uploaded_at;

-- +goose Up
-- Migration: Add soft-delete support to property_images
-- Purpose: Enable hybrid sync+event deletion — soft-delete the record immediately,
--          async S3 cleanup happens via background goroutine with the stored file_id
-- Date: 2026-05-02

ALTER TABLE property.property_images
ADD COLUMN IF NOT EXISTS file_id UUID,
ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;

CREATE INDEX IF NOT EXISTS idx_property_images_file_id ON property.property_images(file_id);
CREATE INDEX IF NOT EXISTS idx_property_images_active ON property.property_images(is_active);

COMMENT ON COLUMN property.property_images.file_id IS 'Reference to the files table entry; used for async S3 cleanup on deletion';
COMMENT ON COLUMN property.property_images.is_active IS 'Soft-delete flag: false means the image has been logically deleted and S3 cleanup is pending or complete';

-- +goose Down
ALTER TABLE property.property_images
DROP COLUMN IF EXISTS file_id,
DROP COLUMN IF EXISTS is_active;

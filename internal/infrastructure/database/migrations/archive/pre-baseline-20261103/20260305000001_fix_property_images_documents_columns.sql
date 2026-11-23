-- +goose Up
-- +goose StatementBegin

-- Migration: Fix property_images and property_documents column mismatches
-- Purpose: Align DB columns with Go domain models that embed domain.Entity
-- Date: 2026-03-05

-- ================================================================
-- PROPERTY IMAGES TABLE
-- ================================================================

-- Rename mismatched columns
ALTER TABLE property.property_images RENAME COLUMN url TO image_url;
ALTER TABLE property.property_images RENAME COLUMN display_order TO sort_order;

-- Add missing columns from domain.Entity embed
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS created_by UUID;
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS updated_by UUID;
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Add missing domain-specific columns
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS image_type VARCHAR(50) DEFAULT 'other';
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS file_name VARCHAR(500);
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS file_size BIGINT DEFAULT 0;
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS width INTEGER DEFAULT 0;
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS height INTEGER DEFAULT 0;
ALTER TABLE property.property_images ADD COLUMN IF NOT EXISTS uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Backfill created_by/updated_by from uploaded_by
UPDATE property.property_images SET created_by = uploaded_by WHERE created_by IS NULL;
UPDATE property.property_images SET updated_by = uploaded_by WHERE updated_by IS NULL;

-- Backfill tenant_id from parent property
UPDATE property.property_images pi
SET tenant_id = p.tenant_id
FROM property.properties p
WHERE pi.property_id = p.id AND pi.tenant_id IS NULL;

-- Backfill file_name from image_url (extract filename from path)
UPDATE property.property_images
SET file_name = REVERSE(SPLIT_PART(REVERSE(image_url), '/', 1))
WHERE file_name IS NULL AND image_url IS NOT NULL;

-- Now set NOT NULL constraints on the entity columns
ALTER TABLE property.property_images ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE property.property_images ALTER COLUMN updated_by SET NOT NULL;
ALTER TABLE property.property_images ALTER COLUMN tenant_id SET NOT NULL;

-- Add index on tenant_id for RLS
CREATE INDEX IF NOT EXISTS idx_property_images_tenant_id ON property.property_images(tenant_id);

-- Recreate indexes that referenced renamed columns
DROP INDEX IF EXISTS property.idx_property_images_order;
CREATE INDEX IF NOT EXISTS idx_property_images_order ON property.property_images(property_id, sort_order);

-- ================================================================
-- PROPERTY DOCUMENTS TABLE
-- ================================================================

-- Rename mismatched column
ALTER TABLE property.property_documents RENAME COLUMN file_path TO file_url;

-- Add missing columns from domain.Entity embed
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS created_by UUID;
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS updated_by UUID;
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Add missing domain-specific columns
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS file_name VARCHAR(500);
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT FALSE;
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS verified_by UUID;
ALTER TABLE property.property_documents ADD COLUMN IF NOT EXISTS verified_at TIMESTAMP WITH TIME ZONE;

-- Backfill created_by/updated_by from uploaded_by
UPDATE property.property_documents SET created_by = uploaded_by WHERE created_by IS NULL;
UPDATE property.property_documents SET updated_by = uploaded_by WHERE updated_by IS NULL;

-- Backfill tenant_id from parent property
UPDATE property.property_documents pd
SET tenant_id = p.tenant_id
FROM property.properties p
WHERE pd.property_id = p.id AND pd.tenant_id IS NULL;

-- Backfill file_name from file_url
UPDATE property.property_documents
SET file_name = REVERSE(SPLIT_PART(REVERSE(file_url), '/', 1))
WHERE file_name IS NULL AND file_url IS NOT NULL;

-- Set NOT NULL constraints
ALTER TABLE property.property_documents ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE property.property_documents ALTER COLUMN updated_by SET NOT NULL;
ALTER TABLE property.property_documents ALTER COLUMN tenant_id SET NOT NULL;

-- Add index on tenant_id for RLS
CREATE INDEX IF NOT EXISTS idx_property_documents_tenant_id ON property.property_documents(tenant_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Revert property_images
ALTER TABLE property.property_images RENAME COLUMN image_url TO url;
ALTER TABLE property.property_images RENAME COLUMN sort_order TO display_order;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS created_by;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS updated_by;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS image_type;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS file_name;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS file_size;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS width;
ALTER TABLE property.property_images DROP COLUMN IF EXISTS height;

DROP INDEX IF EXISTS property.idx_property_images_tenant_id;
DROP INDEX IF EXISTS property.idx_property_images_order;
CREATE INDEX IF NOT EXISTS idx_property_images_order ON property.property_images(property_id, display_order);

-- Revert property_documents
ALTER TABLE property.property_documents RENAME COLUMN file_url TO file_path;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS created_by;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS updated_by;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS file_name;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS uploaded_at;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS expires_at;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS is_verified;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS verified_by;
ALTER TABLE property.property_documents DROP COLUMN IF EXISTS verified_at;

DROP INDEX IF EXISTS property.idx_property_documents_tenant_id;

-- +goose StatementEnd

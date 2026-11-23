-- +goose Up
-- +goose StatementBegin

-- File Module Migration
-- This migration creates the file management system with S3-compatible storage
-- and multi-tenant security support

-- Create files schema
CREATE SCHEMA IF NOT EXISTS files;

-- Create file-related enums
CREATE TYPE files.storage_provider AS ENUM (
    'local',
    's3',
    'minio',
    'gcs',
    'azure'
);

CREATE TYPE files.file_type AS ENUM (
    'image',
    'document',
    'video',
    'audio',
    'archive',
    'other'
);

CREATE TYPE files.file_category AS ENUM (
    'property_image',
    'property_document',
    'user_avatar',
    'user_document',
    'contract_document',
    'financial_document',
    'maintenance_photo',
    'legal_document',
    'tenant_document',
    'owner_document',
    'property_inspection',
    'lease_document',
    'marketing_material',
    'other'
);

CREATE TYPE files.file_status AS ENUM (
    'active',
    'archived',
    'deleted',
    'processing'
);

-- Create files table with comprehensive metadata
CREATE TABLE files.files (
    -- Primary identification
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    
    -- File information
    original_name VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL UNIQUE,
    file_size BIGINT NOT NULL CHECK (file_size >= 0),
    mime_type VARCHAR(100) NOT NULL,
    content_type VARCHAR(100) NOT NULL,
    
    -- Storage information
    storage_provider files.storage_provider NOT NULL DEFAULT 'minio',
    storage_path TEXT NOT NULL,
    storage_url TEXT NOT NULL,
    storage_bucket VARCHAR(255),
    
    -- S3-specific metadata
    object_key TEXT,
    etag VARCHAR(255),
    version_id VARCHAR(255),
    region VARCHAR(50),
    
    -- File metadata
    file_type files.file_type NOT NULL,
    file_category files.file_category NOT NULL,
    file_status files.file_status DEFAULT 'active',
    
    -- Image-specific metadata (nullable for non-images)
    width INTEGER CHECK (width > 0),
    height INTEGER CHECK (height > 0),
    thumbnail_url TEXT,
    
    -- Security and access
    is_public BOOLEAN DEFAULT FALSE,
    access_key VARCHAR(255),
    
    -- Entity relationships (flexible system)
    entity_type VARCHAR(100), -- 'property', 'user', 'lease', etc.
    entity_id UUID,
    
    -- Ownership and tracking
    uploaded_by UUID NOT NULL,
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_accessed_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Security and integrity
    is_scanned BOOLEAN DEFAULT FALSE,
    scan_result TEXT,
    checksum VARCHAR(255),
    
    -- Standard aggregate root fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1,
    
    -- Constraints
    CONSTRAINT files_valid_dimensions CHECK (
        (width IS NULL AND height IS NULL) OR 
        (width IS NOT NULL AND height IS NOT NULL)
    ),
    CONSTRAINT files_valid_entity CHECK (
        (entity_type IS NULL AND entity_id IS NULL) OR
        (entity_type IS NOT NULL AND entity_id IS NOT NULL)
    )
);

-- Enable Row Level Security for tenant isolation
ALTER TABLE files.files ENABLE ROW LEVEL SECURITY;

-- Create RLS policy for tenant isolation
DO $$
BEGIN
    DROP POLICY IF EXISTS tenant_isolation_files ON files.files;
    CREATE POLICY tenant_isolation_files ON files.files
        FOR ALL
        USING (tenant_id = COALESCE(
            (current_setting('app.current_tenant_id', true))::uuid,
            tenant_id
        ));
END $$;

-- Create performance indexes
CREATE INDEX IF NOT EXISTS idx_files_tenant_id ON files.files(tenant_id);
CREATE INDEX IF NOT EXISTS idx_files_tenant_category ON files.files(tenant_id, file_category);
CREATE INDEX IF NOT EXISTS idx_files_tenant_uploader ON files.files(tenant_id, uploaded_by);
CREATE INDEX IF NOT EXISTS idx_files_tenant_status ON files.files(tenant_id, file_status);
CREATE INDEX IF NOT EXISTS idx_files_tenant_type ON files.files(tenant_id, file_type);
CREATE INDEX IF NOT EXISTS idx_files_entity ON files.files(entity_type, entity_id) WHERE entity_type IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_files_storage_path ON files.files(storage_path);
CREATE INDEX IF NOT EXISTS idx_files_uploaded_at ON files.files(uploaded_at);
CREATE INDEX IF NOT EXISTS idx_files_expires_at ON files.files(expires_at) WHERE expires_at IS NOT NULL;

-- Create composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_files_tenant_entity ON files.files(tenant_id, entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_files_tenant_uploader_date ON files.files(tenant_id, uploaded_by, uploaded_at DESC);
CREATE INDEX IF NOT EXISTS idx_files_public_active ON files.files(is_public, file_status) WHERE is_public = true;

-- Add foreign key constraints (assuming these schemas exist)
-- Note: These will be added when the referenced tables are available
-- ALTER TABLE files.files ADD CONSTRAINT fk_files_tenant 
--     FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
-- ALTER TABLE files.files ADD CONSTRAINT fk_files_uploader 
--     FOREIGN KEY (uploaded_by) REFERENCES user_management.users(id) ON DELETE SET NULL;

-- Create audit events for file operations (if audit schema exists)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'audit_management') THEN
        -- Insert audit event for file operations
        INSERT INTO audit_management.audit_events (
            event_type,
            entity_type,
            entity_id,
            tenant_id,
            user_id,
            timestamp,
            metadata
        ) VALUES (
            'schema_created',
            'file_module',
            gen_random_uuid(),
            '00000000-0000-0000-0000-000000000000'::uuid,
            '00000000-0000-0000-0000-000000000000'::uuid,
            NOW(),
            jsonb_build_object(
                'schema', 'files',
                'tables', 'files',
                'migration', '20251002000001_file_module'
            )
        );
    END IF;
EXCEPTION
    WHEN OTHERS THEN
        -- Ignore if audit schema doesn't exist yet
        NULL;
END $$;

-- Add comments for documentation
COMMENT ON SCHEMA files IS 'File management system with S3-compatible storage and multi-tenant security';
COMMENT ON TABLE files.files IS 'Main file registry with metadata, security, and storage information';
COMMENT ON COLUMN files.files.tenant_id IS 'Tenant isolation - enforced by RLS policy';
COMMENT ON COLUMN files.files.storage_path IS 'Secure tenant-isolated storage path: tenants/{tenant_id}/...';
COMMENT ON COLUMN files.files.access_key IS 'Secure access key for file serving without exposing internal paths';
COMMENT ON COLUMN files.files.entity_type IS 'Type of entity this file belongs to (property, user, lease, etc.)';
COMMENT ON COLUMN files.files.entity_id IS 'ID of the entity this file belongs to';
COMMENT ON COLUMN files.files.is_scanned IS 'Whether file has been scanned for viruses/security';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove audit event
DELETE FROM audit_management.audit_events 
WHERE entity_type = 'file_module' 
AND metadata->>'migration' = '20251002000001_file_module';

-- Drop indexes
DROP INDEX IF EXISTS files.idx_files_public_active;
DROP INDEX IF EXISTS files.idx_files_tenant_uploader_date;
DROP INDEX IF EXISTS files.idx_files_tenant_entity;
DROP INDEX IF EXISTS files.idx_files_expires_at;
DROP INDEX IF EXISTS files.idx_files_uploaded_at;
DROP INDEX IF EXISTS files.idx_files_storage_path;
DROP INDEX IF EXISTS files.idx_files_entity;
DROP INDEX IF EXISTS files.idx_files_tenant_type;
DROP INDEX IF EXISTS files.idx_files_tenant_status;
DROP INDEX IF EXISTS files.idx_files_tenant_uploader;
DROP INDEX IF EXISTS files.idx_files_tenant_category;
DROP INDEX IF EXISTS files.idx_files_tenant_id;

-- Drop RLS policy
DROP POLICY IF EXISTS tenant_isolation_files ON files.files;

-- Drop table
DROP TABLE IF EXISTS files.files CASCADE;

-- Drop types
DROP TYPE IF EXISTS files.file_status CASCADE;
DROP TYPE IF EXISTS files.file_category CASCADE;
DROP TYPE IF EXISTS files.file_type CASCADE;
DROP TYPE IF EXISTS files.storage_provider CASCADE;

-- Drop schema
DROP SCHEMA IF EXISTS files CASCADE;

-- +goose StatementEnd
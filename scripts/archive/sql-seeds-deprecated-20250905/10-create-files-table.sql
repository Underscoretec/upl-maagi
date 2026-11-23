-- MAAGI File Management System - Database Migration
-- This script creates the files table with proper indexes and security

\echo 'Creating files management tables and security policies...';

-- Create files table with comprehensive schema
CREATE TABLE IF NOT EXISTS files (
    -- Primary identifiers
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- File metadata
    original_name VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL,  -- UUID-based filename for storage
    file_size BIGINT NOT NULL CHECK (file_size > 0),
    mime_type VARCHAR(100) NOT NULL,
    checksum VARCHAR(64),  -- SHA256 hash for file integrity
    
    -- File classification
    file_type VARCHAR(20) NOT NULL CHECK (file_type IN ('document', 'image', 'video', 'audio', 'other')),
    file_category VARCHAR(50) NOT NULL CHECK (file_category IN (
        'property_image', 'property_document', 'user_document', 'user_avatar',
        'contract_document', 'financial_document', 'maintenance_document', 'other'
    )),
    file_status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (file_status IN ('active', 'deleted', 'archived')),
    
    -- Storage information
    storage_provider VARCHAR(50) NOT NULL CHECK (storage_provider IN ('local', 'minio', 's3', 'azure', 'gcs')),
    storage_path TEXT NOT NULL,
    storage_url TEXT NOT NULL,
    bucket_name VARCHAR(100),
    
    -- Access control
    is_public BOOLEAN DEFAULT false,
    
    -- Tenant and user context (CRITICAL for security)
    tenant_id UUID NOT NULL,
    uploaded_by UUID NOT NULL,
    
    -- Entity association (optional - for entity-specific files)
    entity_type VARCHAR(50), -- 'property', 'user', 'contract', etc.
    entity_id UUID,
    
    -- Image-specific metadata (for images only)
    width INTEGER,
    height INTEGER,
    thumbnail_url TEXT,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Add foreign key constraints (if these tables exist)
    -- CONSTRAINT fk_files_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    -- CONSTRAINT fk_files_uploader FOREIGN KEY (uploaded_by) REFERENCES users(id),
    
    -- Ensure entity_type and entity_id are both provided or both null
    CONSTRAINT chk_entity_consistency CHECK (
        (entity_type IS NULL AND entity_id IS NULL) OR 
        (entity_type IS NOT NULL AND entity_id IS NOT NULL)
    )
);

-- Create critical indexes for performance and security
\echo 'Creating performance indexes for files table...';

-- Primary tenant-based access patterns (CRITICAL for security)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_tenant_status 
    ON files(tenant_id, file_status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_tenant_category 
    ON files(tenant_id, file_category);

-- Entity-based access patterns
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_entity 
    ON files(tenant_id, entity_type, entity_id);

-- User-based access patterns
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_uploader 
    ON files(tenant_id, uploaded_by);

-- Time-based queries (for cleanup, reporting)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_created_at 
    ON files(tenant_id, created_at DESC);

-- File size analysis
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_size 
    ON files(tenant_id, file_size DESC);

-- Storage management
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_storage 
    ON files(storage_provider, bucket_name);

-- Full-text search on file names (optional)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_files_search 
    ON files USING gin(to_tsvector('english', original_name || ' ' || COALESCE(entity_type, '')));

-- Unique constraints for data integrity
CREATE UNIQUE INDEX IF NOT EXISTS idx_files_storage_path_unique 
    ON files(storage_provider, bucket_name, storage_path);

-- Enable Row Level Security (RLS) for tenant isolation
\echo 'Enabling Row Level Security for files table...';

ALTER TABLE files ENABLE ROW LEVEL SECURITY;

-- Create RLS policies for tenant isolation
-- Policy: Users can only access files from their tenant
CREATE POLICY IF NOT EXISTS tenant_isolation ON files
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Policy: Files must be created with current user's tenant
CREATE POLICY IF NOT EXISTS tenant_insert ON files
    FOR INSERT
    TO public
    WITH CHECK (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Grant necessary permissions
GRANT ALL PRIVILEGES ON files TO maggi_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO maggi_user;

-- Create a view for file statistics (useful for monitoring)
\echo 'Creating file statistics view...';

CREATE OR REPLACE VIEW file_usage_stats AS
SELECT 
    tenant_id,
    file_category,
    file_type,
    COUNT(*) as file_count,
    SUM(file_size) as total_size,
    AVG(file_size) as avg_size,
    MIN(created_at) as oldest_file,
    MAX(created_at) as newest_file,
    COUNT(DISTINCT uploaded_by) as unique_uploaders
FROM files 
WHERE file_status = 'active'
GROUP BY tenant_id, file_category, file_type;

GRANT SELECT ON file_usage_stats TO maggi_user;

-- Create function to set current tenant (for RLS)
\echo 'Creating tenant context functions...';

CREATE OR REPLACE FUNCTION set_current_tenant(tenant_uuid UUID)
RETURNS void AS $$
BEGIN
    PERFORM set_config('app.current_tenant_id', tenant_uuid::text, true);
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Create function to get current tenant
CREATE OR REPLACE FUNCTION get_current_tenant()
RETURNS UUID AS $$
BEGIN
    RETURN current_setting('app.current_tenant_id', true)::uuid;
EXCEPTION 
    WHEN OTHERS THEN
        RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

GRANT EXECUTE ON FUNCTION set_current_tenant(UUID) TO maggi_user;
GRANT EXECUTE ON FUNCTION get_current_tenant() TO maggi_user;

-- Create storage cleanup function for old files
CREATE OR REPLACE FUNCTION cleanup_old_files(days_old INTEGER DEFAULT 365)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    UPDATE files 
    SET file_status = 'archived', updated_at = NOW()
    WHERE file_status = 'active' 
        AND created_at < NOW() - INTERVAL '1 day' * days_old
        AND is_public = false;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

GRANT EXECUTE ON FUNCTION cleanup_old_files(INTEGER) TO maggi_user;

-- Add comments for documentation
COMMENT ON TABLE files IS 'Central file management table with tenant isolation and comprehensive metadata';
COMMENT ON COLUMN files.tenant_id IS 'CRITICAL: Tenant ID for multi-tenant isolation';
COMMENT ON COLUMN files.file_name IS 'UUID-based filename used for actual storage';
COMMENT ON COLUMN files.original_name IS 'Original filename as uploaded by user';
COMMENT ON COLUMN files.checksum IS 'SHA256 hash for file integrity verification';
COMMENT ON COLUMN files.entity_type IS 'Type of entity this file belongs to (property, user, contract, etc)';
COMMENT ON COLUMN files.entity_id IS 'ID of the specific entity this file belongs to';

\echo 'Files table creation completed successfully!';
\echo 'Remember to:';
\echo '1. Set app.current_tenant_id before file operations';
\echo '2. Use proper tenant validation in application layer';
\echo '3. Regularly run cleanup_old_files() for maintenance';
\echo '4. Monitor file_usage_stats for storage usage';
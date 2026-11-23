-- Migration: Add tenant isolation and version columns to Owner Portal tables
-- Purpose: Add missing tenant_id and version columns for multi-tenancy and optimistic locking
-- Date: 2025-10-23

-- +goose Up

-- Add tenant_id and version to legal_documents
ALTER TABLE owner.legal_documents
ADD COLUMN IF NOT EXISTS tenant_id UUID,
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 1;

-- Add tenant_id and version to owner_messages
ALTER TABLE owner.owner_messages
ADD COLUMN IF NOT EXISTS tenant_id UUID,
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 1;

-- Add tenant_id and version to owner_activities
ALTER TABLE owner.owner_activities
ADD COLUMN IF NOT EXISTS tenant_id UUID,
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 1;

-- Add tenant_id and version to owner_documents (if different from legal_documents)
ALTER TABLE owner.owner_documents
ADD COLUMN IF NOT EXISTS tenant_id UUID,
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 1;

-- Update existing records to set tenant_id from owner.owners table
UPDATE owner.legal_documents ld
SET tenant_id = o.tenant_id
FROM owner.owners o
WHERE ld.owner_id = o.id
AND ld.tenant_id IS NULL;

UPDATE owner.owner_messages om
SET tenant_id = o.tenant_id
FROM owner.owners o
WHERE om.owner_id = o.id
AND om.tenant_id IS NULL;

UPDATE owner.owner_activities oa
SET tenant_id = o.tenant_id
FROM owner.owners o
WHERE oa.owner_id = o.id
AND oa.tenant_id IS NULL;

UPDATE owner.owner_documents od
SET tenant_id = o.tenant_id
FROM owner.owners o
WHERE od.owner_id = o.id
AND od.tenant_id IS NULL;

-- Make tenant_id NOT NULL after populating data
ALTER TABLE owner.legal_documents
ALTER COLUMN tenant_id SET NOT NULL;

ALTER TABLE owner.owner_messages
ALTER COLUMN tenant_id SET NOT NULL;

ALTER TABLE owner.owner_activities
ALTER COLUMN tenant_id SET NOT NULL;

ALTER TABLE owner.owner_documents
ALTER COLUMN tenant_id SET NOT NULL;

-- Add foreign key constraints
ALTER TABLE owner.legal_documents
ADD CONSTRAINT fk_legal_documents_tenant
FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE;

ALTER TABLE owner.owner_messages
ADD CONSTRAINT fk_owner_messages_tenant
FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE;

ALTER TABLE owner.owner_activities
ADD CONSTRAINT fk_owner_activities_tenant
FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE;

ALTER TABLE owner.owner_documents
ADD CONSTRAINT fk_owner_documents_tenant
FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE;

-- Create indexes for tenant_id queries
CREATE INDEX IF NOT EXISTS idx_legal_documents_tenant
ON owner.legal_documents(tenant_id);

CREATE INDEX IF NOT EXISTS idx_owner_messages_tenant
ON owner.owner_messages(tenant_id);

CREATE INDEX IF NOT EXISTS idx_owner_activities_tenant
ON owner.owner_activities(tenant_id);

CREATE INDEX IF NOT EXISTS idx_owner_documents_tenant
ON owner.owner_documents(tenant_id);

-- Composite indexes for common queries (tenant_id + owner_id)
CREATE INDEX IF NOT EXISTS idx_legal_documents_tenant_owner
ON owner.legal_documents(tenant_id, owner_id);

CREATE INDEX IF NOT EXISTS idx_owner_messages_tenant_owner
ON owner.owner_messages(tenant_id, owner_id);

CREATE INDEX IF NOT EXISTS idx_owner_activities_tenant_owner
ON owner.owner_activities(tenant_id, owner_id);

CREATE INDEX IF NOT EXISTS idx_owner_documents_tenant_owner
ON owner.owner_documents(tenant_id, owner_id);

-- Add comments
COMMENT ON COLUMN owner.legal_documents.tenant_id IS 'Multi-tenant isolation - references tenant.organizations(id)';
COMMENT ON COLUMN owner.legal_documents.version IS 'Optimistic locking version number';

COMMENT ON COLUMN owner.owner_messages.tenant_id IS 'Multi-tenant isolation - references tenant.organizations(id)';
COMMENT ON COLUMN owner.owner_messages.version IS 'Optimistic locking version number';

COMMENT ON COLUMN owner.owner_activities.tenant_id IS 'Multi-tenant isolation - references tenant.organizations(id)';
COMMENT ON COLUMN owner.owner_activities.version IS 'Optimistic locking version number';

COMMENT ON COLUMN owner.owner_documents.tenant_id IS 'Multi-tenant isolation - references tenant.organizations(id)';
COMMENT ON COLUMN owner.owner_documents.version IS 'Optimistic locking version number';

-- +goose Down

-- Remove indexes
DROP INDEX IF EXISTS owner.idx_owner_documents_tenant_owner;
DROP INDEX IF EXISTS owner.idx_owner_activities_tenant_owner;
DROP INDEX IF EXISTS owner.idx_owner_messages_tenant_owner;
DROP INDEX IF EXISTS owner.idx_legal_documents_tenant_owner;

DROP INDEX IF EXISTS owner.idx_owner_documents_tenant;
DROP INDEX IF EXISTS owner.idx_owner_activities_tenant;
DROP INDEX IF EXISTS owner.idx_owner_messages_tenant;
DROP INDEX IF EXISTS owner.idx_legal_documents_tenant;

-- Remove foreign key constraints
ALTER TABLE owner.owner_documents DROP CONSTRAINT IF EXISTS fk_owner_documents_tenant;
ALTER TABLE owner.owner_activities DROP CONSTRAINT IF EXISTS fk_owner_activities_tenant;
ALTER TABLE owner.owner_messages DROP CONSTRAINT IF EXISTS fk_owner_messages_tenant;
ALTER TABLE owner.legal_documents DROP CONSTRAINT IF EXISTS fk_legal_documents_tenant;

-- Remove columns
ALTER TABLE owner.owner_documents DROP COLUMN IF EXISTS tenant_id, DROP COLUMN IF EXISTS version;
ALTER TABLE owner.owner_activities DROP COLUMN IF EXISTS tenant_id, DROP COLUMN IF EXISTS version;
ALTER TABLE owner.owner_messages DROP COLUMN IF EXISTS tenant_id, DROP COLUMN IF EXISTS version;
ALTER TABLE owner.legal_documents DROP COLUMN IF EXISTS tenant_id, DROP COLUMN IF EXISTS version;

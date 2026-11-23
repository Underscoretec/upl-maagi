-- +goose Up
-- +goose StatementBegin
-- Migration: Fix owner_messages table to include all domain.Entity columns
-- Purpose: Add missing columns required by domain.Entity (updated_at, updated_by, created_by)
-- Note: tenant_id may already exist from migration 20251023000001
-- Date: 2025-12-07

-- Add missing columns to owner_messages table (use IF NOT EXISTS for idempotency)
ALTER TABLE owner.owner_messages
ADD COLUMN IF NOT EXISTS created_by UUID,
ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Update existing rows to set created_by from sender_id if not set
UPDATE owner.owner_messages
SET created_by = sender_id
WHERE created_by IS NULL;

-- Update existing rows to set updated_by from sender_id if not set
UPDATE owner.owner_messages
SET updated_by = sender_id
WHERE updated_by IS NULL;

-- Set updated_at to created_at for existing rows where updated_at is null
UPDATE owner.owner_messages
SET updated_at = created_at
WHERE updated_at IS NULL;

-- Add comment for documentation
COMMENT ON COLUMN owner.owner_messages.updated_at IS 'Last update timestamp - required by domain.Entity';
COMMENT ON COLUMN owner.owner_messages.created_by IS 'Creator user ID - required by domain.Entity';
COMMENT ON COLUMN owner.owner_messages.updated_by IS 'Last updater user ID - required by domain.Entity';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: Removing these columns would break the application, keeping them is safe
-- This is a no-op down migration to prevent accidental data loss
SELECT 1;
-- +goose StatementEnd

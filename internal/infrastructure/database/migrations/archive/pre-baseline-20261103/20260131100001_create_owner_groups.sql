-- +goose Up
-- Migration: Create owner groups tables
-- Purpose: Enable agencies to create named, reusable collections of owners for bulk operations
-- Date: 2026-01-31

-- Owner groups table
CREATE TABLE IF NOT EXISTS owner.owner_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    group_type VARCHAR(20) NOT NULL DEFAULT 'manual' CHECK (group_type IN ('manual', 'rule_based', 'hybrid')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    rules JSONB DEFAULT '{}',
    is_system BOOLEAN NOT NULL DEFAULT false,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 0
);

-- Owner group members junction table
CREATE TABLE IF NOT EXISTS owner.owner_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID NOT NULL REFERENCES owner.owner_groups(id) ON DELETE CASCADE,
    owner_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    membership_type VARCHAR(20) NOT NULL DEFAULT 'manual' CHECK (membership_type IN ('manual', 'auto', 'excluded')),
    added_by UUID,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_owner_groups_tenant_id ON owner.owner_groups(tenant_id);
CREATE INDEX IF NOT EXISTS idx_owner_groups_status ON owner.owner_groups(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_owner_groups_name ON owner.owner_groups(tenant_id, name);

CREATE INDEX IF NOT EXISTS idx_owner_group_members_group_id ON owner.owner_group_members(group_id);
CREATE INDEX IF NOT EXISTS idx_owner_group_members_owner_id ON owner.owner_group_members(owner_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_owner_group_members_unique ON owner.owner_group_members(group_id, owner_id);

-- Comments
COMMENT ON TABLE owner.owner_groups IS 'Named collections of owners for bulk operations (statements, payouts, reporting)';
COMMENT ON COLUMN owner.owner_groups.group_type IS 'manual: explicit members, rule_based: auto-computed, hybrid: rules + manual overrides';
COMMENT ON COLUMN owner.owner_groups.rules IS 'JSON criteria for rule-based membership (e.g. owner_type, property_location, agreement_status)';
COMMENT ON COLUMN owner.owner_groups.is_system IS 'System groups (All Active Owners, etc.) cannot be deleted';
COMMENT ON TABLE owner.owner_group_members IS 'Junction table linking owners to groups with membership type';

-- +goose Down
DROP TABLE IF EXISTS owner.owner_group_members;
DROP TABLE IF EXISTS owner.owner_groups;

-- Migration: Add missing agency roles for team invitations
-- Purpose: Add maintenance_coordinator and leasing_agent roles to support complete team management
-- Date: 2025-10-12

-- +goose Up
-- +goose StatementBegin

-- Add maintenance_coordinator role for all existing tenants (identified via existing roles)
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(),
    tenant_id,
    'Maintenance Coordinator',
    'maintenance_coordinator',
    'Coordinate maintenance requests and manage vendors',
    false,
    'agency',
    'property_dashboard',
    5,
    NOW(),
    NOW(),
    tenant_id,
    tenant_id
FROM user_management.roles
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'maintenance_coordinator'
    AND r2.tenant_id = roles.tenant_id
);

-- Add leasing_agent role for all existing tenants (identified via existing roles)
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(),
    tenant_id,
    'Leasing Agent',
    'leasing_agent',
    'Manage property listings and tenant applications',
    false,
    'agency',
    'property_dashboard',
    5,
    NOW(),
    NOW(),
    tenant_id,
    tenant_id
FROM user_management.roles
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'leasing_agent'
    AND r2.tenant_id = roles.tenant_id
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove maintenance_coordinator role
DELETE FROM user_management.roles
WHERE slug = 'maintenance_coordinator';

-- Remove leasing_agent role
DELETE FROM user_management.roles
WHERE slug = 'leasing_agent';

-- +goose StatementEnd

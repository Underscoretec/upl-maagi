-- Migration: Fix Platform Administrator UI Profile
-- Purpose: Correct ui_profile from 'agency_dashboard' to 'admin_dashboard'
-- Date: 2025-09-30

-- +goose Up
-- +goose StatementBegin

-- Update Platform Administrator role to use correct UI profile
UPDATE user_management.roles
SET
    ui_profile = 'admin_dashboard',
    updated_at = NOW(),
    version = version + 1
WHERE slug = 'platform_admin'
  AND tenant_id = '00000000-0000-0000-0000-000000000001';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Rollback: Restore previous value (though we shouldn't need to)
UPDATE user_management.roles
SET
    ui_profile = 'agency_dashboard',
    updated_at = NOW(),
    version = version + 1
WHERE slug = 'platform_admin'
  AND tenant_id = '00000000-0000-0000-0000-000000000001';

-- +goose StatementEnd

-- Migration: Add onboarding progress tracking
-- Purpose: Track user onboarding state and milestones for personalized dashboard
-- Date: 2025-10-11

-- +goose Up
CREATE TABLE IF NOT EXISTS user_management.onboarding_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Progress state
    completed BOOLEAN DEFAULT FALSE,
    current_step VARCHAR(50) NOT NULL DEFAULT 'team_building',

    -- Setup choices
    team_size VARCHAR(20) NOT NULL DEFAULT 'solo',
    has_migration_data BOOLEAN DEFAULT FALSE,

    -- Milestones (JSONB for flexibility)
    milestones JSONB DEFAULT '{
        "team_invited": false,
        "first_owner_added": false,
        "first_property_added": false,
        "first_lease_created": false,
        "data_imported": false
    }'::jsonb,

    -- AggregateRoot fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER DEFAULT 0,

    -- Timestamps
    dismissed_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT unique_user_onboarding UNIQUE (user_id),
    CONSTRAINT valid_team_size CHECK (team_size IN ('solo', '2-10', '10+')),
    CONSTRAINT valid_current_step CHECK (current_step IN ('team_building', 'data_import', 'manual_entry', 'complete'))
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_onboarding_progress_user_id ON user_management.onboarding_progress(user_id);
CREATE INDEX IF NOT EXISTS idx_onboarding_progress_tenant_id ON user_management.onboarding_progress(tenant_id);
CREATE INDEX IF NOT EXISTS idx_onboarding_progress_completed ON user_management.onboarding_progress(completed);

-- Comments
COMMENT ON TABLE user_management.onboarding_progress IS 'Tracks user onboarding progress and milestones for personalized dashboard experience';
COMMENT ON COLUMN user_management.onboarding_progress.current_step IS 'Current onboarding step: team_building, data_import, manual_entry, complete';
COMMENT ON COLUMN user_management.onboarding_progress.team_size IS 'Team size selected during setup: solo, 2-10, 10+';
COMMENT ON COLUMN user_management.onboarding_progress.milestones IS 'JSON object tracking completion of key onboarding milestones';

-- +goose Down
DROP TABLE IF EXISTS user_management.onboarding_progress;

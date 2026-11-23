-- +goose Up
-- Migration: Add locale column to team_invitations
-- Purpose: Store preferred language for invited users so they get the correct locale on registration
-- Date: 2026-03-09

ALTER TABLE user_management.team_invitations
ADD COLUMN IF NOT EXISTS locale VARCHAR(10) DEFAULT 'en';

COMMENT ON COLUMN user_management.team_invitations.locale IS 'Preferred language for the invited user (e.g., en, fr)';

-- +goose Down
ALTER TABLE user_management.team_invitations DROP COLUMN IF EXISTS locale;

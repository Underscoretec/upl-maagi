-- Migration: owner display name
-- Purpose: the owner directory (owner and renter onboarding redesign §3.8) shows a curated display name
--   when the agency sets one ("Dosso" for "AYANTS DROIT Dosso"); the legal name stays as recorded for
--   formal documents. Optional.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS display_name varchar(255);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE owner.owners DROP COLUMN IF EXISTS display_name;
-- +goose StatementEnd

-- Migration: the capacity of an owner's representative
-- Purpose: the owner onboarding design (v2) records in which capacity the legal representative acts
--   (Côte d'Ivoire: gérant, président, directeur général...). owner.party_roles gains capacity, a code of
--   the country pack's representative_capacity list (labels from the pack); optional.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE owner.party_roles ADD COLUMN IF NOT EXISTS capacity varchar(40);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE owner.party_roles DROP COLUMN IF EXISTS capacity;
-- +goose StatementEnd

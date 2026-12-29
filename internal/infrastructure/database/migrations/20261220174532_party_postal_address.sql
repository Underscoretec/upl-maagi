-- Migration: postal address of owners and renters
-- Purpose: the postal address (owner and renter onboarding redesign §3.7, increment O3b): where mail is
--   sent, in some countries a post office box rather than a street ("08 BP 2422 Abidjan 08"). Stored as
--   {"fields": {<the country pack's parts>}, "line": "<printed line>"}; the parts, print format and
--   one-line reading come from the country pack's postal_address schema.
--   - owner.owners.postal_address, rental.renters.postal_address (jsonb, optional).
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS postal_address jsonb;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS postal_address jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE rental.renters DROP COLUMN IF EXISTS postal_address;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE owner.owners DROP COLUMN IF EXISTS postal_address;
-- +goose StatementEnd

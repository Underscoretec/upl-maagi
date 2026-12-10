-- Migration: salutation (civilité) on prospects
-- Purpose: store how a prospect is addressed on documents (proforma) as a
--   language-neutral code (mr, mrs, miss, dr, me, pr), same codes as
--   rental.renters.salutation. Copied to the renter when the prospect converts.
-- Date: 2026-12-06
-- Nullable plain ADD COLUMN, migration_role-runnable; no backfill.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.prospects
    ADD COLUMN IF NOT EXISTS salutation varchar(8)
        CONSTRAINT chk_prospects_salutation CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS salutation;
-- +goose StatementEnd

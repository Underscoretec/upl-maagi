-- Migration: salutation (civilité) on renters and owners
-- Purpose: store how a party is addressed on documents ("M.", "Mme", ...) as a
--   language-neutral code (mr, mrs, miss, dr, me, pr), printed per document language.
--   - rental.renters.salutation: the renter when a person; the contact person when a company.
--   - owner.owners.salutation: the owner when a person.
--   - owner.owners.manager_salutation: the owner's manager / representative (manager_name).
--   Named salutation (not title) so it is not confused with the renter's job_title.
-- Date: 2026-12-06
-- Nullable plain ADD COLUMN, migration_role-runnable; no backfill (existing rows have none).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.renters
    ADD COLUMN IF NOT EXISTS salutation varchar(8)
        CONSTRAINT chk_renters_salutation CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS salutation varchar(8)
        CONSTRAINT chk_owners_salutation CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr')),
    ADD COLUMN IF NOT EXISTS manager_salutation varchar(8)
        CONSTRAINT chk_owners_manager_salutation CHECK (manager_salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE owner.owners
    DROP COLUMN IF EXISTS manager_salutation,
    DROP COLUMN IF EXISTS salutation;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renters DROP COLUMN IF EXISTS salutation;
-- +goose StatementEnd

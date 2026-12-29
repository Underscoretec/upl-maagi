-- Migration: lease party roles and persons
-- Purpose: explicit lease party roles (owner and renter onboarding redesign §3.4, increment O4b). Example:
--   a company rents a villa for an executive: the company is the renter and payer, the executive the
--   occupant, a third person signs.
--   - New roles: legal_representative, authorized_signatory, third_party_payer, billing_contact (beside
--     primary_renter, co_renter, occupant, guarantor, cosigner, authorized_agent).
--   - A party is a renter (renter_id) or a named person who is not a renter (salutation, full_name, phone,
--     email): an occupant, a signatory, a payer need no renter record. A renter party keeps the renter's
--     own name.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.lease_parties
    ALTER COLUMN renter_id DROP NOT NULL,
    ADD COLUMN IF NOT EXISTS salutation varchar(8)
        CONSTRAINT lease_parties_salutation_check CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr')),
    ADD COLUMN IF NOT EXISTS full_name varchar(255),
    ADD COLUMN IF NOT EXISTS phone varchar(50),
    ADD COLUMN IF NOT EXISTS email varchar(255);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.lease_parties DROP CONSTRAINT IF EXISTS lease_parties_role_check;
ALTER TABLE rental.lease_parties ADD CONSTRAINT lease_parties_role_check CHECK (role IN
    ('primary_renter', 'co_renter', 'occupant', 'guarantor', 'cosigner', 'authorized_agent',
     'legal_representative', 'authorized_signatory', 'third_party_payer', 'billing_contact'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.lease_parties DROP CONSTRAINT IF EXISTS lease_parties_renter_or_person_check;
ALTER TABLE rental.lease_parties ADD CONSTRAINT lease_parties_renter_or_person_check
    CHECK (renter_id IS NOT NULL OR btrim(COALESCE(full_name, '')) <> '');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Person parties and the new roles have no place in the previous model.
DELETE FROM rental.lease_parties WHERE renter_id IS NULL
    OR role IN ('legal_representative', 'authorized_signatory', 'third_party_payer', 'billing_contact');
ALTER TABLE rental.lease_parties DROP CONSTRAINT IF EXISTS lease_parties_renter_or_person_check;
ALTER TABLE rental.lease_parties DROP CONSTRAINT IF EXISTS lease_parties_role_check;
ALTER TABLE rental.lease_parties ADD CONSTRAINT lease_parties_role_check CHECK (role IN
    ('primary_renter', 'co_renter', 'occupant', 'guarantor', 'cosigner', 'authorized_agent'));
ALTER TABLE rental.lease_parties
    DROP COLUMN IF EXISTS email,
    DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS full_name,
    DROP COLUMN IF EXISTS salutation,
    ALTER COLUMN renter_id SET NOT NULL;
-- +goose StatementEnd

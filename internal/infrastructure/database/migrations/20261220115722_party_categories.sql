-- Migration: shared party categories for owners and renters
-- Purpose: one vocabulary for owners and renters (owner and renter onboarding redesign §3.1, increment O1):
--   individual, individual_enterprise, company, nonprofit, public_body, other_organization. Owners keep
--   trust, partnership and joint_tenancy so no stored record breaks.
--   - rental.renters.renter_type widens to varchar(30) (individual_enterprise is 21 characters); the old
--     renter codes association and government become nonprofit and public_body (same meaning); a CHECK
--     now guards the codes (NOT VALID: rows written before are not re-checked).
--   - owner.owners: the owner type CHECK accepts the union; chk_owner_name asks names of the natural
--     persons (individual, individual_enterprise) and a company name of every other category.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.renters ALTER COLUMN renter_type TYPE varchar(30);
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE rental.renters SET renter_type = 'nonprofit' WHERE renter_type = 'association';
UPDATE rental.renters SET renter_type = 'public_body' WHERE renter_type = 'government';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS renters_renter_type_check;
ALTER TABLE rental.renters ADD CONSTRAINT renters_renter_type_check CHECK (renter_type IN
    ('individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization')) NOT VALID;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;
ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check CHECK (owner_type IN
    ('individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization',
     'trust', 'partnership', 'joint_tenancy'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS chk_owner_name;
ALTER TABLE owner.owners ADD CONSTRAINT chk_owner_name CHECK (
    (owner_type IN ('individual', 'individual_enterprise') AND first_name IS NOT NULL AND last_name IS NOT NULL)
    OR (owner_type NOT IN ('individual', 'individual_enterprise') AND company_name IS NOT NULL));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Categories the previous model lacks fold into its nearest value: a sole proprietor into individual, an
-- organisation into company.
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS chk_owner_name;
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;
UPDATE owner.owners SET owner_type = 'individual' WHERE owner_type = 'individual_enterprise';
UPDATE owner.owners SET owner_type = 'company', company_name = COALESCE(company_name, TRIM(COALESCE(first_name, '') || ' ' || COALESCE(last_name, '')))
WHERE owner_type IN ('nonprofit', 'public_body', 'other_organization');
ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check CHECK (owner_type IN
    ('individual', 'company', 'trust', 'partnership', 'joint_tenancy'));
ALTER TABLE owner.owners ADD CONSTRAINT chk_owner_name CHECK (
    (owner_type = 'individual' AND first_name IS NOT NULL AND last_name IS NOT NULL)
    OR (owner_type <> 'individual' AND company_name IS NOT NULL));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS renters_renter_type_check;
UPDATE rental.renters SET renter_type = 'association' WHERE renter_type = 'nonprofit';
UPDATE rental.renters SET renter_type = 'government' WHERE renter_type = 'public_body';
UPDATE rental.renters SET renter_type = 'individual' WHERE renter_type = 'individual_enterprise';
UPDATE rental.renters SET renter_type = 'company' WHERE renter_type = 'other_organization';
ALTER TABLE rental.renters ALTER COLUMN renter_type TYPE varchar(20);
-- +goose StatementEnd

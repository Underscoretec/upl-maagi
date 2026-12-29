-- Migration: succession owners and succession cases
-- Purpose: successions (owner and renter onboarding redesign §3.5, increment O5).
--   - owner.owners: the owner category `succession` (an estate, "Ayants droit de feu ..."): a collective
--     owner account named by its label (company_name) that acts through its representative.
--   - owner.succession_cases: one case per owner, opened when a death is reported (the owner is unchanged)
--     or when an owner becomes a succession: the deceased (title, name), date of death, date reported,
--     status (pending, verified, disputed), number of heirs, notes. Payouts to a succession owner are held
--     until its case is verified and its primary legal representative is verified (financial module).
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;
ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check CHECK (owner_type IN
    ('individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization',
     'succession', 'trust', 'partnership', 'joint_tenancy'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS owner.succession_cases (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    tenant_id uuid NOT NULL,
    owner_id uuid NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    deceased_salutation varchar(8)
        CONSTRAINT succession_cases_salutation_check CHECK (deceased_salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr')),
    deceased_name varchar(255),
    death_date date,
    reported_on date NOT NULL DEFAULT CURRENT_DATE,
    status varchar(20) NOT NULL DEFAULT 'pending'
        CONSTRAINT succession_cases_status_check CHECK (status IN ('pending', 'verified', 'disputed')),
    heir_count integer CONSTRAINT succession_cases_heir_count_check CHECK (heir_count IS NULL OR heir_count > 0),
    notes text,
    status_changed_at timestamptz,
    status_changed_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    CONSTRAINT succession_cases_one_per_owner UNIQUE (owner_id),
    CONSTRAINT succession_cases_dates_check CHECK (death_date IS NULL OR death_date <= reported_on)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS succession_cases_tenant_status ON owner.succession_cases (tenant_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.succession_cases ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE owner.succession_cases FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON owner.succession_cases;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON owner.succession_cases
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.succession_cases TO app_user;
-- +goose StatementEnd
-- +goose StatementBegin
GRANT SELECT ON owner.succession_cases TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS owner.succession_cases;
-- +goose StatementEnd
-- +goose StatementBegin
-- Succession owners have no place in the previous model: they go back to the indivision they came from.
UPDATE owner.owners SET owner_type = 'joint_tenancy' WHERE owner_type = 'succession';
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;
ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check CHECK (owner_type IN
    ('individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization',
     'trust', 'partnership', 'joint_tenancy'));
-- +goose StatementEnd

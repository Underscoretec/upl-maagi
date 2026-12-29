-- Migration: renter representatives (party roles)
-- Purpose: the people who act for a renter (owner and renter onboarding redesign §3.4, increment O4b-2):
--   legal_representative (represents an organisation renter: "Société X, représentée par ..."),
--   authorized_signatory (signs the lease and its amendments) and contact (receives communications). One
--   row per person and role, with title, name, phone and email, a primary flag (one active primary per
--   role), effective dates and a verification status. Same shape as owner.party_roles.
--   - Each organisation renter's contact_person_name becomes its primary legal representative and contact
--     (same person; the renter's salutation, which for an organisation is its contact person's title, as
--     title); a natural person's contact_person_name becomes its contact (no title: a person's salutation
--     is their own). contact_person_name (and, for an organisation, salutation) stay as the mirror of the
--     primary legal representative (contact for a natural person), so documents keep naming the renter the
--     same way.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rental.renter_party_roles (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    tenant_id uuid NOT NULL,
    renter_id uuid NOT NULL REFERENCES rental.renters(id) ON DELETE CASCADE,
    role varchar(30) NOT NULL
        CONSTRAINT renter_party_roles_role_check CHECK (role IN ('legal_representative', 'authorized_signatory', 'contact')),
    salutation varchar(8)
        CONSTRAINT renter_party_roles_salutation_check CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr')),
    full_name varchar(255) NOT NULL CONSTRAINT renter_party_roles_full_name_check CHECK (btrim(full_name) <> ''),
    phone varchar(50),
    email varchar(255),
    is_primary boolean NOT NULL DEFAULT false,
    effective_from date,
    effective_to date,
    verification_status varchar(20) NOT NULL DEFAULT 'unverified'
        CONSTRAINT renter_party_roles_verification_check CHECK (verification_status IN ('unverified', 'verified', 'rejected')),
    evidence_file_id uuid,
    notes text,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    CONSTRAINT renter_party_roles_dates_check CHECK (effective_to IS NULL OR effective_from IS NULL OR effective_to >= effective_from)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS renter_party_roles_renter ON rental.renter_party_roles (tenant_id, renter_id, role);
-- +goose StatementEnd

-- +goose StatementBegin
-- One active primary person per renter and role.
CREATE UNIQUE INDEX IF NOT EXISTS renter_party_roles_one_primary ON rental.renter_party_roles (renter_id, role)
    WHERE is_primary AND effective_to IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renter_party_roles ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE rental.renter_party_roles FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON rental.renter_party_roles;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON rental.renter_party_roles
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON rental.renter_party_roles TO app_user;
-- +goose StatementEnd
-- +goose StatementBegin
GRANT SELECT ON rental.renter_party_roles TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
-- Organisation renters: the contact person is the primary legal representative and the primary contact.
INSERT INTO rental.renter_party_roles (tenant_id, renter_id, role, salutation, full_name, is_primary, created_by)
SELECT r.tenant_id, r.id, x.role, NULLIF(r.salutation, ''), btrim(r.contact_person_name), true, r.created_by
FROM rental.renters r
CROSS JOIN (VALUES ('legal_representative'), ('contact')) AS x(role)
WHERE r.renter_type NOT IN ('individual', 'individual_enterprise')
  AND NULLIF(btrim(r.contact_person_name), '') IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM rental.renter_party_roles p WHERE p.renter_id = r.id AND p.role = x.role);
-- +goose StatementEnd

-- +goose StatementBegin
-- Natural persons: a contact person is their primary contact.
INSERT INTO rental.renter_party_roles (tenant_id, renter_id, role, full_name, is_primary, created_by)
SELECT r.tenant_id, r.id, 'contact', btrim(r.contact_person_name), true, r.created_by
FROM rental.renters r
WHERE r.renter_type IN ('individual', 'individual_enterprise')
  AND NULLIF(btrim(r.contact_person_name), '') IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM rental.renter_party_roles p WHERE p.renter_id = r.id AND p.role = 'contact');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rental.renter_party_roles;
-- +goose StatementEnd

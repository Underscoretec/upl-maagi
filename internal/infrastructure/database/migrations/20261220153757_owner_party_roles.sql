-- Migration: owner representatives (party roles)
-- Purpose: the people who act for an owner (owner and renter onboarding redesign §3.4, increment O4):
--   legal_representative (représentant légal / gérant: "SCI X, représentée par ..."), authorized_signatory
--   (signs mandates and approvals), contact (receives communications) and payee (receives payouts). One
--   row per person and role, with title, name, phone and email, a primary flag (one active primary per
--   role), effective dates and a verification status.
--   - Each organisation owner's manager_name becomes its primary legal representative and contact (same
--     person, its manager_salutation as title); an individual's designated contact (manager_name) becomes
--     its contact. manager_name and manager_salutation stay as the mirror of the primary legal
--     representative (contact for an individual), so documents and lists keep naming the owner the same.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS owner.party_roles (
    id uuid PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    tenant_id uuid NOT NULL,
    owner_id uuid NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    role varchar(30) NOT NULL
        CONSTRAINT party_roles_role_check CHECK (role IN ('legal_representative', 'authorized_signatory', 'contact', 'payee')),
    salutation varchar(8)
        CONSTRAINT party_roles_salutation_check CHECK (salutation IN ('mr', 'mrs', 'miss', 'dr', 'me', 'pr')),
    full_name varchar(255) NOT NULL CONSTRAINT party_roles_full_name_check CHECK (btrim(full_name) <> ''),
    phone varchar(50),
    email varchar(255),
    is_primary boolean NOT NULL DEFAULT false,
    effective_from date,
    effective_to date,
    verification_status varchar(20) NOT NULL DEFAULT 'unverified'
        CONSTRAINT party_roles_verification_check CHECK (verification_status IN ('unverified', 'verified', 'rejected')),
    evidence_file_id uuid,
    notes text,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    CONSTRAINT party_roles_dates_check CHECK (effective_to IS NULL OR effective_from IS NULL OR effective_to >= effective_from)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS party_roles_owner ON owner.party_roles (tenant_id, owner_id, role);
-- +goose StatementEnd

-- +goose StatementBegin
-- One active primary person per owner and role.
CREATE UNIQUE INDEX IF NOT EXISTS party_roles_one_primary ON owner.party_roles (owner_id, role)
    WHERE is_primary AND effective_to IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.party_roles ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE owner.party_roles FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON owner.party_roles;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON owner.party_roles
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.party_roles TO app_user;
-- +goose StatementEnd
-- +goose StatementBegin
GRANT SELECT ON owner.party_roles TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
-- Organisation owners: the manager is the primary legal representative and the primary contact.
INSERT INTO owner.party_roles (tenant_id, owner_id, role, salutation, full_name, is_primary, created_by)
SELECT o.tenant_id, o.id, r.role, NULLIF(o.manager_salutation, ''), btrim(o.manager_name), true, o.created_by
FROM owner.owners o
CROSS JOIN (VALUES ('legal_representative'), ('contact')) AS r(role)
WHERE o.owner_type NOT IN ('individual', 'individual_enterprise')
  AND NULLIF(btrim(o.manager_name), '') IS NOT NULL
  AND o.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM owner.party_roles p WHERE p.owner_id = o.id AND p.role = r.role);
-- +goose StatementEnd

-- +goose StatementBegin
-- Natural persons: a designated contact (manager_name) is their primary contact.
INSERT INTO owner.party_roles (tenant_id, owner_id, role, salutation, full_name, is_primary, created_by)
SELECT o.tenant_id, o.id, 'contact', NULLIF(o.manager_salutation, ''), btrim(o.manager_name), true, o.created_by
FROM owner.owners o
WHERE o.owner_type IN ('individual', 'individual_enterprise')
  AND NULLIF(btrim(o.manager_name), '') IS NOT NULL
  AND o.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM owner.party_roles p WHERE p.owner_id = o.id AND p.role = 'contact');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS owner.party_roles;
-- +goose StatementEnd

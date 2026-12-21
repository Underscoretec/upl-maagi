-- Migration: owner advance register — kind, funding source, agreed recovery start
-- Purpose: an owner advance records what kind it is (advance today; loan later),
--   where the money came from (the agency's own funds, or trust cash where the
--   agency allows it), from which month recovery starts (often agreed verbally
--   with the owner) and a note of that agreement. Existing advances posted
--   their payout to trust cash, so they are marked funding_source = 'trust'.
--   Adds the financial:advance_approve permission for approving advances above
--   the agency's threshold; granted to agency_owner and agency_admin
--   (finance_manager already holds financial:*).
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.owner_advances
    ADD COLUMN IF NOT EXISTS kind           varchar(20) NOT NULL DEFAULT 'advance',
    ADD COLUMN IF NOT EXISTS funding_source varchar(20),
    ADD COLUMN IF NOT EXISTS recovery_start date,
    ADD COLUMN IF NOT EXISTS agreement_note text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE financial.owner_advances SET funding_source = 'trust' WHERE funding_source IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.owner_advances
    ALTER COLUMN funding_source SET DEFAULT 'agency_funds',
    ALTER COLUMN funding_source SET NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$ BEGIN
    ALTER TABLE financial.owner_advances ADD CONSTRAINT chk_owner_advance_kind CHECK (kind IN ('advance', 'loan'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$ BEGIN
    ALTER TABLE financial.owner_advances ADD CONSTRAINT chk_owner_advance_funding_source
        CHECK (funding_source IN ('agency_funds', 'trust'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('Approve Owner Advances', 'financial:advance_approve',
        'Approve owner advances above the agency approval threshold',
        'financial', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug IN ('agency_owner', 'agency_admin') AND p.slug = 'financial:advance_approve'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'financial:advance_approve', false
FROM config.role_template_roles rr
WHERE rr.slug IN ('agency_owner', 'agency_admin')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE financial.owner_advances
    DROP CONSTRAINT IF EXISTS chk_owner_advance_funding_source,
    DROP CONSTRAINT IF EXISTS chk_owner_advance_kind,
    DROP COLUMN IF EXISTS agreement_note,
    DROP COLUMN IF EXISTS recovery_start,
    DROP COLUMN IF EXISTS funding_source,
    DROP COLUMN IF EXISTS kind;
-- +goose StatementEnd

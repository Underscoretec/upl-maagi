-- Migration: review bucket for lines that can't be placed yet
-- Purpose: an imported (or manually held) line that the rules can't classify
--   with confidence is recorded as money out of trust but charged to no one:
--   trust cash moves into the agency's under_review bucket. A reviewer then
--   decides the line; the decision creates the real record through its normal
--   path (an owner cost, an agency cost, an advance), dated as the original
--   line, and reverses the hold. financial.review_items keeps the line, why it
--   is in review, what was proposed and what was decided, by whom and when.
--   Adds financial:review_decide, granted to agency_owner and agency_admin
--   (finance_manager holds financial:*), in tenant roles and the role-template catalog.
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD CONSTRAINT chk_ledger_entries_agency_bucket CHECK (
    agency_bucket IS NULL OR agency_bucket IN
        ('cash', 'commission', 'deposit_liability', 'other', 'renter_credit', 'owner_advances', 'under_review'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.review_items (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id              uuid NOT NULL,
    reason                 varchar(40) NOT NULL CHECK (reason IN
                               ('no_rule', 'purpose_conflict', 'outside_period',
                                'statement_total_mismatch', 'party_mismatch', 'manual')),
    status                 varchar(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'asked', 'decided')),
    source_type            varchar(20) NOT NULL DEFAULT 'manual' CHECK (source_type IN ('import', 'manual')),
    source_ref             text NOT NULL DEFAULT '',
    owner_id               uuid,
    property_id            uuid,
    amount                 jsonb NOT NULL,
    occurred_on            date NOT NULL,
    description            text NOT NULL,
    reason_detail          text NOT NULL DEFAULT '',
    proposed               jsonb NOT NULL DEFAULT '{}'::jsonb,
    decision               jsonb NOT NULL DEFAULT '{}'::jsonb,
    decided_by             uuid,
    decided_at             timestamptz,
    hold_transaction_id    uuid,
    release_transaction_id uuid,
    created_at             timestamptz NOT NULL DEFAULT now(),
    created_by             uuid NOT NULL,
    updated_at             timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_review_items_open
    ON financial.review_items (tenant_id, status, occurred_on) WHERE status <> 'decided';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_review_items_source
    ON financial.review_items (tenant_id, source_type, source_ref) WHERE source_ref <> '';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.review_items ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.review_items FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.review_items;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.review_items
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE ON financial.review_items TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.review_items TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('Decide Lines Under Review', 'financial:review_decide',
        'Classify, move or query ledger lines held in the review bucket',
        'financial', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug IN ('agency_owner', 'agency_admin') AND p.slug = 'financial:review_decide'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'financial:review_decide', false
FROM config.role_template_roles rr
WHERE rr.slug IN ('agency_owner', 'agency_admin')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.review_items;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD CONSTRAINT chk_ledger_entries_agency_bucket CHECK (
    agency_bucket IS NULL OR agency_bucket IN
        ('cash', 'commission', 'deposit_liability', 'other', 'renter_credit', 'owner_advances'));
-- +goose StatementEnd

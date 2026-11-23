-- +goose Up
-- Migration: financial.payment_destination
-- Purpose: Unified payee payment destination registry. Replaces ad-hoc bank_account
--          references scattered across the codebase. Supports multiple destination
--          kinds (bank_transfer, mobile_money, cash_pickup, check_to_payee,
--          wire_swift, other) and is the target for Wave 1 disbursements.
-- Date: 2026-05-25

CREATE TABLE IF NOT EXISTS financial.payment_destination (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by  UUID        NOT NULL,
    updated_by  UUID        NOT NULL,

    -- Payee identification
    -- payee_type: who this destination belongs to
    payee_type  TEXT        NOT NULL
                CHECK (payee_type IN ('owner', 'vendor', 'renter', 'tax_authority', 'other')),
    payee_id    UUID        NOT NULL,
    payee_name  TEXT        NOT NULL DEFAULT '',

    -- Destination kind drives the shape of the details JSONB below
    kind        TEXT        NOT NULL
                CHECK (kind IN (
                    'bank_transfer',
                    'mobile_money',
                    'cash_pickup',
                    'check_to_payee',
                    'wire_swift',
                    'other'
                )),

    -- Kind-specific schema: validated in domain code, not as a DB CHECK.
    -- Examples:
    --   bank_transfer:  {"bank_name":"...", "account_number":"...", "account_name":"...",
    --                    "iban":"...", "routing_number":"...", "currency":"XOF"}
    --   mobile_money:   {"provider":"Orange Money", "phone":"...", "account_name":"..."}
    --   cash_pickup:    {"pickup_location":"...", "contact_name":"...", "contact_phone":"..."}
    --   check_to_payee: {"payable_to":"...", "mailing_address":"..."}
    --   wire_swift:     {"swift_code":"...", "bank_name":"...", "account_number":"...",
    --                    "intermediary_bank":"...", "account_name":"..."}
    --   other:          {"description":"..."}
    details     JSONB       NOT NULL DEFAULT '{}'::jsonb,

    -- Whether this is the payee's preferred destination
    is_primary  BOOLEAN     NOT NULL DEFAULT FALSE,

    -- Display label for operator UI (optional, auto-derived if blank)
    label       TEXT        NOT NULL DEFAULT '',

    -- Currency this destination accepts (ISO 4217)
    currency    TEXT        NOT NULL DEFAULT 'XOF',

    -- Verification tracking
    active              BOOLEAN     NOT NULL DEFAULT TRUE,
    verified            BOOLEAN     NOT NULL DEFAULT FALSE,
    verified_at         TIMESTAMPTZ,
    verified_by         UUID,
    verification_method TEXT,

    -- Soft-delete audit
    deleted_by  UUID,
    deleted_at  TIMESTAMPTZ
);

COMMENT ON TABLE financial.payment_destination IS
    'Unified registry of payee payment destinations. One row per bank account, '
    'mobile money wallet, or other payment channel. Kind drives the details shape.';

COMMENT ON COLUMN financial.payment_destination.payee_type IS
    'Category of the payee: owner, vendor, renter, tax_authority, other.';

COMMENT ON COLUMN financial.payment_destination.payee_id IS
    'UUID of the payee record in the appropriate module table.';

COMMENT ON COLUMN financial.payment_destination.kind IS
    'Payment channel: bank_transfer, mobile_money, cash_pickup, check_to_payee, '
    'wire_swift, other. Determines the expected shape of the details JSONB.';

COMMENT ON COLUMN financial.payment_destination.details IS
    'Kind-specific sub-fields stored as JSONB. Schema enforced by domain code.';

COMMENT ON COLUMN financial.payment_destination.is_primary IS
    'TRUE for the payee''s preferred default destination.';

COMMENT ON COLUMN financial.payment_destination.active IS
    'FALSE when soft-deleted — retained for audit / disbursement snapshots.';

-- Indexes
CREATE INDEX IF NOT EXISTS idx_payment_destination_tenant
    ON financial.payment_destination(tenant_id);

CREATE INDEX IF NOT EXISTS idx_payment_destination_payee
    ON financial.payment_destination(tenant_id, payee_type, payee_id);

CREATE INDEX IF NOT EXISTS idx_payment_destination_active
    ON financial.payment_destination(tenant_id, payee_id, active)
    WHERE active = TRUE;

CREATE INDEX IF NOT EXISTS idx_payment_destination_primary
    ON financial.payment_destination(tenant_id, payee_id, is_primary)
    WHERE is_primary = TRUE AND active = TRUE;

-- Row Level Security — convention: app.current_tenant() helper + FORCE so
-- the table owner (maggi_user) cannot silently bypass tenant isolation.
-- Pattern set by 20260318000001 (RLS Wave 1); see
-- docs/implementation/security/dynamic-credentials/rls-table-inventory.md.
ALTER TABLE financial.payment_destination ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_destination FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.payment_destination
    FOR ALL USING (tenant_id = app.current_tenant());

-- Backfill from owner.owner_financial_accounts (the real owner bank-account
-- table — `financial.bank_accounts` is a separate, tenant-level catalog and
-- does NOT carry an owner_id column). Idempotent via ON CONFLICT DO NOTHING
-- keyed on (tenant_id, payee_id, kind) with a deterministic partial unique
-- index. tenant_id is sourced via owners.tenant_id since
-- owner_financial_accounts has no tenant_id column (it lives in the owner
-- schema and inherits tenant scope through its owner).

CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_destination_bank_account_origin
    ON financial.payment_destination(tenant_id, payee_id, kind)
    WHERE payee_type = 'owner' AND kind = 'bank_transfer';

INSERT INTO financial.payment_destination (
    id,
    tenant_id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    payee_type,
    payee_id,
    payee_name,
    kind,
    details,
    is_primary,
    label,
    currency,
    active,
    verified,
    verified_at,
    verified_by,
    verification_method,
    deleted_by,
    deleted_at
)
SELECT
    gen_random_uuid()                  AS id,
    o.tenant_id                        AS tenant_id,
    ofa.created_at                     AS created_at,
    ofa.updated_at                     AS updated_at,
    o.created_by                       AS created_by,
    o.created_by                       AS updated_by,
    'owner'                            AS payee_type,
    ofa.owner_id                       AS payee_id,
    ofa.account_name                   AS payee_name,
    'bank_transfer'                    AS kind,
    jsonb_build_object(
        'bank_name',       ofa.bank_name,
        'account_number',  COALESCE(ofa.account_number, ''),
        'account_name',    ofa.account_name,
        'iban',            COALESCE(ofa.iban, ''),
        'swift_code',      COALESCE(ofa.swift_code, ''),
        'routing_number',  COALESCE(ofa.routing_number, '')
    )                                  AS details,
    ofa.is_primary                     AS is_primary,
    ofa.account_name                   AS label,
    COALESCE(ofa.currency, 'XOF')      AS currency,
    ofa.is_active                      AS active,
    FALSE                              AS verified,
    NULL                               AS verified_at,
    NULL                               AS verified_by,
    NULL                               AS verification_method,
    NULL                               AS deleted_by,
    NULL                               AS deleted_at
FROM owner.owner_financial_accounts ofa
JOIN owner.owners o ON o.id = ofa.owner_id
ON CONFLICT (tenant_id, payee_id, kind)
WHERE payee_type = 'owner' AND kind = 'bank_transfer'
DO NOTHING;

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_destination;
DROP INDEX IF EXISTS financial.uq_payment_destination_bank_account_origin;
DROP INDEX IF EXISTS financial.idx_payment_destination_primary;
DROP INDEX IF EXISTS financial.idx_payment_destination_active;
DROP INDEX IF EXISTS financial.idx_payment_destination_payee;
DROP INDEX IF EXISTS financial.idx_payment_destination_tenant;
DROP TABLE IF EXISTS financial.payment_destination;

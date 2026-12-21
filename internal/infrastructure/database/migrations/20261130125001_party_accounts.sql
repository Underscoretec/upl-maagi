-- Migration: one account table for the agency, owners, vendors and renters
-- Purpose: financial.payment_destination becomes financial.party_accounts, the
--   single store of the accounts money is paid into or out of: the agency's
--   collection accounts (new holder type "agency") and the payout accounts of
--   owners, vendors, renters and the tax authority. It replaces three other
--   stores:
--     - owner.owner_financial_accounts: no tenant_id and no row-level
--       security, and its routes never checked the owner's agency. Its rows
--       were also copied into payment_destination on create, so owners' accounts
--       existed twice;
--     - financial.vendors.bank_details: one plain JSON account per vendor;
--     - financial.bank_accounts: never read or written.
--   New columns: purposes (collection, payout), bank_id (financial.bank_catalog),
--   sensitive_details + encryption_key_version (account numbers encrypted by the
--   application), show_on_documents, sort_order, notes.
--   Production on 2026-11-30: 2 payment_destination rows, 0 owner accounts,
--   0 vendor bank details, 0 agency bank accounts.
-- Date: 2026-11-30
-- migration_role-runnable. Down renames everything back and recreates the
-- dropped tables (empty); agency accounts (no place in the old schema) are
-- deleted, payout schedules lose their account link, and account numbers
-- encrypted since the Up (sensitive_details) are not carried back.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_destination RENAME TO party_accounts;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts RENAME COLUMN payee_type TO holder_type;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts RENAME COLUMN payee_id TO holder_id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts RENAME COLUMN payee_name TO holder_name;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts RENAME CONSTRAINT payment_destination_pkey TO party_accounts_pkey;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts RENAME CONSTRAINT payment_destination_kind_check TO party_accounts_kind_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts DROP CONSTRAINT payment_destination_payee_type_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts ADD CONSTRAINT party_accounts_holder_type_check
    CHECK (holder_type = ANY (ARRAY['agency'::text, 'owner'::text, 'vendor'::text, 'renter'::text, 'tax_authority'::text, 'other'::text]));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER INDEX financial.idx_payment_destination_active RENAME TO idx_party_accounts_active;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER INDEX financial.idx_payment_destination_payee RENAME TO idx_party_accounts_holder;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER INDEX financial.idx_payment_destination_primary RENAME TO idx_party_accounts_primary;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER INDEX financial.idx_payment_destination_tenant RENAME TO idx_party_accounts_tenant;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts
    ADD COLUMN purposes text[] DEFAULT ARRAY['payout'::text] NOT NULL,
    ADD COLUMN bank_id uuid,
    ADD COLUMN sensitive_details bytea,
    ADD COLUMN encryption_key_version integer,
    ADD COLUMN show_on_documents boolean DEFAULT false NOT NULL,
    ADD COLUMN sort_order integer DEFAULT 0 NOT NULL,
    ADD COLUMN notes text DEFAULT ''::text NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts ADD CONSTRAINT party_accounts_purposes_check
    CHECK (cardinality(purposes) > 0 AND purposes <@ ARRAY['collection'::text, 'payout'::text]);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts ADD CONSTRAINT party_accounts_bank_id_fkey
    FOREIGN KEY (bank_id) REFERENCES financial.bank_catalog(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- Owner accounts: carried over with the same id, except those already copied
-- into payment_destination when they were created (same owner, bank transfer,
-- same account number). Plain-text columns only: an account whose number exists
-- only encrypted cannot be rebuilt in SQL, so the migration stops instead of
-- losing it.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM owner.owner_financial_accounts
        WHERE COALESCE(account_number, '') = '' AND account_number_encrypted IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'owner.owner_financial_accounts holds accounts whose number is only encrypted; decrypt them before this migration';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO financial.party_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    holder_type, holder_id, holder_name, kind, details,
    is_primary, label, currency, active, purposes, notes
)
SELECT
    fa.id, o.tenant_id,
    COALESCE(fa.created_at, now()), COALESCE(fa.updated_at, now()),
    '00000000-0000-0000-0000-0000000000f1', '00000000-0000-0000-0000-0000000000f1',
    'owner', fa.owner_id,
    COALESCE(NULLIF(o.company_name, ''), TRIM(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))),
    CASE fa.account_type
        WHEN 'mobile_money' THEN 'mobile_money'
        WHEN 'cash' THEN 'cash_pickup'
        WHEN 'other' THEN 'other'
        ELSE 'bank_transfer'
    END,
    CASE fa.account_type
        WHEN 'mobile_money' THEN jsonb_strip_nulls(jsonb_build_object(
            'provider', fa.bank_name, 'phone', fa.account_number, 'account_name', fa.account_name))
        WHEN 'cash' THEN jsonb_build_object('pickup_location', COALESCE(fa.bank_name, ''), 'contact_name', fa.account_name)
        WHEN 'other' THEN jsonb_build_object('description', COALESCE(NULLIF(fa.bank_name, ''), fa.account_name))
        ELSE jsonb_strip_nulls(jsonb_build_object(
            'bank_name', fa.bank_name, 'account_number', fa.account_number, 'account_name', fa.account_name,
            'iban', NULLIF(fa.iban, ''), 'swift_code', NULLIF(fa.swift_code, ''),
            'routing_number', NULLIF(fa.routing_number, '')))
    END,
    COALESCE(fa.is_primary, false),
    COALESCE(NULLIF(fa.bank_name, ''), fa.account_type) || ' – ' || fa.account_name,
    COALESCE(fa.currency, 'XOF'), COALESCE(fa.is_active, true), ARRAY['payout'], COALESCE(fa.notes, '')
FROM owner.owner_financial_accounts fa
JOIN owner.owners o ON o.id = fa.owner_id
WHERE NOT EXISTS (
    SELECT 1 FROM financial.party_accounts pa
    WHERE pa.tenant_id = o.tenant_id AND pa.holder_type = 'owner' AND pa.holder_id = fa.owner_id
      AND pa.kind = 'bank_transfer' AND pa.details->>'account_number' = fa.account_number
);
-- +goose StatementEnd

-- Payout schedules now point to party accounts: the old link goes first, then
-- schedules that point to an owner account already copied before point to
-- that copy, then the new link.
-- +goose StatementBegin
ALTER TABLE owner.payment_schedules DROP CONSTRAINT fk_payment_schedules_bank_account;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE owner.payment_schedules ps
SET bank_account_id = pa.id
FROM owner.owner_financial_accounts fa
JOIN owner.owners o ON o.id = fa.owner_id
JOIN financial.party_accounts pa
  ON pa.tenant_id = o.tenant_id AND pa.holder_type = 'owner' AND pa.holder_id = fa.owner_id
 AND pa.kind = 'bank_transfer' AND pa.details->>'account_number' = fa.account_number
WHERE ps.bank_account_id = fa.id AND pa.id <> fa.id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.payment_schedules ADD CONSTRAINT fk_payment_schedules_bank_account
    FOREIGN KEY (bank_account_id) REFERENCES financial.party_accounts(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- Vendor bank details: one primary bank transfer account per vendor.
-- +goose StatementBegin
INSERT INTO financial.party_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    holder_type, holder_id, holder_name, kind, details,
    is_primary, label, currency, active, purposes
)
SELECT
    gen_random_uuid(), v.tenant_id, now(), now(),
    COALESCE(v.created_by, '00000000-0000-0000-0000-0000000000f1'), COALESCE(v.created_by, '00000000-0000-0000-0000-0000000000f1'),
    'vendor', v.id, COALESCE(NULLIF(v.display_name, ''), v.legal_name, ''), 'bank_transfer',
    jsonb_strip_nulls(jsonb_build_object(
        'bank_name', NULLIF(v.bank_details->>'bank_name', ''),
        'account_number', NULLIF(v.bank_details->>'account_number', ''),
        'account_name', COALESCE(NULLIF(v.bank_details->>'account_holder', ''), v.display_name),
        'iban', NULLIF(v.bank_details->>'iban', ''),
        'swift_code', NULLIF(v.bank_details->>'swift_code', ''),
        'routing_number', NULLIF(v.bank_details->>'routing_code', ''))),
    true,
    COALESCE(NULLIF(v.bank_details->>'bank_name', ''), 'Bank') || ' – ' || COALESCE(NULLIF(v.bank_details->>'account_holder', ''), v.display_name),
    'XOF', true, ARRAY['payout']
FROM financial.vendors v
WHERE v.bank_details IS NOT NULL AND v.bank_details::text NOT IN ('null', '{}');
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.vendors DROP COLUMN bank_details;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE owner.owner_financial_accounts;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE financial.bank_accounts;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE financial.party_accounts IS 'Accounts money is paid into or out of: the agency''s collection accounts and the payout accounts of owners, vendors, renters and the tax authority. One row per bank account, mobile money wallet or other channel; kind drives the details shape. Formerly financial.payment_destination.';
COMMENT ON COLUMN financial.party_accounts.holder_type IS 'Who holds the account: agency, owner, vendor, renter, tax_authority, other.';
COMMENT ON COLUMN financial.party_accounts.holder_id IS 'The holder''s id in its module (the agency''s tenant id for agency accounts).';
COMMENT ON COLUMN financial.party_accounts.details IS 'Kind-specific fields that are not secret (bank name, account holder, provider, the last 4 digits of the number).';
COMMENT ON COLUMN financial.party_accounts.sensitive_details IS 'Account number, IBAN, SWIFT, routing number and RIB key, encrypted by the application (AES-256-GCM). NULL when encryption is disabled: they are then in details.';
COMMENT ON COLUMN financial.party_accounts.encryption_key_version IS 'Key version of sensitive_details. NULL when nothing is encrypted.';
COMMENT ON COLUMN financial.party_accounts.purposes IS 'collection (money comes in, agency accounts), payout (money goes out), or both.';
COMMENT ON COLUMN financial.party_accounts.bank_id IS 'The bank in financial.bank_catalog, when known.';
COMMENT ON COLUMN financial.party_accounts.show_on_documents IS 'Agency collection accounts: printed on contracts, rent notices and receipts.';
COMMENT ON COLUMN financial.party_accounts.sort_order IS 'Display order of the holder''s accounts.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE TABLE financial.bank_accounts (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    tenant_id uuid NOT NULL,
    account_name character varying(255) NOT NULL,
    account_type character varying(50) NOT NULL,
    bank_name character varying(255) NOT NULL,
    account_number character varying(255),
    iban character varying(50),
    swift_code character varying(20),
    routing_number character varying(20),
    currency character varying(3) DEFAULT 'XOF'::character varying,
    current_balance numeric(15,2) DEFAULT 0,
    is_active boolean DEFAULT true,
    is_default boolean DEFAULT false,
    notes text,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    CONSTRAINT bank_accounts_pkey PRIMARY KEY (id),
    CONSTRAINT bank_accounts_tenant_id_account_number_bank_name_key UNIQUE (tenant_id, account_number, bank_name),
    CONSTRAINT bank_accounts_account_type_check CHECK (((account_type)::text = ANY ((ARRAY['checking'::character varying, 'savings'::character varying, 'investment'::character varying, 'credit'::character varying, 'other'::character varying])::text[])))
);
CREATE INDEX idx_bank_accounts_default ON financial.bank_accounts USING btree (tenant_id, is_default) WHERE (is_default = true);
CREATE INDEX idx_bank_accounts_tenant ON financial.bank_accounts USING btree (tenant_id);
ALTER TABLE financial.bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE ONLY financial.bank_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.bank_accounts USING ((tenant_id = app.current_tenant()));
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE financial.bank_accounts TO app_user;
GRANT SELECT ON TABLE financial.bank_accounts TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE owner.owner_financial_accounts (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    owner_id uuid NOT NULL,
    account_name character varying(255) NOT NULL,
    account_type character varying(50) NOT NULL,
    bank_name character varying(255),
    account_number character varying(255),
    iban character varying(50),
    swift_code character varying(20),
    routing_number character varying(20),
    is_primary boolean DEFAULT false,
    is_active boolean DEFAULT true,
    currency character varying(3) DEFAULT 'XOF'::character varying,
    notes text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    account_number_encrypted bytea,
    iban_encrypted bytea,
    swift_code_encrypted bytea,
    routing_number_encrypted bytea,
    encryption_key_version integer,
    data_encryption_status character varying(20) DEFAULT 'plaintext'::character varying,
    CONSTRAINT owner_financial_accounts_pkey PRIMARY KEY (id),
    CONSTRAINT owner_financial_accounts_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE,
    CONSTRAINT owner_financial_accounts_account_type_check CHECK (((account_type)::text = ANY ((ARRAY['bank'::character varying, 'mobile_money'::character varying, 'cash'::character varying, 'other'::character varying])::text[])))
);
CREATE INDEX idx_owner_financial_accounts_key_version ON owner.owner_financial_accounts USING btree (encryption_key_version) WHERE (encryption_key_version IS NOT NULL);
CREATE INDEX idx_owner_financial_accounts_owner ON owner.owner_financial_accounts USING btree (owner_id);
CREATE INDEX idx_owner_financial_accounts_primary ON owner.owner_financial_accounts USING btree (owner_id, is_primary) WHERE (is_primary = true);
CREATE UNIQUE INDEX idx_owner_financial_accounts_unique ON owner.owner_financial_accounts USING btree (owner_id, account_number) WHERE (account_number IS NOT NULL);
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE owner.owner_financial_accounts TO app_user;
GRANT SELECT ON TABLE owner.owner_financial_accounts TO app_readonly;
-- +goose StatementEnd

-- Owner payout schedules can only point to owner accounts again; links to
-- accounts that cannot be carried back are cleared.
-- +goose StatementBegin
ALTER TABLE owner.payment_schedules DROP CONSTRAINT fk_payment_schedules_bank_account;
UPDATE owner.payment_schedules SET bank_account_id = NULL WHERE bank_account_id IS NOT NULL;
ALTER TABLE owner.payment_schedules ADD CONSTRAINT fk_payment_schedules_bank_account
    FOREIGN KEY (bank_account_id) REFERENCES owner.owner_financial_accounts(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.vendors ADD COLUMN bank_details jsonb;
COMMENT ON COLUMN financial.vendors.bank_details IS 'JSONB: bank name, account number, IBAN, SWIFT, routing — stored encrypted at rest by the storage layer.';
UPDATE financial.vendors v
SET bank_details = jsonb_strip_nulls(jsonb_build_object(
        'bank_name', pa.details->>'bank_name',
        'account_number', pa.details->>'account_number',
        'account_holder', pa.details->>'account_name',
        'iban', pa.details->>'iban',
        'swift_code', pa.details->>'swift_code',
        'routing_code', pa.details->>'routing_number'))
FROM financial.party_accounts pa
WHERE pa.tenant_id = v.tenant_id AND pa.holder_type = 'vendor' AND pa.holder_id = v.id
  AND pa.kind = 'bank_transfer' AND pa.is_primary AND pa.active;
-- The accounts just moved back into vendors.bank_details leave the table, so
-- a later Up does not copy them twice.
DELETE FROM financial.party_accounts pa
USING financial.vendors v
WHERE pa.tenant_id = v.tenant_id AND pa.holder_type = 'vendor' AND pa.holder_id = v.id
  AND pa.kind = 'bank_transfer' AND pa.is_primary AND pa.active AND v.bank_details IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM financial.party_accounts WHERE holder_type = 'agency';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_accounts DROP CONSTRAINT party_accounts_bank_id_fkey;
ALTER TABLE financial.party_accounts DROP CONSTRAINT party_accounts_purposes_check;
ALTER TABLE financial.party_accounts
    DROP COLUMN purposes,
    DROP COLUMN bank_id,
    DROP COLUMN sensitive_details,
    DROP COLUMN encryption_key_version,
    DROP COLUMN show_on_documents,
    DROP COLUMN sort_order,
    DROP COLUMN notes;
ALTER TABLE financial.party_accounts DROP CONSTRAINT party_accounts_holder_type_check;
ALTER TABLE financial.party_accounts RENAME CONSTRAINT party_accounts_kind_check TO payment_destination_kind_check;
ALTER TABLE financial.party_accounts RENAME CONSTRAINT party_accounts_pkey TO payment_destination_pkey;
ALTER INDEX financial.idx_party_accounts_active RENAME TO idx_payment_destination_active;
ALTER INDEX financial.idx_party_accounts_holder RENAME TO idx_payment_destination_payee;
ALTER INDEX financial.idx_party_accounts_primary RENAME TO idx_payment_destination_primary;
ALTER INDEX financial.idx_party_accounts_tenant RENAME TO idx_payment_destination_tenant;
ALTER TABLE financial.party_accounts RENAME COLUMN holder_type TO payee_type;
ALTER TABLE financial.party_accounts RENAME COLUMN holder_id TO payee_id;
ALTER TABLE financial.party_accounts RENAME COLUMN holder_name TO payee_name;
ALTER TABLE financial.party_accounts ADD CONSTRAINT payment_destination_payee_type_check
    CHECK ((payee_type = ANY (ARRAY['owner'::text, 'vendor'::text, 'renter'::text, 'tax_authority'::text, 'other'::text])));
ALTER TABLE financial.party_accounts RENAME TO payment_destination;
COMMENT ON TABLE financial.payment_destination IS 'Unified registry of payee payment destinations. One row per bank account, mobile money wallet, or other payment channel. Kind drives the details shape.';
COMMENT ON COLUMN financial.payment_destination.payee_type IS 'Category of the payee: owner, vendor, renter, tax_authority, other.';
COMMENT ON COLUMN financial.payment_destination.payee_id IS 'UUID of the payee record in the appropriate module table.';
COMMENT ON COLUMN financial.payment_destination.details IS 'Kind-specific sub-fields stored as JSONB. Schema enforced by domain code.';
-- +goose StatementEnd

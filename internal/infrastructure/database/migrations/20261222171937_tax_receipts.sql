-- Migration: DGI receipts (property tax redesign P0.4d)
--
--   * tax.tax_receipts: a DGI receipt (quittance) as its own record: the number as printed, date, accounting post,
--     payer, payment mode and reference, amount and file. Status reading (the DGI lookup is under way),
--     to_complete (only its file is in; the agent types the rest), received, verified. verified_source says
--     whether an agent or the DGI verified it. The dgi_link and lookup columns serve the later lookup job.
--     A number is unique per tenant and accounting post.
--   * tax.tax_receipt_lines: one row per payment the receipt proves: a Payment Center allocation or a payment
--     outside the Payment Center (tax.tax_payments). A payment is proven by one receipt only.
--   * receipt_id on tax.tax_payment_allocations and tax.tax_payments. The allocation's own receipt columns
--     (number, date, document, verified by and at) duplicated the receipt record and give way to it; its
--     receipt_status stays the field every screen reads.
--   * Backfill: the payments by the owner (source owner_direct, not cancelled) typed with a receipt number get
--     one receipt per tenant, accounting post and number (status received, no file), with their lines.
-- FORCE RLS on tenant_id with app.current_tenant(); grants for app_user and app_readonly; migration_role-runnable
-- and idempotent. Money is minor units.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_receipts (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    number               text NOT NULL DEFAULT '',
    receipt_date         date,
    accounting_post      text NOT NULL DEFAULT '',
    taxpayer_profile_id  uuid REFERENCES tax.property_tax_accounts (id),
    payer_name           text NOT NULL DEFAULT '',
    payment_mode         text NOT NULL DEFAULT '',
    payment_reference    text NOT NULL DEFAULT '',
    amount               bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency             varchar(3) NOT NULL,
    file_id              uuid,
    photo_file_id        uuid,
    status               text NOT NULL DEFAULT 'received' CHECK (status IN ('reading', 'to_complete', 'received', 'verified')),
    verified_by          uuid,
    verified_at          timestamptz,
    verified_source      text CHECK (verified_source IS NULL OR verified_source IN ('agent', 'dgi')),
    dgi_link             text,
    lookup_attempts      integer NOT NULL DEFAULT 0,
    lookup_error         text,
    lookup_at            timestamptz,
    notes                text NOT NULL DEFAULT '',
    created_by           uuid NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_receipts_number_unique
    ON tax.tax_receipts (tenant_id, accounting_post, number) WHERE number <> '';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_receipts_list ON tax.tax_receipts (tenant_id, receipt_date DESC, id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_receipts_profile ON tax.tax_receipts (tenant_id, taxpayer_profile_id) WHERE taxpayer_profile_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_receipt_lines (
    id              uuid PRIMARY KEY,
    tenant_id       uuid NOT NULL,
    receipt_id      uuid NOT NULL REFERENCES tax.tax_receipts (id) ON DELETE CASCADE,
    allocation_id   uuid REFERENCES tax.tax_payment_allocations (id),
    payment_id      uuid REFERENCES tax.tax_payments (id),
    article_number  text NOT NULL DEFAULT '',
    amount          bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    position        integer NOT NULL DEFAULT 1 CHECK (position > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tax_receipt_lines_one_payment CHECK ((allocation_id IS NULL) <> (payment_id IS NULL))
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_receipt_lines_allocation_unique ON tax.tax_receipt_lines (allocation_id) WHERE allocation_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_receipt_lines_payment_unique ON tax.tax_receipt_lines (payment_id) WHERE payment_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_receipt_lines_receipt ON tax.tax_receipt_lines (tenant_id, receipt_id, position);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations ADD COLUMN IF NOT EXISTS receipt_id uuid REFERENCES tax.tax_receipts (id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ADD COLUMN IF NOT EXISTS receipt_id uuid REFERENCES tax.tax_receipts (id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payment_allocations_receipt ON tax.tax_payment_allocations (tenant_id, receipt_id) WHERE receipt_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payments_receipt ON tax.tax_payments (tenant_id, receipt_id) WHERE receipt_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations
    DROP COLUMN IF EXISTS receipt_number,
    DROP COLUMN IF EXISTS receipt_date,
    DROP COLUMN IF EXISTS receipt_document_id,
    DROP COLUMN IF EXISTS receipt_verified_by,
    DROP COLUMN IF EXISTS receipt_verified_at;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_receipts ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_receipts FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_receipts;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_receipts
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_receipt_lines ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_receipt_lines FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_receipt_lines;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_receipt_lines
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_receipts TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_receipt_lines TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_receipts TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_receipt_lines TO app_readonly;
-- +goose StatementEnd

-- Backfill: one receipt per tenant, accounting post and number over the payments by the owner typed with one.
-- +goose StatementBegin
INSERT INTO tax.tax_receipts (id, tenant_id, number, receipt_date, accounting_post, taxpayer_profile_id, amount, currency, status,
                              created_by, created_at, updated_at)
SELECT gen_random_uuid(), p.tenant_id, trim(p.receipt_number), min(p.payment_date),
       COALESCE(upper(trim(p.metadata->>'accounting_post')), ''), (array_agg(p.tax_account_id ORDER BY p.created_at, p.id))[1],
       sum(p.payment_amount_amount), COALESCE((array_agg(p.payment_amount_currency ORDER BY p.created_at, p.id))[1], 'XOF'), 'received',
       (array_agg(p.created_by ORDER BY p.created_at, p.id))[1], min(p.created_at), now()
FROM tax.tax_payments p
WHERE p.source = 'owner_direct' AND p.status <> 'cancelled' AND COALESCE(trim(p.receipt_number), '') <> '' AND p.receipt_id IS NULL
GROUP BY p.tenant_id, COALESCE(upper(trim(p.metadata->>'accounting_post')), ''), trim(p.receipt_number)
ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_payments p
SET receipt_id = r.id
FROM tax.tax_receipts r
WHERE p.source = 'owner_direct' AND p.status <> 'cancelled' AND p.receipt_id IS NULL AND COALESCE(trim(p.receipt_number), '') <> ''
  AND r.tenant_id = p.tenant_id AND r.number = trim(p.receipt_number)
  AND r.accounting_post = COALESCE(upper(trim(p.metadata->>'accounting_post')), '');
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO tax.tax_receipt_lines (id, tenant_id, receipt_id, payment_id, article_number, amount, position)
SELECT gen_random_uuid(), p.tenant_id, p.receipt_id, p.id,
       COALESCE((SELECT tn.article_number FROM tax.tax_notices tn
                  WHERE tn.tenant_id = p.tenant_id AND tn.dossier_id = p.dossier_id AND tn.status <> 'cancelled' AND tn.article_number <> ''
                  ORDER BY tn.issue_date, tn.created_at LIMIT 1), ''),
       p.payment_amount_amount,
       row_number() OVER (PARTITION BY p.receipt_id ORDER BY p.created_at, p.id)::int
FROM tax.tax_payments p
WHERE p.receipt_id IS NOT NULL AND p.source = 'owner_direct'
ON CONFLICT DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE tax.tax_receipts IS 'A DGI receipt (quittance): the number as printed, post, payer, amount and file; reading, to_complete, received or verified (property tax redesign P0.4d).';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE tax.tax_receipt_lines IS 'One payment a DGI receipt proves: a Payment Center allocation or a payment outside it; a payment is proven by one receipt only.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations
    ADD COLUMN IF NOT EXISTS receipt_number varchar(100),
    ADD COLUMN IF NOT EXISTS receipt_date date,
    ADD COLUMN IF NOT EXISTS receipt_document_id uuid,
    ADD COLUMN IF NOT EXISTS receipt_verified_by uuid,
    ADD COLUMN IF NOT EXISTS receipt_verified_at timestamptz;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_payments_receipt;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_payment_allocations_receipt;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP COLUMN IF EXISTS receipt_id;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations DROP COLUMN IF EXISTS receipt_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_receipt_lines;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_receipts;
-- +goose StatementEnd

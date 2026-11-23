-- +goose Up
-- Migration: Create tax.tax_notices
-- Purpose: The TaxNotice domain + its repository (and the import tax-notice entity resolver via
--   ConsolidatedTaxService.FindTaxNoticeByNumber) target tax.tax_notices, but NO migration ever
--   created the table — it relied on GORM AutoMigrate, which does not run on fresh/prod. Verified
--   on PRODUCTION 2026-10-03: the table does not exist (0 data), so any tax-notice lookup errors
--   ("relation tax.tax_notices does not exist"). This creates it to match the domain entity so the
--   feature works and the repo can move to sqlc. Columns follow the TaxNotice struct; instants are
--   TIMESTAMPTZ (dates stored UTC, presented in the user tz); Amount is a nullable jsonb Money.
--   FORCE ROW LEVEL SECURITY with the standard tenant_isolation policy; explicit app_user grant
--   (mirrors import_management.import_skipped_rows / the other FORCE-RLS tax tables).
-- Date: 2026-10-03

CREATE TABLE IF NOT EXISTS tax.tax_notices (
    id                UUID PRIMARY KEY DEFAULT public.uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    tax_account_id    UUID NOT NULL,
    notice_number     VARCHAR(100) NOT NULL,
    notice_type       VARCHAR(50),
    status            VARCHAR(20) NOT NULL DEFAULT 'pending',
    issue_date        TIMESTAMPTZ NOT NULL,
    due_date          TIMESTAMPTZ,
    title             TEXT NOT NULL,
    description       TEXT,
    amount            JSONB,
    document_url      TEXT,
    response_required BOOLEAN NOT NULL DEFAULT false,
    response_date     TIMESTAMPTZ,
    issued_by         TEXT,
    processed_by      UUID,
    notes             TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by        UUID NOT NULL,
    updated_by        UUID
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tax_notices_notice_number ON tax.tax_notices(notice_number);
CREATE INDEX IF NOT EXISTS idx_tax_notices_account ON tax.tax_notices(tax_account_id);
CREATE INDEX IF NOT EXISTS idx_tax_notices_tenant ON tax.tax_notices(tenant_id);

-- RLS: app_user may only see its current tenant's rows (app.current_tenant() reads the
-- app.current_tenant_id GUC set by the pgx tenant tx). FORCE so the owner is subject too.
ALTER TABLE tax.tax_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_notices FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tax.tax_notices
    FOR ALL USING (tenant_id = app.current_tenant());

-- The pgx pilot pool writes AS app_user (SET ROLE); grant it DML on the new table.
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_notices TO app_user;

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_notices;
DROP TABLE IF EXISTS tax.tax_notices;

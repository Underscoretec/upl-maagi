-- Migration: DGI notices store one amount line per tax (property tax P0.2b, country abstraction §3.2)
-- Purpose: the taxes of a year are the categories of its rule set (country pack data), so a notice can no
--   longer have one fixed column per Côte d'Ivoire tax. tax.tax_notice_lines holds one line per tax
--   (component_code: a rule set category such as irf, ipf, tvha, or the generic penalties) with its amount
--   in minor units. Existing amounts move into lines, then the fixed columns are dropped. The notice keeps
--   its currency, source, verification and its total in tax.tax_notices.amount.
-- Date: 2026-12-19
-- migration_role-runnable. The down section restores the columns and moves the four known taxes back.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_notice_lines (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL,
    notice_id       uuid NOT NULL REFERENCES tax.tax_notices (id) ON DELETE CASCADE,
    component_code  text NOT NULL CHECK (component_code ~ '^[a-z][a-z0-9_]{0,39}$'),
    amount          bigint NOT NULL CHECK (amount >= 0),
    created_at      timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_notice_lines_component ON tax.tax_notice_lines (notice_id, component_code);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_notice_lines_tenant ON tax.tax_notice_lines (tenant_id, notice_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notice_lines ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notice_lines FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_notice_lines;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_notice_lines
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
-- Existing notices: one line per non-zero amount, each with its notice's tenant. Runs as migration_role,
-- which has BYPASSRLS, so the forced tenant policies on both tables do not hide rows here.
INSERT INTO tax.tax_notice_lines (tenant_id, notice_id, component_code, amount)
SELECT n.tenant_id, n.id, c.code, c.amount
FROM tax.tax_notices n
CROSS JOIN LATERAL (VALUES ('irf', n.irf_amount), ('ipf', n.ipf_amount), ('tvha', n.tvha_amount), ('penalties', n.penalties_amount)) AS c(code, amount)
WHERE n.dossier_id IS NOT NULL AND c.amount > 0
ON CONFLICT (notice_id, component_code) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_amounts_check,
    DROP COLUMN IF EXISTS irf_amount,
    DROP COLUMN IF EXISTS ipf_amount,
    DROP COLUMN IF EXISTS tvha_amount,
    DROP COLUMN IF EXISTS penalties_amount;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    ADD COLUMN IF NOT EXISTS irf_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS ipf_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tvha_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS penalties_amount bigint NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_notices n SET
    irf_amount = COALESCE((SELECT l.amount FROM tax.tax_notice_lines l WHERE l.notice_id = n.id AND l.component_code = 'irf'), 0),
    ipf_amount = COALESCE((SELECT l.amount FROM tax.tax_notice_lines l WHERE l.notice_id = n.id AND l.component_code = 'ipf'), 0),
    tvha_amount = COALESCE((SELECT l.amount FROM tax.tax_notice_lines l WHERE l.notice_id = n.id AND l.component_code = 'tvha'), 0),
    penalties_amount = COALESCE((SELECT l.amount FROM tax.tax_notice_lines l WHERE l.notice_id = n.id AND l.component_code = 'penalties'), 0)
WHERE n.dossier_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_amounts_check,
    ADD CONSTRAINT tax_notices_amounts_check CHECK (irf_amount >= 0 AND ipf_amount >= 0 AND tvha_amount >= 0 AND penalties_amount >= 0);
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_notice_lines;
-- +goose StatementEnd

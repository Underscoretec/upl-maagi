-- Migration: tax notices entered as printed (property tax redesign P0.2d)
-- Purpose: a notice line carries the tax authority's nature code and label (as printed), the base, the rate
--   in basis points and the amount; its component (a rule set category, or penalties) comes from the
--   country pack's mapping of nature codes and is empty when no component fits. Lines recorded before keep
--   their component and have no nature code. A notice gains the article number the authority prints and
--   lines_status: 'to_complete' for a notice recorded by its total alone (migration of a past year), until
--   its lines are entered. The notice total stays in tax.tax_notices.amount ({amount, currency}).
-- Date: 2026-12-21
-- migration_role-runnable: only ALTERs and index changes on tables owned by the migration role; no new table
--   (row-level security and grants of both tables are unchanged).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    ADD COLUMN IF NOT EXISTS article_number text,
    ADD COLUMN IF NOT EXISTS lines_status text NOT NULL DEFAULT 'complete';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_lines_status_check,
    ADD CONSTRAINT tax_notices_lines_status_check CHECK (lines_status IN ('complete', 'to_complete')),
    DROP CONSTRAINT IF EXISTS tax_notices_article_number_check,
    ADD CONSTRAINT tax_notices_article_number_check CHECK (article_number IS NULL OR article_number ~ '^[0-9]{1,30}$');
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notice_lines
    ALTER COLUMN component_code DROP NOT NULL,
    ADD COLUMN IF NOT EXISTS position integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS nature_code text,
    ADD COLUMN IF NOT EXISTS nature_label text,
    ADD COLUMN IF NOT EXISTS base_amount bigint,
    ADD COLUMN IF NOT EXISTS rate_bps integer;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notice_lines
    DROP CONSTRAINT IF EXISTS tax_notice_lines_nature_code_check,
    ADD CONSTRAINT tax_notice_lines_nature_code_check CHECK (nature_code IS NULL OR nature_code ~ '^[0-9A-Za-z]{1,10}$'),
    DROP CONSTRAINT IF EXISTS tax_notice_lines_nature_label_check,
    ADD CONSTRAINT tax_notice_lines_nature_label_check CHECK (nature_label IS NULL OR length(nature_label) <= 200),
    DROP CONSTRAINT IF EXISTS tax_notice_lines_base_check,
    ADD CONSTRAINT tax_notice_lines_base_check CHECK (base_amount IS NULL OR base_amount >= 0),
    DROP CONSTRAINT IF EXISTS tax_notice_lines_rate_check,
    ADD CONSTRAINT tax_notice_lines_rate_check CHECK (rate_bps IS NULL OR (rate_bps >= 0 AND rate_bps <= 100000)),
    DROP CONSTRAINT IF EXISTS tax_notice_lines_identity_check,
    ADD CONSTRAINT tax_notice_lines_identity_check CHECK (component_code IS NOT NULL OR nature_code IS NOT NULL);
-- +goose StatementEnd

-- +goose StatementBegin
-- Existing lines keep their component (no nature code) and are numbered in their current order.
UPDATE tax.tax_notice_lines l SET position = o.pos
FROM (SELECT id, (row_number() OVER (PARTITION BY notice_id ORDER BY created_at, component_code))::int AS pos
      FROM tax.tax_notice_lines) o
WHERE o.id = l.id AND l.position = 0;
-- +goose StatementEnd

-- +goose StatementBegin
-- A component may appear once among the lines recorded by component; lines entered as printed may share a
-- component (two nature codes of the same tax).
DROP INDEX IF EXISTS tax.tax_notice_lines_component;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_notice_lines_component ON tax.tax_notice_lines (notice_id, component_code)
    WHERE nature_code IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- A notice's total is tax.tax_notices.amount; fill it from the lines where an older row lacks it.
UPDATE tax.tax_notices n
SET amount = jsonb_build_object('amount', COALESCE((SELECT SUM(l.amount) FROM tax.tax_notice_lines l WHERE l.notice_id = n.id), 0),
                                'currency', n.currency)
WHERE n.dossier_id IS NOT NULL AND (n.amount IS NULL OR NOT (n.amount ? 'amount'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Lines without a component cannot go back; lines sharing a component are merged into the first.
DELETE FROM tax.tax_notice_lines WHERE component_code IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_notice_lines l SET amount = s.total
FROM (SELECT notice_id, component_code, SUM(amount) AS total, (array_agg(id ORDER BY position, created_at))[1] AS keep_id
      FROM tax.tax_notice_lines GROUP BY notice_id, component_code HAVING count(*) > 1) s
WHERE l.id = s.keep_id;
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM tax.tax_notice_lines l
USING (SELECT notice_id, component_code, (array_agg(id ORDER BY position, created_at))[1] AS keep_id
       FROM tax.tax_notice_lines GROUP BY notice_id, component_code HAVING count(*) > 1) s
WHERE l.notice_id = s.notice_id AND l.component_code = s.component_code AND l.id <> s.keep_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.tax_notice_lines_component;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_notice_lines_component ON tax.tax_notice_lines (notice_id, component_code);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notice_lines
    DROP CONSTRAINT IF EXISTS tax_notice_lines_identity_check,
    DROP CONSTRAINT IF EXISTS tax_notice_lines_rate_check,
    DROP CONSTRAINT IF EXISTS tax_notice_lines_base_check,
    DROP CONSTRAINT IF EXISTS tax_notice_lines_nature_label_check,
    DROP CONSTRAINT IF EXISTS tax_notice_lines_nature_code_check,
    DROP COLUMN IF EXISTS rate_bps,
    DROP COLUMN IF EXISTS base_amount,
    DROP COLUMN IF EXISTS nature_label,
    DROP COLUMN IF EXISTS nature_code,
    DROP COLUMN IF EXISTS position,
    ALTER COLUMN component_code SET NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices
    DROP CONSTRAINT IF EXISTS tax_notices_article_number_check,
    DROP CONSTRAINT IF EXISTS tax_notices_lines_status_check,
    DROP COLUMN IF EXISTS lines_status,
    DROP COLUMN IF EXISTS article_number;
-- +goose StatementEnd

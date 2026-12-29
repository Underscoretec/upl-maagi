-- +goose Up
-- Property tax redesign P0.4e (product owner 2026-12-26): the agency confirms what each property tax expense paid,
-- since the imported expense carries only the statement's date. Besides a tax file of the statement's year or the
-- year before, an expense can be set aside as paying an earlier year already covered by the DGI account statement
-- (kind earlier_year, no tax file, no payment written).

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'tax_file'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links ALTER COLUMN dossier_id DROP NOT NULL
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links ADD CONSTRAINT tax_expense_links_kind
    CHECK ((kind = 'tax_file' AND dossier_id IS NOT NULL) OR (kind = 'earlier_year' AND dossier_id IS NULL))
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.tax_expense_links WHERE kind = 'earlier_year'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links DROP CONSTRAINT IF EXISTS tax_expense_links_kind
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links ALTER COLUMN dossier_id SET NOT NULL
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links DROP COLUMN IF EXISTS kind
-- +goose StatementEnd

-- +goose Up
-- Property tax redesign P0.2e: a DGI notice records the instalment terms printed on it (its footer: four
-- instalments for individuals, two for individual enterprises and companies). The value is the country pack's
-- instalment split category (calendar.instalment_splits[].taxpayer_category); empty for notices recorded before
-- P0.2e, whose terms are read from the taxpayer's category as before.
ALTER TABLE tax.tax_notices ADD COLUMN IF NOT EXISTS instalment_terms text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE tax.tax_notices DROP COLUMN IF EXISTS instalment_terms;

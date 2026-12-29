-- +goose Up
-- Property tax redesign P0.4e: the opening position import (it replaces the old tax_records import). A tax file
-- keeps the amount communicated to the owner before the notice (the estimate), last year's tax when last year has
-- no tax file (for the register's comparison), and the agency's internal note (never shown to the owner).

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers ADD COLUMN IF NOT EXISTS estimated_total bigint
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers ADD COLUMN IF NOT EXISTS previous_year_total bigint
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers ADD COLUMN IF NOT EXISTS internal_note text NOT NULL DEFAULT ''
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers DROP COLUMN IF EXISTS internal_note
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers DROP COLUMN IF EXISTS previous_year_total
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers DROP COLUMN IF EXISTS estimated_total
-- +goose StatementEnd

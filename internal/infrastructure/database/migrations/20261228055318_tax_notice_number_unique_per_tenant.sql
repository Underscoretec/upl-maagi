-- +goose Up
-- Property tax redesign P0.4e: a notice number is unique within an agency among notices that are not cancelled. The
-- baseline index made it unique across every agency and kept cancelled notices, so two agencies could not record the
-- same printed notice, and a notice corrected by cancelling it could not be recorded again under its own number.

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.idx_tax_notices_notice_number
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS idx_tax_notices_notice_number ON tax.tax_notices (tenant_id, notice_number) WHERE status <> 'cancelled'
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS tax.idx_tax_notices_notice_number
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS idx_tax_notices_notice_number ON tax.tax_notices (notice_number)
-- +goose StatementEnd

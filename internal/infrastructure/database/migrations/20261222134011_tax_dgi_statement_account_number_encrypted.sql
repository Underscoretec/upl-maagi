-- Migration: the DGI account statement's taxpayer account number is encrypted (property tax redesign P0.4f)
--
-- The taxpayer account number (NCC) is stored encrypted on the taxpayer profile; the statement now stores the
-- number typed from the paper statement the same way, encrypted by the application's field encryptor, and the
-- service checks it against the profile's. The plain column held only test statements typed on development.
-- migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements ADD COLUMN IF NOT EXISTS taxpayer_account_number_encrypted bytea;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements DROP COLUMN IF EXISTS taxpayer_account_number;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN tax.dgi_account_statements.taxpayer_account_number_encrypted IS 'The taxpayer account number (NCC) as printed on the statement, encrypted by the application. Checked against the taxpayer profile''s number.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements ADD COLUMN IF NOT EXISTS taxpayer_account_number text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements DROP COLUMN IF EXISTS taxpayer_account_number_encrypted;
-- +goose StatementEnd

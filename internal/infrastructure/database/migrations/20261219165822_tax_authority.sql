-- Migration: the tax authority comes from the country pack (property tax redesign P0.2b, design §3.2 part 3).
-- Purpose:
--   * Côte d'Ivoire's pack gets tax.authority: name and short name per language, the label of the taxpayer
--     identifier (NCC), and the tax centres and accounting posts an agency picks from. A later change to the
--     authority replaces the whole object with the same statement.
--   * Column names no longer say DGI: property_fiscal_profiles.dgi_fiscal_reference becomes
--     authority_fiscal_reference and taxable_assets.dgi_reference becomes authority_reference.
--   * The notices recorded on yearly tax files were titled "DGI notice <number>"; their title is the notice
--     number.
-- Fresh databases get the same authority from configs/reference/country_profiles.json.
-- Date: 2026-12-19
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.property_fiscal_profiles RENAME COLUMN dgi_fiscal_reference TO authority_fiscal_reference;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_assets RENAME COLUMN dgi_reference TO authority_reference;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_notices
SET title = notice_number
WHERE dossier_id IS NOT NULL AND title = 'DGI notice ' || notice_number;
-- +goose StatementEnd

-- +goose StatementBegin
-- tax.authority: replaced as a whole (the authority is one object, not a list of versioned entries).
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{tax,authority}', src.v, true)
FROM (SELECT $authority${"name": {"en": "General Tax Directorate", "fr": "Direction Générale des Impôts"}, "short_name": {"en": "DGI", "fr": "DGI"}, "identifier_label": {"en": "Taxpayer account number (NCC)", "fr": "Numéro de compte contribuable (NCC)"}, "identifier_example": "1234567A", "tax_centres": [{"code": "abidjan_plateau", "name": "Abidjan Plateau", "city": "Abidjan"}, {"code": "abidjan_cocody", "name": "Abidjan Cocody", "city": "Abidjan"}, {"code": "abidjan_marcory", "name": "Abidjan Marcory", "city": "Abidjan"}, {"code": "abidjan_yopougon", "name": "Abidjan Yopougon", "city": "Abidjan"}, {"code": "abidjan_koumassi", "name": "Abidjan Koumassi", "city": "Abidjan"}, {"code": "abidjan_port_bouet", "name": "Abidjan Port-Bouët", "city": "Abidjan"}], "accounting_posts": [], "source": "MAAGI starting list of Abidjan tax centres (19 Dec 2026), unverified: complete and confirm with the DGI's published list of tax centres."}$authority$::jsonb AS v) AS src
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND cp.config ? 'tax';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{tax,authority}'
WHERE scope_level = 'country' AND country_code = 'CI' AND config ? 'tax';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_notices
SET title = 'DGI notice ' || notice_number
WHERE dossier_id IS NOT NULL AND title = notice_number;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.taxable_assets RENAME COLUMN authority_reference TO dgi_reference;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_fiscal_profiles RENAME COLUMN authority_fiscal_reference TO dgi_fiscal_reference;
-- +goose StatementEnd

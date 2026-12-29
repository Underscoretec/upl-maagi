-- Migration: legal form on owners and renters
-- Purpose: how an organisation owner or renter is organised (owner and renter onboarding redesign §3.2,
--   increment O2), as a code of the country pack's legal forms (UI schema business_registration, field
--   legal_form: sarl, sa_..., sas, gie, sci, other...). Natural persons have none.
--   - owner.owners.legal_form and rental.renters.legal_form (nullable).
--   - Company owners and renters whose name starts with "SCI" get legal_form = sci; the SCI kind stays on
--     the owner's tax profile (taxpayer subcategory).
--   - The Côte d'Ivoire pack's legal forms gain sci (France has it already); the seeder is seed-once, so
--     the existing pack is updated here.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS legal_form varchar(40)
    CONSTRAINT chk_owners_legal_form CHECK (legal_form ~ '^[a-z][a-z0-9_]{0,39}$');
ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS legal_form varchar(40)
    CONSTRAINT chk_renters_legal_form CHECK (legal_form ~ '^[a-z][a-z0-9_]{0,39}$');
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{ui_schemas,business_registration,fields}', (
        SELECT jsonb_agg(CASE WHEN f->>'key' = 'legal_form'
                              THEN jsonb_set(f, '{options}', (
                                   SELECT jsonb_agg(o ORDER BY n)
                                   FROM (SELECT o, n FROM jsonb_array_elements(f->'options') WITH ORDINALITY AS x(o, n)
                                         WHERE o->>'value' <> 'other'
                                         UNION ALL
                                         SELECT '{"value": "sci", "label_key": "country_forms.business.legal_forms.sci", "translations": {"en": "SCI", "fr": "SCI"}, "aliases": ["S.C.I", "Société civile immobilière"]}'::jsonb, 1000
                                         UNION ALL
                                         SELECT o, 1001 FROM jsonb_array_elements(f->'options') AS y(o) WHERE o->>'value' = 'other') s))
                              ELSE f END ORDER BY i)
        FROM jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') WITH ORDINALITY AS z(f, i))),
    version = version + 1, updated_at = now()
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI'
  AND cp.config->'ui_schemas'->'business_registration'->'fields' IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') f,
                              jsonb_array_elements(f->'options') o
                  WHERE f->>'key' = 'legal_form' AND o->>'value' = 'sci');
-- +goose StatementEnd

-- +goose StatementBegin
-- Only in agencies whose country pack offers the legal form sci: the "SCI" name rule is not another
-- country's.
UPDATE owner.owners o SET legal_form = 'sci'
FROM tenant.organizations t
WHERE t.id = o.tenant_id AND o.owner_type = 'company' AND o.legal_form IS NULL
  AND o.company_name ~* '^\s*s\.?\s?c\.?\s?i\.?(\s|$)'
  AND EXISTS (SELECT 1 FROM config.country_profiles cp,
                     jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') f,
                     jsonb_array_elements(f->'options') opt
              WHERE cp.scope_level = 'country' AND cp.country_code = t.country
                AND f->>'key' = 'legal_form' AND opt->>'value' = 'sci');
UPDATE rental.renters r SET legal_form = 'sci'
FROM tenant.organizations t
WHERE t.id = r.tenant_id AND r.renter_type = 'company' AND r.legal_form IS NULL
  AND r.company_name ~* '^\s*s\.?\s?c\.?\s?i\.?(\s|$)'
  AND EXISTS (SELECT 1 FROM config.country_profiles cp,
                     jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') f,
                     jsonb_array_elements(f->'options') opt
              WHERE cp.scope_level = 'country' AND cp.country_code = t.country
                AND f->>'key' = 'legal_form' AND opt->>'value' = 'sci');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles AS cp
SET config = jsonb_set(cp.config, '{ui_schemas,business_registration,fields}', (
        SELECT jsonb_agg(CASE WHEN f->>'key' = 'legal_form'
                              THEN jsonb_set(f, '{options}', (SELECT COALESCE(jsonb_agg(o ORDER BY n), '[]'::jsonb)
                                   FROM jsonb_array_elements(f->'options') WITH ORDINALITY AS x(o, n) WHERE o->>'value' <> 'sci'))
                              ELSE f END ORDER BY i)
        FROM jsonb_array_elements(cp.config->'ui_schemas'->'business_registration'->'fields') WITH ORDINALITY AS z(f, i))),
    version = version + 1, updated_at = now()
WHERE cp.scope_level = 'country' AND cp.country_code = 'CI'
  AND cp.config->'ui_schemas'->'business_registration'->'fields' IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renters DROP COLUMN IF EXISTS legal_form;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS legal_form;
-- +goose StatementEnd

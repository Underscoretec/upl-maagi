-- Property declarations on the tax files (property tax redesign P1.3).

-- name: InsertPropertyDeclaration :exec
INSERT INTO tax.property_declarations (
    id, tenant_id, dossier_id, taxable_asset_id, taxpayer_profile_id, owner_id, fiscal_year, kind, status,
    declaration_category, trigger, trigger_note, effective_date, discovery_date, statutory_due_date, internal_targets,
    requires_owner_approval, currency, amendment_of, notes, created_by, created_at, updated_at
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('dossier_id'), sqlc.arg('taxable_asset_id'),
    sqlc.narg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('fiscal_year'), sqlc.arg('kind'), sqlc.arg('status'),
    sqlc.arg('declaration_category'), sqlc.arg('trigger'), sqlc.arg('trigger_note'), sqlc.narg('effective_date'),
    sqlc.narg('discovery_date'), sqlc.narg('statutory_due_date'), sqlc.arg('internal_targets'),
    sqlc.arg('requires_owner_approval'), sqlc.arg('currency'), sqlc.narg('amendment_of'), sqlc.arg('notes'),
    sqlc.narg('created_by'), now(), now()
);

-- name: UpdatePropertyDeclaration :execrows
UPDATE tax.property_declarations SET
    status = sqlc.arg('status'),
    review_outcome = sqlc.arg('review_outcome'),
    review_note = sqlc.arg('review_note'),
    reviewed_at = sqlc.narg('reviewed_at'),
    statutory_due_date = sqlc.narg('statutory_due_date'),
    requires_owner_approval = sqlc.arg('requires_owner_approval'),
    approval_requested_at = sqlc.narg('approval_requested_at'),
    approved_on = sqlc.narg('approved_on'),
    approval_note = sqlc.arg('approval_note'),
    approval_file_id = sqlc.narg('approval_file_id'),
    form = sqlc.arg('form'),
    form_prepared_at = sqlc.narg('form_prepared_at'),
    annual_rental_value = sqlc.arg('annual_rental_value'),
    currency = sqlc.arg('currency'),
    fee_scale = sqlc.arg('fee_scale'),
    fee_excl_vat = sqlc.arg('fee_excl_vat'),
    fee_vat = sqlc.arg('fee_vat'),
    fee_total = sqlc.arg('fee_total'),
    fee_policy = sqlc.arg('fee_policy'),
    fee_charged_at = sqlc.narg('fee_charged_at'),
    submitted_on = sqlc.narg('submitted_on'),
    submission_method = sqlc.arg('submission_method'),
    submission_reference = sqlc.arg('submission_reference'),
    submitted_by = sqlc.narg('submitted_by'),
    acknowledged_on = sqlc.narg('acknowledged_on'),
    acknowledgement_reference = sqlc.arg('acknowledgement_reference'),
    acknowledgement_file_id = sqlc.narg('acknowledgement_file_id'),
    notes = sqlc.arg('notes'),
    cancelled_reason = sqlc.arg('cancelled_reason'),
    updated_at = now()
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: GetPropertyDeclaration :one
SELECT * FROM tax.property_declarations
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: ListPropertyDeclarations :many
-- The declarations of a fiscal year (or every year), with the taxpayer and parcel the list shows. Filters are
-- optional; search is accent- and case-insensitive on the owner, the parcel and its properties.
SELECT sqlc.embed(pd),
       COALESCE(NULLIF(TRIM(COALESCE(o.company_name, '')), ''),
                TRIM(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       ta.label AS asset_label,
       ta.authority_reference AS asset_authority_reference
FROM tax.property_declarations pd
JOIN tax.taxable_assets ta ON ta.id = pd.taxable_asset_id AND ta.tenant_id = pd.tenant_id
LEFT JOIN owner.owners o ON o.id = pd.owner_id
WHERE pd.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('fiscal_year')::int IS NULL OR pd.fiscal_year = sqlc.narg('fiscal_year')::int)
  AND (sqlc.narg('status')::text IS NULL OR pd.status = sqlc.narg('status')::text)
  AND (sqlc.narg('kind')::text IS NULL OR pd.kind = sqlc.narg('kind')::text)
  AND (sqlc.narg('declaration_category')::text IS NULL OR pd.declaration_category = sqlc.narg('declaration_category')::text)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR pd.owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('dossier_id')::uuid IS NULL OR pd.dossier_id = sqlc.narg('dossier_id')::uuid)
  AND (sqlc.arg('include_cancelled')::boolean OR pd.status <> 'cancelled')
  AND (sqlc.narg('search')::text IS NULL
       OR app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                         || ' ' || COALESCE(o.owner_code, '') || ' ' || ta.label || ' ' || ta.authority_reference
                         || ' ' || COALESCE((SELECT string_agg(COALESCE(p.title, '') || ' ' || COALESCE(p.property_code, ''), ' ')
                                             FROM tax.taxable_asset_properties tap
                                             JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
                                             WHERE tap.tenant_id = pd.tenant_id AND tap.asset_id = pd.taxable_asset_id), ''))
          LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%')
ORDER BY COALESCE(pd.statutory_due_date, '9999-12-31'::date), owner_name, ta.label, pd.created_at;

-- name: GetDossierForDeclaration :one
-- A tax file with what a declaration needs: its fiscal year and country, parcel, taxpayer and profile category.
SELECT d.id, d.taxable_asset_id, ta.label AS asset_label, ta.authority_reference AS asset_authority_reference, d.taxpayer_profile_id, d.taxpayer_owner_id, d.status, d.currency,
       fy.fiscal_year, fy.country_code, fy.rule_set_id,
       COALESCE(pta.taxpayer_type::text, '')::text AS taxpayer_type,
       COALESCE(pta.taxpayer_subcategory, '')::text AS taxpayer_subcategory
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
WHERE d.id = sqlc.arg('id') AND d.tenant_id = sqlc.arg('tenant_id');

-- name: ListDossiersForDeclarationCampaign :many
-- The open tax files of a fiscal year with their taxpayer's profile category, and whether each already has an
-- annual declaration that is not cancelled.
SELECT d.id, d.taxable_asset_id, d.taxpayer_profile_id, d.taxpayer_owner_id, d.currency,
       COALESCE(pta.taxpayer_type::text, '')::text AS taxpayer_type,
       COALESCE(pta.taxpayer_subcategory, '')::text AS taxpayer_subcategory,
       EXISTS (SELECT 1 FROM tax.property_declarations pd
               WHERE pd.tenant_id = d.tenant_id AND pd.dossier_id = d.id AND pd.kind = 'annual'
                 AND pd.status <> 'cancelled')::boolean AS has_annual
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year = sqlc.arg('fiscal_year') AND d.status = 'open'
ORDER BY d.created_at;

-- name: GetDeclarationFormTaxpayer :one
-- The taxpayer part of a declaration form.
SELECT o.id,
       COALESCE(NULLIF(TRIM(COALESCE(o.company_name, '')), ''),
                TRIM(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')))::text AS name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       COALESCE(o.owner_type, '')::text AS owner_type,
       COALESCE(o.legal_form, '')::text AS legal_form,
       COALESCE(o.phone, '')::text AS phone,
       CASE WHEN COALESCE(o.email_is_synthetic, false) THEN '' ELSE COALESCE(o.email, '') END::text AS email,
       COALESCE(o.address_street, '')::text AS address_street,
       COALESCE(o.address_city, '')::text AS address_city
FROM owner.owners o
WHERE o.id = sqlc.arg('owner_id') AND o.tenant_id = sqlc.arg('tenant_id');

-- name: ListDeclarationFormProperties :many
-- The properties of a parcel, with what the form prints about each.
SELECT p.id, COALESCE(p.title, '')::text AS title, COALESCE(p.property_code, '')::text AS property_code,
       COALESCE(p.property_type::text, '')::text AS property_type,
       COALESCE(NULLIF(p.address_description, ''), p.address->>'street', '')::text AS address,
       COALESCE(p.city, '')::text AS city, COALESCE(p.municipality, '')::text AS municipality,
       COALESCE(p.district, '')::text AS district, COALESCE(p.neighborhood, '')::text AS neighborhood,
       COALESCE(p.estate, '')::text AS estate, COALESCE(p.lot_number, '')::text AS lot_number,
       COALESCE(p.block, '')::text AS block, COALESCE(p.parcel, '')::text AS parcel,
       COALESCE(p.section, '')::text AS section, COALESCE(p.title_deed_number, '')::text AS title_deed_number,
       COALESCE(p.land_registry_ref, '')::text AS land_registry_ref
FROM tax.taxable_asset_properties tap
JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
WHERE tap.tenant_id = sqlc.arg('tenant_id') AND tap.asset_id = sqlc.arg('asset_id')
GROUP BY p.id
ORDER BY p.title;

-- name: ListDeclarationFormLeases :many
-- The leases of a parcel's properties in force during a year (active, renewed, expired or terminated; drafts,
-- pending and cancelled ones left out), with the months of the year each covered and its monthly rent. A lease on a
-- unit counts only when the parcel holds the whole property or that unit.
SELECT l.id, l.lease_number, l.property_id, COALESCE(u.unit_number, '')::text AS unit,
       l.lease_type, l.start_date, COALESCE(l.termination_date, l.end_date) AS end_date,
       (l.monthly_rent->>'amount')::bigint AS monthly_rent,
       (SELECT count(*) FROM generate_series(make_date(sqlc.arg('year')::int, 1, 1)::timestamp,
                                            make_date(sqlc.arg('year')::int, 12, 1)::timestamp, interval '1 month') AS m
        WHERE l.start_date <= (m + interval '1 month - 1 day')::date
          AND COALESCE(l.termination_date, l.end_date) >= m::date)::int AS months_in_year,
       TRIM(CASE WHEN COALESCE(rr.renter_type, 'individual') NOT IN ('individual', 'individual_enterprise')
                 THEN COALESCE(rr.company_name, '')
                 ELSE COALESCE(rr.first_name, '') || ' ' || COALESCE(rr.last_name, '') END)::text AS renter_name
FROM rental.leases l
LEFT JOIN property.units u ON u.id = l.unit_id
LEFT JOIN rental.renters rr ON rr.id = l.renter_id
WHERE l.tenant_id = sqlc.arg('tenant_id')
  AND l.deleted_at IS NULL
  AND l.status IN ('active', 'renewed', 'expired', 'terminated')
  AND l.monthly_rent->>'currency' = sqlc.arg('currency')::text
  AND l.start_date <= make_date(sqlc.arg('year')::int, 12, 31)
  AND COALESCE(l.termination_date, l.end_date) >= make_date(sqlc.arg('year')::int, 1, 1)
  AND EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
              WHERE tap.tenant_id = l.tenant_id AND tap.asset_id = sqlc.arg('asset_id') AND tap.property_id = l.property_id
                AND (tap.unit_id IS NULL OR tap.unit_id = l.unit_id))
ORDER BY l.property_id, l.start_date;

-- name: GetFiscalYearRuleSet :one
-- The country and rule set of an agency's fiscal year.
SELECT country_code, rule_set_id FROM tax.fiscal_years
WHERE tenant_id = sqlc.arg('tenant_id') AND fiscal_year = sqlc.arg('fiscal_year');

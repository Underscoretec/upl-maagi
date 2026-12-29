-- dgi_account_statement.sql — DGI account statements typed by hand and recorded once (property tax redesign
-- P0.4f). tax.dgi_account_statements and tax.dgi_account_statement_rows are FORCE RLS; every query also
-- filters on tenant_id.

-- name: InsertDgiAccountStatement :exec
INSERT INTO tax.dgi_account_statements (
    id, tenant_id, taxpayer_profile_id, owner_id, taxpayer_account_number_encrypted, statement_at, tax_label, file_id, status, currency,
    total_issued, total_enforced, total_penalties, total_relief, total_allowances, total_transfers, total_paid,
    total_in_progress, total_remaining, created_by, created_at, updated_at, read_from_file, taxpayer_name_printed
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('taxpayer_account_number_encrypted'),
    sqlc.arg('statement_at'), sqlc.arg('tax_label'), sqlc.narg('file_id'), sqlc.arg('status'), sqlc.arg('currency'),
    sqlc.arg('total_issued'), sqlc.arg('total_enforced'), sqlc.arg('total_penalties'), sqlc.arg('total_relief'),
    sqlc.arg('total_allowances'), sqlc.arg('total_transfers'), sqlc.arg('total_paid'), sqlc.arg('total_in_progress'),
    sqlc.arg('total_remaining'), sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'),
    sqlc.arg('read_from_file'), sqlc.arg('taxpayer_name_printed')
);

-- name: UpdateDgiAccountStatementDraft :execrows
-- Replaces a draft's header and total row. Touches nothing once the statement is recorded.
UPDATE tax.dgi_account_statements SET
    taxpayer_profile_id = sqlc.arg('taxpayer_profile_id'), owner_id = sqlc.arg('owner_id'),
    taxpayer_account_number_encrypted = sqlc.arg('taxpayer_account_number_encrypted'), statement_at = sqlc.arg('statement_at'),
    tax_label = sqlc.arg('tax_label'), file_id = sqlc.narg('file_id'), currency = sqlc.arg('currency'),
    total_issued = sqlc.arg('total_issued'), total_enforced = sqlc.arg('total_enforced'), total_penalties = sqlc.arg('total_penalties'),
    total_relief = sqlc.arg('total_relief'), total_allowances = sqlc.arg('total_allowances'), total_transfers = sqlc.arg('total_transfers'),
    total_paid = sqlc.arg('total_paid'), total_in_progress = sqlc.arg('total_in_progress'), total_remaining = sqlc.arg('total_remaining'),
    read_from_file = sqlc.arg('read_from_file'), taxpayer_name_printed = sqlc.arg('taxpayer_name_printed'),
    updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status = 'draft';

-- name: DeleteDgiAccountStatementRows :exec
DELETE FROM tax.dgi_account_statement_rows WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id');

-- name: InsertDgiAccountStatementRow :exec
INSERT INTO tax.dgi_account_statement_rows (
    id, tenant_id, statement_id, position, article_number, cadastral_reference, accounting_post, accounting_post_name, fiscal_year,
    amount_issued, amount_enforced, penalties, relief, allowances, transfers, paid, payment_in_progress, remaining
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('statement_id'), sqlc.arg('position'), sqlc.arg('article_number'),
    sqlc.arg('cadastral_reference'), sqlc.arg('accounting_post'), sqlc.arg('accounting_post_name'), sqlc.arg('fiscal_year'),
    sqlc.arg('amount_issued'), sqlc.arg('amount_enforced'), sqlc.arg('penalties'), sqlc.arg('relief'), sqlc.arg('allowances'),
    sqlc.arg('transfers'), sqlc.arg('paid'), sqlc.arg('payment_in_progress'), sqlc.arg('remaining')
);

-- name: GetDgiAccountStatement :one
SELECT * FROM tax.dgi_account_statements WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: LockDgiAccountStatement :one
-- Recording locks the statement, so two clicks record it once.
SELECT * FROM tax.dgi_account_statements WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') FOR UPDATE;

-- name: ListDgiAccountStatementRows :many
SELECT * FROM tax.dgi_account_statement_rows
WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id')
ORDER BY position;

-- name: SaveDgiAccountStatementRecorded :execrows
UPDATE tax.dgi_account_statements
SET status = 'recorded', recorded_by = sqlc.arg('recorded_by'), recorded_at = sqlc.arg('recorded_at'), updated_at = sqlc.arg('recorded_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status = 'draft';

-- name: SetDgiAccountStatementFile :execrows
-- Attaches or replaces the statement's file, whatever its status; the typed content is left as it is.
UPDATE tax.dgi_account_statements SET file_id = sqlc.arg('file_id'), updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: SaveDgiAccountStatementRowOutcome :exec
UPDATE tax.dgi_account_statement_rows SET
    dossier_id = sqlc.narg('dossier_id'), match = sqlc.narg('match'), opening_payment = sqlc.arg('opening_payment'),
    withholding_pending = sqlc.arg('withholding_pending'), penalty_recorded = sqlc.arg('penalty_recorded'),
    relief_recorded = sqlc.arg('relief_recorded'), differences = sqlc.arg('differences')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListDgiAccountStatements :many
-- One page of statements, newest statement first, with the taxpayer and how many rows and differences each has.
-- A statement belongs to a taxpayer profile; the owner is the profile's owner.
SELECT s.id, s.taxpayer_profile_id, s.owner_id, s.taxpayer_account_number_encrypted, s.statement_at, s.tax_label, s.file_id, s.status,
       s.currency, s.total_issued, s.total_enforced, s.total_penalties, s.total_relief, s.total_allowances, s.total_transfers,
       s.total_paid, s.total_in_progress, s.total_remaining, s.created_by, s.created_at, s.updated_at, s.recorded_by, s.recorded_at,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       (SELECT count(*) FROM tax.dgi_account_statement_rows r WHERE r.tenant_id = s.tenant_id AND r.statement_id = s.id)::bigint AS row_count,
       (SELECT COALESCE(SUM(jsonb_array_length(r.differences)), 0) FROM tax.dgi_account_statement_rows r
         WHERE r.tenant_id = s.tenant_id AND r.statement_id = s.id)::bigint AS difference_count,
       (SELECT count(*) FROM tax.dgi_account_statement_rows r
         WHERE r.tenant_id = s.tenant_id AND r.statement_id = s.id
           AND jsonb_array_length(r.differences) > 0 AND r.resolved_at IS NULL)::bigint AS open_difference_rows,
       count(*) OVER () AS total_count
FROM tax.dgi_account_statements s
LEFT JOIN owner.owners o ON o.id = s.owner_id AND o.tenant_id = s.tenant_id
WHERE s.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('owner_id')::uuid IS NULL OR s.owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('taxpayer_profile_id')::uuid IS NULL OR s.taxpayer_profile_id = sqlc.narg('taxpayer_profile_id')::uuid)
  AND (sqlc.narg('status')::text IS NULL OR s.status = sqlc.narg('status')::text)
  AND (sqlc.narg('file_missing')::boolean IS NULL OR (s.file_id IS NULL) = sqlc.narg('file_missing')::boolean)
ORDER BY s.statement_at DESC, s.id
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: FindDossiersByArticleNumber :many
-- The tax files whose notice (not cancelled) carries the article number.
SELECT DISTINCT d.id AS dossier_id, d.taxpayer_profile_id, d.taxpayer_owner_id, d.taxable_asset_id, fy.fiscal_year::int AS fiscal_year
FROM tax.tax_notices n
JOIN tax.annual_dossiers d ON d.id = n.dossier_id AND d.tenant_id = n.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE n.tenant_id = sqlc.arg('tenant_id') AND n.article_number = sqlc.arg('article_number') AND n.status <> 'cancelled'
ORDER BY d.id;

-- name: FindDossiersByYearAndCadastre :many
-- The tax files of a fiscal year whose asset carries the cadastral reference (compared without spaces, dashes and case).
SELECT d.id AS dossier_id, d.taxpayer_profile_id, d.taxpayer_owner_id, d.taxable_asset_id
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.country_code = sqlc.arg('country_code') AND fy.fiscal_year = sqlc.arg('fiscal_year')
  AND ta.authority_reference <> ''
  AND upper(regexp_replace(ta.authority_reference, '[\s\-_/.]', '', 'g')) = sqlc.arg('cadastral_reference')::text
ORDER BY d.id;

-- name: FindAssetsByCadastre :many
-- The taxable assets carrying the cadastral reference, with how they relate to the statement's taxpayer: a property
-- of the owner, a tax file of the profile, or only properties of other owners.
SELECT ta.id AS asset_id,
       EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
                 JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
                WHERE tap.tenant_id = ta.tenant_id AND tap.asset_id = ta.id AND p.owner_id = sqlc.arg('owner_id'))::bool AS owner_match,
       EXISTS (SELECT 1 FROM tax.annual_dossiers d
                WHERE d.tenant_id = ta.tenant_id AND d.taxable_asset_id = ta.id
                  AND d.taxpayer_profile_id = sqlc.arg('taxpayer_profile_id'))::bool AS profile_match,
       EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
                 JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
                WHERE tap.tenant_id = ta.tenant_id AND tap.asset_id = ta.id AND p.owner_id <> sqlc.arg('owner_id'))::bool AS other_owner
FROM tax.taxable_assets ta
WHERE ta.tenant_id = sqlc.arg('tenant_id') AND ta.status = 'active' AND ta.authority_reference <> ''
  AND upper(regexp_replace(ta.authority_reference, '[\s\-_/.]', '', 'g')) = sqlc.arg('cadastral_reference')::text
ORDER BY ta.created_at, ta.id;

-- name: SumWithholdingAwaitingProof :one
-- Renter withholding of an owner and a fiscal year (the year of the rent's period) on properties of the file's asset,
-- whose proof is still awaited: not verified or credited yet (P0.4f step 4).
SELECT COALESCE(SUM(w.amount), 0)::bigint AS awaiting
FROM tax.withholding_proofs w
WHERE w.tenant_id = sqlc.arg('tenant_id') AND w.owner_id = sqlc.arg('owner_id')
  AND w.status NOT IN ('verified', 'credited')
  AND EXTRACT(YEAR FROM w.period_from)::int = sqlc.arg('fiscal_year')::int
  AND w.property_id IN (SELECT tap.property_id FROM tax.taxable_asset_properties tap
                         WHERE tap.tenant_id = w.tenant_id AND tap.asset_id = sqlc.arg('asset_id'));

-- name: SetDgiAccountStatementRowResolution :execrows
-- Stores the resolution of a row's differences (P0.5a); a row already resolved is left as it is.
UPDATE tax.dgi_account_statement_rows SET
    resolution_outcome = sqlc.arg('resolution_outcome'), resolution_note = sqlc.arg('resolution_note'),
    resolved_by = sqlc.arg('resolved_by'), resolved_at = sqlc.arg('resolved_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND resolved_at IS NULL;

-- Parts 2 to 4 of a statement downloaded from the DGI (P0.5d).

-- name: InsertDgiAccountStatementPayment :exec
INSERT INTO tax.dgi_account_statement_payments (
    id, tenant_id, statement_id, position, article_number, payment_reference, payment_mode, ordered_on, settled_on,
    receipt_number, amount, in_progress
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('statement_id'), sqlc.arg('position'), sqlc.arg('article_number'),
    sqlc.arg('payment_reference'), sqlc.arg('payment_mode'), sqlc.narg('ordered_on'), sqlc.narg('settled_on'),
    sqlc.arg('receipt_number'), sqlc.arg('amount'), sqlc.arg('in_progress')
);

-- name: DeleteDgiAccountStatementPayments :exec
DELETE FROM tax.dgi_account_statement_payments WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id');

-- name: ListDgiAccountStatementPayments :many
SELECT * FROM tax.dgi_account_statement_payments
WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id')
ORDER BY position;

-- name: SaveDgiAccountStatementPaymentOutcome :exec
UPDATE tax.dgi_account_statement_payments SET
    dossier_id = sqlc.narg('dossier_id'), match = sqlc.narg('match'), payment_id = sqlc.narg('payment_id'), differences = sqlc.arg('differences')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: InsertDgiAccountStatementWithholding :exec
INSERT INTO tax.dgi_account_statement_withholdings (
    id, tenant_id, statement_id, part, position, article_number, withholding_code, accounting_post, payer_account_number,
    payer_name, withholding_kind, payment_reference, receipt_number, dated_on, initial_amount, applied_amount, remaining_amount
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('statement_id'), sqlc.arg('part'), sqlc.arg('position'), sqlc.arg('article_number'),
    sqlc.arg('withholding_code'), sqlc.arg('accounting_post'), sqlc.arg('payer_account_number'), sqlc.arg('payer_name'),
    sqlc.arg('withholding_kind'), sqlc.arg('payment_reference'), sqlc.arg('receipt_number'), sqlc.narg('dated_on'),
    sqlc.arg('initial_amount'), sqlc.arg('applied_amount'), sqlc.arg('remaining_amount')
);

-- name: DeleteDgiAccountStatementWithholdings :exec
DELETE FROM tax.dgi_account_statement_withholdings WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id');

-- name: ListDgiAccountStatementWithholdings :many
SELECT * FROM tax.dgi_account_statement_withholdings
WHERE tenant_id = sqlc.arg('tenant_id') AND statement_id = sqlc.arg('statement_id')
ORDER BY part, position;

-- name: ListReceiptNumbersOnDossier :many
-- The receipt numbers MAAGI holds for a tax file's payments (P0.5d), upper case without spaces, with the amount each
-- covers on the file: payments outside the Payment Center (their typed number, else their receipt record's) and sent
-- Payment Center payments (their receipt record's).
SELECT upper(replace(x.num, ' ', ''))::text AS receipt_number, COALESCE(SUM(x.amount), 0)::bigint AS amount
FROM (
    SELECT COALESCE(NULLIF(p.receipt_number, ''), r.number) AS num, p.payment_amount_amount AS amount
    FROM tax.tax_payments p
    LEFT JOIN tax.tax_receipts r ON r.id = p.receipt_id AND r.tenant_id = p.tenant_id
    WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.dossier_id = sqlc.arg('dossier_id')
      AND COALESCE(p.status, '') NOT IN ('cancelled', 'refunded', 'in_progress')
    UNION ALL
    SELECT r.number, a.amount
    FROM tax.tax_payment_allocations a
    JOIN tax.tax_receipts r ON r.id = a.receipt_id AND r.tenant_id = a.tenant_id
    WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.dossier_id = sqlc.arg('dossier_id') AND a.status = 'sent'
) x
WHERE COALESCE(x.num, '') <> ''
GROUP BY 1;

-- name: ListAppliedWithholdingsForOwners :many
-- Part 3 lines (renter withholding the DGI applied to a notice) of the owners' recorded statements, with the fiscal year
-- of the notice (its Part 1 row, else the line's date). Withholding proofs are flagged with them (P0.5d2).
SELECT s.owner_id, s.id AS statement_id, s.statement_at, w.payer_account_number, w.payer_name, w.receipt_number,
       w.applied_amount, w.dated_on,
       COALESCE(r.fiscal_year, EXTRACT(YEAR FROM w.dated_on)::int, 0)::int AS fiscal_year
FROM tax.dgi_account_statement_withholdings w
JOIN tax.dgi_account_statements s ON s.id = w.statement_id AND s.tenant_id = w.tenant_id AND s.status = 'recorded'
LEFT JOIN LATERAL (
    SELECT sr.fiscal_year FROM tax.dgi_account_statement_rows sr
    WHERE sr.tenant_id = w.tenant_id AND sr.statement_id = w.statement_id AND w.article_number <> '' AND sr.article_number = w.article_number
    LIMIT 1
) r ON true
WHERE w.tenant_id = sqlc.arg('tenant_id') AND w.part = 3 AND s.owner_id = ANY(sqlc.arg('owner_ids')::uuid[])
ORDER BY s.statement_at DESC, w.position;

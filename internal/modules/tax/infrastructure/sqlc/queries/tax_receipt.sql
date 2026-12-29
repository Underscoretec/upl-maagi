-- tax_receipt.sql — DGI receipts and the payments they prove (property tax redesign P0.4d). tax.tax_receipts and
-- tax.tax_receipt_lines are FORCE RLS; every query also filters on tenant_id.

-- name: InsertTaxReceipt :exec
INSERT INTO tax.tax_receipts (
    id, tenant_id, number, receipt_date, accounting_post, taxpayer_profile_id, payer_name, payment_mode, payment_reference,
    amount, currency, file_id, photo_file_id, status, verified_by, verified_at, verified_source, dgi_link, notes,
    created_by, created_at, updated_at
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('number'), sqlc.narg('receipt_date'), sqlc.arg('accounting_post'),
    sqlc.narg('taxpayer_profile_id'), sqlc.arg('payer_name'), sqlc.arg('payment_mode'), sqlc.arg('payment_reference'),
    sqlc.arg('amount'), sqlc.arg('currency'), sqlc.narg('file_id'), sqlc.narg('photo_file_id'), sqlc.arg('status'),
    sqlc.narg('verified_by'), sqlc.narg('verified_at'), sqlc.narg('verified_source'), sqlc.narg('dgi_link'), sqlc.arg('notes'),
    sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at')
);

-- name: UpdateTaxReceipt :execrows
UPDATE tax.tax_receipts SET
    number = sqlc.arg('number'), receipt_date = sqlc.narg('receipt_date'), accounting_post = sqlc.arg('accounting_post'),
    taxpayer_profile_id = sqlc.narg('taxpayer_profile_id'), payer_name = sqlc.arg('payer_name'), payment_mode = sqlc.arg('payment_mode'),
    payment_reference = sqlc.arg('payment_reference'), amount = sqlc.arg('amount'), currency = sqlc.arg('currency'),
    file_id = sqlc.narg('file_id'), photo_file_id = sqlc.narg('photo_file_id'), status = sqlc.arg('status'),
    verified_by = sqlc.narg('verified_by'), verified_at = sqlc.narg('verified_at'), verified_source = sqlc.narg('verified_source'),
    dgi_link = sqlc.narg('dgi_link'), notes = sqlc.arg('notes'), lookup_attempts = sqlc.arg('lookup_attempts'),
    lookup_error = sqlc.narg('lookup_error'), lookup_at = sqlc.narg('lookup_at'), updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: GetTaxReceipt :one
SELECT * FROM tax.tax_receipts WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: LockTaxReceipt :one
SELECT * FROM tax.tax_receipts WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') FOR UPDATE;

-- name: DeleteTaxReceipt :execrows
DELETE FROM tax.tax_receipts WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListTaxReceiptLines :many
SELECT * FROM tax.tax_receipt_lines
WHERE tenant_id = sqlc.arg('tenant_id') AND receipt_id = sqlc.arg('receipt_id')
ORDER BY position, id;

-- name: DeleteTaxReceiptLines :exec
DELETE FROM tax.tax_receipt_lines WHERE tenant_id = sqlc.arg('tenant_id') AND receipt_id = sqlc.arg('receipt_id');

-- name: InsertTaxReceiptLine :exec
INSERT INTO tax.tax_receipt_lines (id, tenant_id, receipt_id, allocation_id, payment_id, article_number, amount, position)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('receipt_id'), sqlc.narg('allocation_id'), sqlc.narg('payment_id'),
        sqlc.arg('article_number'), sqlc.arg('amount'), sqlc.arg('position'));

-- name: ListTaxReceipts :many
-- One page of receipts, newest receipt date first, with how many lines they have and what the lines add up to.
SELECT r.id, r.number, r.receipt_date, r.accounting_post, r.taxpayer_profile_id, r.payer_name, r.payment_mode, r.payment_reference,
       r.amount, r.currency, r.file_id, r.photo_file_id, r.status, r.verified_by, r.verified_at, r.verified_source, r.dgi_link,
       r.lookup_attempts, r.lookup_error, r.lookup_at, r.notes, r.created_by, r.created_at, r.updated_at,
       (SELECT count(*) FROM tax.tax_receipt_lines l WHERE l.tenant_id = r.tenant_id AND l.receipt_id = r.id)::bigint AS line_count,
       (SELECT COALESCE(SUM(l.amount), 0) FROM tax.tax_receipt_lines l WHERE l.tenant_id = r.tenant_id AND l.receipt_id = r.id)::bigint AS lines_total,
       count(*) OVER () AS total_count
FROM tax.tax_receipts r
WHERE r.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('accounting_post')::text IS NULL OR r.accounting_post = sqlc.narg('accounting_post')::text)
  AND (sqlc.narg('status')::text IS NULL OR r.status = sqlc.narg('status')::text)
  AND (sqlc.narg('file_missing')::boolean IS NULL OR (r.file_id IS NULL) = sqlc.narg('file_missing')::boolean)
  AND (sqlc.narg('taxpayer_profile_id')::uuid IS NULL OR r.taxpayer_profile_id = sqlc.narg('taxpayer_profile_id')::uuid)
  AND (sqlc.narg('date_from')::date IS NULL OR r.receipt_date >= sqlc.narg('date_from')::date)
  AND (sqlc.narg('date_to')::date IS NULL OR r.receipt_date <= sqlc.narg('date_to')::date)
  AND (sqlc.narg('search')::text IS NULL OR app.search_key(r.number) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%')
ORDER BY r.receipt_date DESC NULLS LAST, r.created_at DESC, r.id
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: LockProvableAllocations :many
-- The allocations a receipt may prove, locked: the post, amount, owner and tax file, the receipt that holds them (if
-- any) and the article number of the file's notice.
SELECT a.id, a.status, a.accounting_post, a.amount, a.currency, a.dossier_id, a.owner_id, a.receipt_id, a.receipt_status,
       COALESCE((SELECT tn.article_number FROM tax.tax_notices tn
                  WHERE tn.tenant_id = a.tenant_id AND tn.dossier_id = a.dossier_id AND tn.status <> 'cancelled'
                    AND COALESCE(tn.article_number, '') <> ''
                  ORDER BY tn.issue_date, tn.created_at LIMIT 1), '')::text AS article_number
FROM tax.tax_payment_allocations a
WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY a.id
FOR UPDATE OF a;

-- name: LockProvablePayments :many
-- The payments outside the Payment Center a receipt may prove, locked: found by their id or by the group id of the
-- payment they belong to. The post is the one kept with the payment.
SELECT p.id, p.payment_group_id, p.source, p.status, COALESCE(upper(trim(p.metadata->>'accounting_post')), '')::text AS accounting_post,
       p.payment_amount_amount AS amount, COALESCE(p.payment_amount_currency, '')::text AS currency, p.dossier_id,
       p.tax_account_id, d.taxpayer_owner_id AS owner_id, p.receipt_id, p.receipt_status,
       COALESCE((SELECT tn.article_number FROM tax.tax_notices tn
                  WHERE tn.tenant_id = p.tenant_id AND tn.dossier_id = p.dossier_id AND tn.status <> 'cancelled'
                    AND COALESCE(tn.article_number, '') <> ''
                  ORDER BY tn.issue_date, tn.created_at LIMIT 1), '')::text AS article_number
FROM tax.tax_payments p
LEFT JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND (p.id = ANY(sqlc.arg('ids')::uuid[]) OR p.payment_group_id = ANY(sqlc.arg('ids')::uuid[]))
ORDER BY p.payment_number, p.id
FOR UPDATE OF p;

-- name: SetAllocationsReceipt :execrows
UPDATE tax.tax_payment_allocations
SET receipt_id = sqlc.narg('receipt_id'), receipt_status = sqlc.arg('receipt_status'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: SetPaymentsReceipt :execrows
UPDATE tax.tax_payments
SET receipt_id = sqlc.narg('receipt_id'), receipt_status = sqlc.arg('receipt_status'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: SetReceiptAllocationsStatus :execrows
-- The receipt status of every allocation a receipt proves (verify, unverify).
UPDATE tax.tax_payment_allocations SET receipt_status = sqlc.arg('receipt_status'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND receipt_id = sqlc.arg('receipt_id');

-- name: SetReceiptPaymentsStatus :execrows
UPDATE tax.tax_payments SET receipt_status = sqlc.arg('receipt_status'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND receipt_id = sqlc.arg('receipt_id');

-- name: ListTaxReceiptLineScopes :many
-- Each line of a receipt with the tax file and the owner of the payment it proves.
SELECT l.id, l.allocation_id, l.payment_id, l.article_number, l.amount, l.position,
       COALESCE(a.dossier_id, p.dossier_id)::uuid AS dossier_id, COALESCE(a.owner_id, d.taxpayer_owner_id)::uuid AS owner_id
FROM tax.tax_receipt_lines l
LEFT JOIN tax.tax_payment_allocations a ON a.id = l.allocation_id AND a.tenant_id = l.tenant_id
LEFT JOIN tax.tax_payments p ON p.id = l.payment_id AND p.tenant_id = l.tenant_id
LEFT JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = l.tenant_id
WHERE l.tenant_id = sqlc.arg('tenant_id') AND l.receipt_id = sqlc.arg('receipt_id')
ORDER BY l.position, l.id;

-- name: DeleteTaxReceiptLinesForPayments :many
-- Removes the lines of payments (a payment by the owner cancelled) and returns the receipts they were on.
DELETE FROM tax.tax_receipt_lines
WHERE tenant_id = sqlc.arg('tenant_id') AND payment_id = ANY(sqlc.arg('payment_ids')::uuid[])
RETURNING receipt_id;

-- name: CountTaxReceiptLines :one
SELECT count(*)::bigint FROM tax.tax_receipt_lines WHERE tenant_id = sqlc.arg('tenant_id') AND receipt_id = sqlc.arg('receipt_id');

-- name: LockTaxReceiptByNumber :one
-- The receipt of a number at an accounting post (a number is unique per post), locked.
SELECT * FROM tax.tax_receipts
WHERE tenant_id = sqlc.arg('tenant_id') AND accounting_post = sqlc.arg('accounting_post') AND number = sqlc.arg('number') AND number <> ''
FOR UPDATE;

-- name: LockUnprovenAllocationsByArticle :many
-- The sent Payment Center payments no receipt proves yet whose tax file's notice carries one of the article numbers,
-- locked: what a receipt read from the DGI is matched to. The article number is the file's first notice that is not
-- cancelled, as in LockProvableAllocations.
SELECT a.id, a.status, a.accounting_post, a.amount, a.currency, a.dossier_id, a.owner_id, a.receipt_id, a.receipt_status,
       d.taxpayer_profile_id, tn.article_number::text AS article_number
FROM tax.tax_payment_allocations a
JOIN tax.annual_dossiers d ON d.id = a.dossier_id AND d.tenant_id = a.tenant_id
JOIN LATERAL (SELECT n.article_number FROM tax.tax_notices n
               WHERE n.tenant_id = a.tenant_id AND n.dossier_id = a.dossier_id AND n.status <> 'cancelled'
                 AND COALESCE(n.article_number, '') <> ''
               ORDER BY n.issue_date, n.created_at LIMIT 1) tn ON TRUE
WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.receipt_id IS NULL AND a.status = 'sent'
  AND tn.article_number = ANY(sqlc.arg('articles')::text[])
ORDER BY a.sent_at NULLS LAST, a.id
FOR UPDATE OF a;

-- name: LockUnprovenPaymentsByArticle :many
-- The completed payments by the owner no receipt proves yet whose tax file's notice carries one of the article numbers, locked.
SELECT p.id, p.payment_group_id, p.source, p.status, COALESCE(upper(trim(p.metadata->>'accounting_post')), '')::text AS accounting_post,
       p.payment_amount_amount AS amount, COALESCE(p.payment_amount_currency, '')::text AS currency, p.dossier_id,
       d.taxpayer_owner_id AS owner_id, d.taxpayer_profile_id, p.receipt_id, p.receipt_status, tn.article_number::text AS article_number
FROM tax.tax_payments p
JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
JOIN LATERAL (SELECT n.article_number FROM tax.tax_notices n
               WHERE n.tenant_id = p.tenant_id AND n.dossier_id = p.dossier_id AND n.status <> 'cancelled'
                 AND COALESCE(n.article_number, '') <> ''
               ORDER BY n.issue_date, n.created_at LIMIT 1) tn ON TRUE
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.receipt_id IS NULL AND p.status = 'completed' AND p.source = 'owner_direct'
  AND tn.article_number = ANY(sqlc.arg('articles')::text[])
ORDER BY p.payment_number, p.id
FOR UPDATE OF p;

-- name: ListReceiptCandidates :many
-- The payments no receipt proves yet that a receipt may be given: the sent Payment Center payments and the completed
-- payments by the owner, with the owner, tax file, instalment and the notice's article number, newest first. A payment
-- whose accounting post is not known fits any post. Filters: the post, the day it was paid (from, to) and one tax file.
SELECT c.kind::text AS kind, c.id, c.dossier_id, c.owner_id, c.owner_name::text AS owner_name, c.owner_salutation::text AS owner_salutation,
       c.asset_label::text AS asset_label, c.fiscal_year::int AS fiscal_year, c.installment_number::int AS installment_number,
       c.accounting_post::text AS accounting_post, c.amount::bigint AS amount, c.currency::text AS currency, c.paid_on::date AS paid_on,
       c.article_number::text AS article_number
FROM (
  SELECT 'allocation' AS kind, a.id, a.dossier_id, a.owner_id, a.tenant_id,
         COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''), trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))) AS owner_name,
         COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                       THEN NULLIF(o.salutation, '') END, '') AS owner_salutation,
         ta.label AS asset_label, fy.fiscal_year, ti.installment_number, upper(trim(a.accounting_post)) AS accounting_post,
         a.amount, a.currency, COALESCE(a.sent_at, a.created_at)::date AS paid_on,
         COALESCE((SELECT tn.article_number FROM tax.tax_notices tn
                    WHERE tn.tenant_id = a.tenant_id AND tn.dossier_id = a.dossier_id AND tn.status <> 'cancelled'
                      AND COALESCE(tn.article_number, '') <> ''
                    ORDER BY tn.issue_date, tn.created_at LIMIT 1), '') AS article_number
  FROM tax.tax_payment_allocations a
  JOIN tax.tax_installments ti ON ti.id = a.installment_id AND ti.tenant_id = a.tenant_id
  JOIN tax.annual_dossiers d ON d.id = a.dossier_id AND d.tenant_id = a.tenant_id
  JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
  JOIN tax.taxable_assets ta ON ta.id = a.taxable_asset_id AND ta.tenant_id = a.tenant_id
  LEFT JOIN owner.owners o ON o.id = a.owner_id AND o.tenant_id = a.tenant_id
  WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.status = 'sent' AND a.receipt_id IS NULL
  UNION ALL
  SELECT 'payment', p.id, p.dossier_id, d.taxpayer_owner_id, p.tenant_id,
         COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''), trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))),
         COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                       THEN NULLIF(o.salutation, '') END, ''),
         ta.label, fy.fiscal_year, COALESCE(ti.installment_number, 0), COALESCE(upper(trim(p.metadata->>'accounting_post')), ''),
         p.payment_amount_amount, COALESCE(p.payment_amount_currency, ''), p.payment_date,
         COALESCE((SELECT tn.article_number FROM tax.tax_notices tn
                    WHERE tn.tenant_id = p.tenant_id AND tn.dossier_id = p.dossier_id AND tn.status <> 'cancelled'
                      AND COALESCE(tn.article_number, '') <> ''
                    ORDER BY tn.issue_date, tn.created_at LIMIT 1), '')
  FROM tax.tax_payments p
  JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
  JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
  JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
  LEFT JOIN tax.tax_installments ti ON ti.id = p.installment_id AND ti.tenant_id = p.tenant_id
  LEFT JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = d.tenant_id
  WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.status = 'completed' AND p.source = 'owner_direct' AND p.receipt_id IS NULL
) c
WHERE (sqlc.narg('accounting_post')::text IS NULL OR c.accounting_post = '' OR c.accounting_post = sqlc.narg('accounting_post')::text)
  AND (sqlc.narg('date_from')::date IS NULL OR c.paid_on >= sqlc.narg('date_from')::date)
  AND (sqlc.narg('date_to')::date IS NULL OR c.paid_on <= sqlc.narg('date_to')::date)
  AND (sqlc.narg('dossier_id')::uuid IS NULL OR c.dossier_id = sqlc.narg('dossier_id')::uuid)
ORDER BY c.paid_on DESC, c.id
LIMIT 500;

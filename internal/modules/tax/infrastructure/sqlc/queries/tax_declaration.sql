-- Tax declaration sqlc queries (GORM-exit). tax.tax_declarations is FORCE RLS; every
-- query runs tenant-scoped inside database.InTenantTx (the id/number/reference reads rely
-- on RLS for tenant isolation, matching the GORM path). Money columns (declared_amount,
-- assessed_amount, previous_arrears, penalties) and validation_errors are jsonb → the repo
-- (un)marshals them to domain.Money / domain.JSONMap inline. The domain owns a subset of
-- this wide table's columns; the rest keep their DB defaults (the GORM model mapped the
-- same subset). The business finders filter tax_declarations.tenant_id directly (the GORM
-- path JOINed tax_accounts purely to reach a tenant_id the table already carries).

-- name: CreateTaxDeclaration :exec
INSERT INTO tax.tax_declarations (
    id, tenant_id, tax_account_id, property_id, property_code, tax_center, accounting_post,
    declaration_number, filing_reference, tax_year, period_start, period_end,
    declaration_type, filing_date, filing_deadline, submission_date, status,
    declared_amount, assessed_amount, previous_arrears, penalties, amendment_of,
    document_url, validation_errors, submitted_by, reviewed_by, reviewed_at, notes,
    created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32
);

-- name: UpdateTaxDeclaration :execrows
UPDATE tax.tax_declarations SET
    tax_account_id = $2, property_id = $3, property_code = $4, tax_center = $5,
    accounting_post = $6, declaration_number = $7, filing_reference = $8, tax_year = $9,
    period_start = $10, period_end = $11, declaration_type = $12, filing_date = $13,
    filing_deadline = $14, submission_date = $15, status = $16, declared_amount = $17,
    assessed_amount = $18, previous_arrears = $19, penalties = $20, amendment_of = $21,
    document_url = $22, validation_errors = $23, submitted_by = $24, reviewed_by = $25,
    reviewed_at = $26, notes = $27, updated_by = $28, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxDeclarationByID :one
SELECT * FROM tax.tax_declarations WHERE id = $1;

-- name: DeleteTaxDeclaration :execrows
DELETE FROM tax.tax_declarations WHERE id = $1;

-- name: GetTaxDeclarationByNumber :one
SELECT * FROM tax.tax_declarations WHERE declaration_number = $1;

-- name: GetTaxDeclarationByFilingReference :one
SELECT * FROM tax.tax_declarations WHERE filing_reference = $1;

-- name: FindTaxDeclarationsByTaxAccountID :many
SELECT * FROM tax.tax_declarations
WHERE tax_account_id = $1 ORDER BY tax_year DESC, filing_date DESC;

-- name: FindTaxDeclarationsByTaxYear :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY filing_date DESC;

-- name: FindTaxDeclarationsByTenantAndYear :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY created_at DESC;

-- name: FindTaxDeclarationsByStatus :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND status = $2 ORDER BY filing_date DESC;

-- name: FindTaxDeclarationsByType :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND declaration_type = $2 ORDER BY filing_date DESC;

-- name: FindOverdueTaxDeclarations :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1
  AND status IN ('draft', 'pending')
  AND filing_deadline < NOW()
ORDER BY filing_deadline ASC;

-- name: FindTaxDeclarationAmendments :many
SELECT * FROM tax.tax_declarations
WHERE amendment_of = $1 ORDER BY filing_date DESC;

-- name: FindPendingValidationTaxDeclarations :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND status = 'submitted' AND is_validated = false
ORDER BY filing_date ASC;

-- name: GetTaxDeclarationStats :one
SELECT
    COUNT(*)::bigint AS total_declarations,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_declarations,
    COUNT(*) FILTER (WHERE status = 'accepted')::bigint AS accepted_declarations,
    COUNT(*) FILTER (WHERE status = 'rejected')::bigint AS rejected_declarations,
    COUNT(*) FILTER (
        WHERE status IN ('draft', 'pending') AND filing_deadline < NOW()
    )::bigint AS overdue_declarations,
    COUNT(*) FILTER (
        WHERE status IN ('submitted', 'accepted') AND filing_date <= filing_deadline
    )::bigint AS on_time_filings
FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2;

-- name: ListTaxDeclarationsPage :many
-- One page of the Declarations screen for a tenant and tax year, with the totals the screen needs,
-- in one round trip. Every row repeats the page-independent numbers (total, paid/partial/due/overdue
-- counts); when the page is empty a single row comes back whose id is NULL, so the numbers are never
-- lost. tenant_id is filtered explicitly on every table on top of FORCE RLS.
--
-- Payment status of a declaration (mirrors domain.DeclarationPaymentStatus, keep the two in step).
-- It is computed from the installments of the declaration's tax account for the year, as of @as_of:
--   installment: paid     when paid amount >= amount
--                overdue  when not paid and due date < as_of
--                partial  when something was paid and the due date is not yet reached
--                due      when nothing was paid and the due date is within 30 days
--                future   otherwise
--   declaration: overdue  when any installment is overdue
--                partial  when any installment is due and any is paid
--                due      when any installment is due and none is paid
--                paid     when none is overdue or due and at least one is paid
--                due      otherwise (no installment at all, or only partial/future ones)
-- The counts cover every filter except status; total covers every filter.
--
-- Filters (NULL = not filtered): search (accent-insensitive "contains" on owner name or code,
-- property title or code, declaration number, filing reference, tax centre); status; quarter (the
-- declaration's n-th installment exists and is no longer future); tax_center (exact); legal_status
-- ('none' = no active legal proceeding on the tax account, otherwise an active proceeding of that
-- case type; active = open, in_progress or appealed); owner_code (exact).
-- Rows are ordered by owner name (accent-insensitive; no name last), owner code, property code, id,
-- so an owner's declarations sit together; owner_declaration_count counts them over every filter.
WITH inst AS (
    SELECT i.tax_account_id,
           ROW_NUMBER() OVER (PARTITION BY i.tax_account_id
                              ORDER BY i.quarter NULLS LAST, i.installment_number, i.due_date, i.id) AS pos,
           CASE
               WHEN COALESCE((i.paid_amount->>'amount')::numeric, 0) >= COALESCE((i.amount->>'amount')::numeric, 0) THEN 'paid'
               WHEN i.due_date < sqlc.arg('as_of')::timestamptz THEN 'overdue'
               WHEN COALESCE((i.paid_amount->>'amount')::numeric, 0) > 0 THEN 'partial'
               WHEN i.due_date <= sqlc.arg('as_of')::timestamptz + interval '30 days' THEN 'due'
               ELSE 'future'
           END AS inst_status
    FROM tax.tax_installments i
    WHERE i.tenant_id = sqlc.arg('tenant_id') AND i.tax_year = sqlc.arg('tax_year')::int
),
acct AS (
    SELECT inst.tax_account_id,
           CASE
               WHEN bool_or(inst_status = 'overdue') THEN 'overdue'
               WHEN bool_or(inst_status = 'due') THEN
                   CASE WHEN bool_or(inst_status = 'paid') THEN 'partial' ELSE 'due' END
               WHEN bool_or(inst_status = 'paid') THEN 'paid'
               ELSE 'due'
           END AS payment_status
    FROM inst
    GROUP BY inst.tax_account_id
),
legal AS (
    SELECT DISTINCT ON (lp.tax_account_id) lp.tax_account_id, lp.case_type
    FROM tax.tax_legal_proceedings lp
    WHERE lp.tenant_id = sqlc.arg('tenant_id') AND lp.status IN ('open', 'in_progress', 'appealed')
    ORDER BY lp.tax_account_id, lp.filing_date DESC, lp.id
),
base AS (
    SELECT d.id, d.tax_account_id, d.declaration_number, d.filing_reference, d.tax_year,
           d.declared_amount, d.assessed_amount, d.previous_arrears, d.penalties, d.status,
           d.tax_center, d.property_id, d.created_at,
           COALESCE(NULLIF(d.property_code, ''), p.property_code) AS property_code,
           p.title AS property_name,
           COALESCE(NULLIF(a.owner_code, ''), o.owner_code) AS owner_code,
           a.account_number_encrypted,
           COALESCE(CASE WHEN o.owner_type NOT IN ('individual', 'individual_enterprise') AND COALESCE(o.company_name, '') <> ''
                         THEN o.company_name
                         ELSE btrim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')) END, '') AS owner_name,
           COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                         THEN NULLIF(o.salutation, '') END, '') AS owner_salutation,
           COALESCE(ac.payment_status, 'due') AS payment_status,
           l.case_type AS legal_case_type
    FROM tax.tax_declarations d
    LEFT JOIN tax.property_tax_accounts a ON a.id = d.tax_account_id AND a.tenant_id = d.tenant_id
    LEFT JOIN LATERAL (
        -- The taxpayer profile's owner; an imported profile without one is matched on its owner code.
        SELECT ow.owner_type, ow.first_name, ow.last_name, ow.company_name, ow.salutation, ow.owner_code
        FROM owner.owners ow
        WHERE ow.tenant_id = d.tenant_id
          AND (ow.id = a.owner_id OR (ow.owner_code = a.owner_code AND COALESCE(a.owner_code, '') <> ''))
        ORDER BY (ow.id = a.owner_id) DESC, ow.deleted_at NULLS FIRST, ow.created_at
        LIMIT 1
    ) o ON true
    LEFT JOIN property.properties p ON p.id = d.property_id AND p.tenant_id = d.tenant_id
    LEFT JOIN acct ac ON ac.tax_account_id = d.tax_account_id
    LEFT JOIN legal l ON l.tax_account_id = d.tax_account_id
    WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.tax_year = sqlc.arg('tax_year')::int
      AND (sqlc.narg('tax_center')::text IS NULL OR d.tax_center = sqlc.narg('tax_center')::text)
      AND (sqlc.narg('owner_code')::text IS NULL OR COALESCE(NULLIF(a.owner_code, ''), o.owner_code) = sqlc.narg('owner_code')::text)
      AND (sqlc.narg('quarter')::int IS NULL OR EXISTS (
            SELECT 1 FROM inst q
            WHERE q.tax_account_id = d.tax_account_id AND q.pos = sqlc.narg('quarter')::int AND q.inst_status <> 'future'))
      AND (sqlc.narg('legal_status')::text IS NULL
           OR (sqlc.narg('legal_status')::text = 'none' AND l.tax_account_id IS NULL)
           OR EXISTS (
            SELECT 1 FROM tax.tax_legal_proceedings lq
            WHERE lq.tenant_id = d.tenant_id AND lq.tax_account_id = d.tax_account_id
              AND lq.status IN ('open', 'in_progress', 'appealed')
              AND lq.case_type = sqlc.narg('legal_status')::text))
),
filtered AS (
    SELECT b.* FROM base b
    WHERE sqlc.narg('search')::text IS NULL
       OR app.search_key(b.owner_name || ' ' || COALESCE(b.owner_code, '') || ' ' || COALESCE(b.property_name, '') || ' '
                         || COALESCE(b.property_code, '') || ' ' || b.declaration_number || ' ' || COALESCE(b.filing_reference, '')
                         || ' ' || COALESCE(b.tax_center, ''))
          LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
),
totals AS (
    SELECT COUNT(*) FILTER (WHERE sqlc.narg('status')::text IS NULL OR f.payment_status = sqlc.narg('status')::text)::bigint AS total,
           COUNT(*) FILTER (WHERE f.payment_status = 'paid')::bigint AS paid_count,
           COUNT(*) FILTER (WHERE f.payment_status = 'partial')::bigint AS partial_count,
           COUNT(*) FILTER (WHERE f.payment_status = 'due')::bigint AS due_count,
           COUNT(*) FILTER (WHERE f.payment_status = 'overdue')::bigint AS overdue_count
    FROM filtered f
),
matched AS (
    SELECT f.*,
           COUNT(*) OVER (PARTITION BY COALESCE(NULLIF(f.owner_code, ''), NULLIF(f.owner_name, ''), f.id::text))::bigint AS owner_declaration_count,
           NULLIF(app.search_key(COALESCE(NULLIF(f.owner_name, ''), f.owner_code, '')), '') AS sort_owner
    FROM filtered f
    WHERE sqlc.narg('status')::text IS NULL OR f.payment_status = sqlc.narg('status')::text
),
page AS (
    SELECT m.* FROM matched m
    ORDER BY m.sort_owner NULLS LAST, m.owner_code NULLS LAST, m.property_code NULLS LAST, m.id
    LIMIT sqlc.arg('page_limit')::int OFFSET sqlc.arg('page_offset')::int
)
SELECT t.total, t.paid_count, t.partial_count, t.due_count, t.overdue_count,
       pg.id, pg.tax_account_id, pg.declaration_number, pg.filing_reference, pg.tax_year,
       pg.declared_amount, pg.assessed_amount, pg.previous_arrears, pg.penalties, pg.status,
       pg.tax_center, pg.property_id, pg.created_at, pg.property_code, pg.property_name,
       pg.owner_code, pg.account_number_encrypted,
       COALESCE(pg.owner_name, '')::text AS owner_name, COALESCE(pg.owner_salutation, '')::text AS owner_salutation,
       COALESCE(pg.payment_status, '')::text AS payment_status, pg.legal_case_type, pg.owner_declaration_count
FROM totals t
LEFT JOIN page pg ON true
ORDER BY pg.sort_owner NULLS LAST, pg.owner_code NULLS LAST, pg.property_code NULLS LAST, pg.id;

-- name: ListTaxDeclarationTaxCenters :many
-- The distinct tax centres used by a tenant's declarations for a year (the screen's filter list).
SELECT DISTINCT d.tax_center::text AS tax_center
FROM tax.tax_declarations d
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.tax_year = sqlc.arg('tax_year')::int
  AND COALESCE(d.tax_center, '') <> ''
ORDER BY 1;

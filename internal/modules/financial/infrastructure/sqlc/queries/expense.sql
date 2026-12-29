-- Track C — Phase 1 reads: expenses. SELECT * so both point reads share the
-- generated FinancialExpense model (one mapper).
--
-- Phase B (Bundle 3): GetByPropertyID/GetByVendorID (paginated, but fixed
-- shape — a single property_id/vendor_id predicate, no dynamic ExpenseFilter)
-- also migrated here, so the repository has zero GORM left.
--
-- Aggregates wave (Track C — aggregates): TotalByCategory, TotalByStatus,
-- TotalByBearer, MonthlyTrend, TopVendors, PendingApprovalTotal,
-- TotalByPropertyAndPeriod, CountByStatus. All take only fixed scalar
-- parameters (tenant_id/from/to/property_id/months/limit — no
-- caller-supplied dynamic filter), so all eight migrate.
--
-- SUM(...)::bigint casts the numeric SUM(bigint) result back to bigint.
-- Every SUM/MAX here is also wrapped in COALESCE(..., 0 | ''), even on the
-- GROUP BY queries where a returned group can never actually be empty
-- (total_amount is a NOT NULL jsonb column, so a populated group's SUM is
-- never SQL NULL) — sqlc's static catalog (no live DB) infers a plain
-- non-nullable Go scalar (int64/string) for every one of these aggregate
-- columns regardless of GROUP BY, so the two ungrouped queries
-- (GetPendingApprovalExpenseTotal, GetExpenseTotalByPropertyAndPeriod) WILL
-- panic pgx's Scan on a true SQL NULL (zero matching rows) without the
-- COALESCE — unlike GORM's raw Scan, which tolerates NULL-into-non-pointer
-- via its own reflect-based zero-value fallback. COALESCE-to-zero/empty-string
-- here is what makes the sqlc/pgx path behaviorally match the GORM path's
-- nil-safe raw-struct handling, not just a type nicety.

-- name: GetExpenseByID :one
-- Mirrors ExpenseRepository.GetByID. Runs under RunInTenantTx, so RLS scopes the
-- row to the caller's tenant; the query also carries the tenant_id predicate,
-- matching the GORM path's explicit "id = ? AND tenant_id = ?" filter exactly.
SELECT * FROM financial.expenses
WHERE id = $1 AND tenant_id = $2;

-- name: GetExpensesByStatementPeriod :many
-- Mirrors ExpenseRepository.GetByStatementPeriod: approved+paid expenses for a
-- bearer within [period_start, period_end], oldest incurred_date first. The
-- status pair is fixed by the method (not a caller-supplied filter), so it is
-- inlined rather than parameterized — this is a fixed-filter read, not List's
-- dynamic ExpenseFilter.
SELECT * FROM financial.expenses
WHERE bearer_id = $1
  AND tenant_id = $2
  AND bearer_type = $3
  AND incurred_date >= $4
  AND incurred_date <= $5
  AND status IN ('approved', 'paid')
ORDER BY incurred_date ASC;

-- name: CountExpensesByProperty :one
-- Mirrors ExpenseRepository.GetByPropertyID's Count.
SELECT COUNT(*) FROM financial.expenses
WHERE property_id = $1 AND tenant_id = $2;

-- name: ListExpensesByProperty :many
-- Mirrors ExpenseRepository.GetByPropertyID's Find (incurred_date DESC, created_at DESC).
SELECT * FROM financial.expenses
WHERE property_id = $1 AND tenant_id = $2
ORDER BY incurred_date DESC, created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountExpensesByVendor :one
-- Mirrors ExpenseRepository.GetByVendorID's Count.
SELECT COUNT(*) FROM financial.expenses
WHERE vendor_id = $1 AND tenant_id = $2;

-- name: ListExpensesByVendor :many
-- Mirrors ExpenseRepository.GetByVendorID's Find (incurred_date DESC, created_at DESC).
SELECT * FROM financial.expenses
WHERE vendor_id = $1 AND tenant_id = $2
ORDER BY incurred_date DESC, created_at DESC
LIMIT $3 OFFSET $4;

-- name: SumExpensesByCategory :many
-- Mirrors ExpenseRepository.TotalByCategory: total_amount summed per category
-- for expenses incurred within [$2, $3], excluding voided.
SELECT category,
       SUM((total_amount->>'amount')::bigint)::bigint AS total
FROM financial.expenses
WHERE tenant_id = $1
  AND incurred_date >= $2
  AND incurred_date <= $3
  AND status NOT IN ('voided')
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY category;

-- name: SumExpensesByStatus :many
-- Mirrors ExpenseRepository.TotalByStatus: total_amount summed per status for
-- expenses incurred within [$2, $3]. Unlike SumExpensesByCategory, voided
-- expenses are included here — matching the GORM body exactly.
SELECT status,
       SUM((total_amount->>'amount')::bigint)::bigint AS total
FROM financial.expenses
WHERE tenant_id = $1
  AND incurred_date >= $2
  AND incurred_date <= $3
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY status;

-- name: SumExpensesByBearer :many
-- Mirrors ExpenseRepository.TotalByBearer: total_amount summed per
-- bearer_type for expenses incurred within [$2, $3], excluding voided.
SELECT bearer_type,
       SUM((total_amount->>'amount')::bigint)::bigint AS total
FROM financial.expenses
WHERE tenant_id = $1
  AND incurred_date >= $2
  AND incurred_date <= $3
  AND status NOT IN ('voided')
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY bearer_type;

-- name: GetExpenseMonthlyTrend :many
-- Mirrors ExpenseRepository.MonthlyTrend: total_amount, count, and currency
-- per calendar month for the last $2 months (inclusive of the current
-- partial month), excluding voided. $2 is a plain scalar (caller already
-- clamps months<=0 to 12 before calling), not a dynamic filter.
SELECT TO_CHAR(incurred_date, 'YYYY-MM') AS month,
       COALESCE(SUM((total_amount->>'amount')::bigint), 0)::bigint AS total,
       COUNT(*) AS cnt,
       COALESCE(MAX(total_amount->>'currency'), '')::text AS currency
FROM financial.expenses
WHERE tenant_id = $1
  AND incurred_date >= DATE_TRUNC('month', NOW() - ($2::int - 1) * INTERVAL '1 month')
  AND status NOT IN ('voided')
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY month
ORDER BY month ASC;

-- name: GetTopExpenseVendors :many
-- Mirrors ExpenseRepository.TopVendors: the top $4 vendors by total_amount
-- spend within [$2, $3], excluding voided. $4 (limit) is a plain scalar
-- (caller already clamps limit<=0 to 10 before calling).
SELECT vendor_id,
       COALESCE(MAX(vendor_name), '')::text AS vendor_name,
       COALESCE(SUM((total_amount->>'amount')::bigint), 0)::bigint AS total,
       COUNT(*) AS cnt,
       COALESCE(MAX(total_amount->>'currency'), '')::text AS currency
FROM financial.expenses
WHERE tenant_id = $1
  AND vendor_id IS NOT NULL
  AND incurred_date >= $2
  AND incurred_date <= $3
  AND status NOT IN ('voided')
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY vendor_id
ORDER BY total DESC
LIMIT $4;

-- name: GetPendingApprovalExpenseTotal :one
-- Mirrors ExpenseRepository.PendingApprovalTotal: count and total_amount sum
-- of pending_approval expenses for the tenant. No GROUP BY — the ungrouped
-- SUM is NULL (not 0) when no rows match, matching the GORM raw-struct
-- *int64 nil-when-absent behaviour exactly.
SELECT COUNT(*) AS cnt,
       COALESCE(SUM((total_amount->>'amount')::bigint), 0)::bigint AS total
FROM financial.expenses
WHERE tenant_id = $1
  AND status = 'pending_approval'
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'));

-- name: GetExpenseTotalByPropertyAndPeriod :one
-- Mirrors ExpenseRepository.TotalByPropertyAndPeriod: total_amount sum and
-- currency for expenses linked to a property within [$3, $4], excluding
-- voided. No GROUP BY — SUM/MAX are NULL when no rows match, matching the
-- GORM raw-struct *int64/*string nil-when-absent behaviour exactly.
SELECT COALESCE(SUM((total_amount->>'amount')::bigint), 0)::bigint AS total,
       COALESCE(MAX(total_amount->>'currency'), '')::text AS currency
FROM financial.expenses
WHERE tenant_id = $1
  AND property_id = $2
  AND incurred_date >= $3
  AND incurred_date <= $4
  AND status NOT IN ('voided');

-- name: CountExpensesByStatus :many
-- Mirrors ExpenseRepository.CountByStatus: expense count grouped by status
-- for the tenant (no incurred_date or voided filter — matches the GORM
-- body exactly).
SELECT status,
       COUNT(*) AS count
FROM financial.expenses
WHERE tenant_id = $1
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
GROUP BY status;

-- Final deferred-reads phase: List's dynamic ExpenseFilter (13 optional
-- predicates via sqlc.narg). MinAmount/MaxAmount arrive here already
-- converted from major to minor units (the currency-aware conversion in
-- ExpenseRepository.applyExpenseFilter runs in Go before binding narg
-- params) — the SQL only ever compares minor-unit bigints, matching the
-- GORM Where("(amount->>'amount')::bigint >= ?", minMoney.Amount) exactly.
-- tenant_id stays an explicit fixed predicate (matches the GORM path's
-- `tenant_id = ?`); RLS on RunInTenantTx is a redundant second layer.

-- name: ListExpensesFiltered :many
-- Mirrors ExpenseRepository.List (tenant_id + applyExpenseFilter).
SELECT * FROM financial.expenses
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('source_type')::text IS NULL OR source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('source_id')::uuid IS NULL OR source_id = sqlc.narg('source_id'))
  AND (sqlc.narg('incurred_from')::date IS NULL OR incurred_date >= sqlc.narg('incurred_from'))
  AND (sqlc.narg('paid_from')::date IS NULL OR paid_date >= sqlc.narg('paid_from'))
  AND (sqlc.narg('paid_to')::date IS NULL OR paid_date <= sqlc.narg('paid_to'))
  AND (sqlc.narg('incurred_to')::date IS NULL OR incurred_date <= sqlc.narg('incurred_to'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('max_amount'))
  AND (sqlc.narg('search')::text IS NULL OR (
        app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
      ))
ORDER BY incurred_date DESC, created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountExpensesFiltered :one
-- Total for ListExpensesFiltered — identical predicates, no pagination.
SELECT COUNT(*) FROM financial.expenses
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('source_type')::text IS NULL OR source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('source_id')::uuid IS NULL OR source_id = sqlc.narg('source_id'))
  AND (sqlc.narg('incurred_from')::date IS NULL OR incurred_date >= sqlc.narg('incurred_from'))
  AND (sqlc.narg('paid_from')::date IS NULL OR paid_date >= sqlc.narg('paid_from'))
  AND (sqlc.narg('paid_to')::date IS NULL OR paid_date <= sqlc.narg('paid_to'))
  AND (sqlc.narg('incurred_to')::date IS NULL OR incurred_date <= sqlc.narg('incurred_to'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('max_amount'))
  AND (sqlc.narg('search')::text IS NULL OR (
        app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
      ));

-- Phase B — WRITES (Bundle 3: expense leaf, GORM removed entirely). Column set
-- mirrors ExpenseRepository's old GORM Create (db.Create(expense): every field
-- written as-is, including the CreatedAt/UpdatedAt already stamped by
-- NewAggregateRoot at construction) and Save (full-row update, all fields except
-- id/tenant_id/created_at/created_by). Version has gorm:"-" on the domain struct
-- (AggregateRoot.Version) — GORM never wrote it on Create or Update, so it is
-- omitted here too and the column keeps its DB DEFAULT 1 forever, exactly like
-- the GORM path. updated_at has NO domain-layer stamping (none of Submit/Approve/
-- Reject/MarkPaid/Void/Update touch it) — GORM's autoUpdateTime hook was the ONLY
-- mechanism that ever stamped it, so expense_sqlc_writer.go's updateSQLC sets
-- expense.UpdatedAt = time.Now().UTC() in Go before binding params (mirrors the
-- vendor/payment_destination Phase B writers, not disbursement's — disbursement's
-- own domain mutators stamp UpdatedAt themselves).

-- name: CreateExpense :exec
-- Mirrors ExpenseRepository.Create (plain db.Create(expense); no BeforeCreate/
-- BeforeUpdate hooks on Expense). All 37 columns (everything but version) are
-- always written, plus the seven statement-line
-- attribute columns.
INSERT INTO financial.expenses (
    id, tenant_id, category, subcategory, description, reference,
    amount, tax_amount, total_amount,
    bearer_type, bearer_id,
    property_id, unit_id, lease_id,
    source_type, source_id,
    vendor_id, vendor_name,
    status, incurred_date, due_date, paid_date,
    approved_by, approved_at, rejected_by, rejected_at, rejection_note,
    accrual_transaction_id, payment_transaction_id, void_transaction_id,
    receipts, recurring_schedule_id, metadata,
    created_at, updated_at, created_by, updated_by,
    purpose, funded_by, channel, channel_detail, payment_reference,
    recipient_type, recipient_name
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11,
    $12, $13, $14,
    $15, $16,
    $17, $18,
    $19, $20, $21, $22,
    $23, $24, $25, $26, $27,
    $28, $29, $30,
    $31, $32, $33,
    $34, $35, $36, $37,
    $38, $39, $40, $41, $42,
    $43, $44
);

-- name: UpdateExpense :execrows
-- Mirrors ExpenseRepository.Update's column set exactly (id/tenant_id/created_at/
-- created_by are immutable and excluded from SET). WHERE is id+tenant_id ONLY —
-- the GORM path's Where("id = ? AND tenant_id = ?") never checked a stale
-- updated_at/version either, so :execrows == 0 means "not found for this
-- id+tenant_id", not a real optimistic-lock conflict (same finding as
-- disbursement/vendor).
UPDATE financial.expenses SET
    category = $3, subcategory = $4, description = $5, reference = $6,
    amount = $7, tax_amount = $8, total_amount = $9,
    bearer_type = $10, bearer_id = $11,
    property_id = $12, unit_id = $13, lease_id = $14,
    source_type = $15, source_id = $16,
    vendor_id = $17, vendor_name = $18,
    status = $19, incurred_date = $20, due_date = $21, paid_date = $22,
    approved_by = $23, approved_at = $24, rejected_by = $25, rejected_at = $26, rejection_note = $27,
    accrual_transaction_id = $28, payment_transaction_id = $29, void_transaction_id = $30,
    receipts = $31, recurring_schedule_id = $32, metadata = $33,
    updated_at = $34, updated_by = $35,
    purpose = $36, funded_by = $37, channel = $38, channel_detail = $39,
    payment_reference = $40, recipient_type = $41, recipient_name = $42
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteExpense :exec
-- Mirrors ExpenseRepository.Delete (plain db.Where(...).Delete(&Expense{})).
DELETE FROM financial.expenses
WHERE id = $1 AND tenant_id = $2;

-- name: SummarizeExpensesFiltered :one
-- Count and total (minor units) of every expense matching the same filters as ListExpensesFiltered:
-- the Payment Center bills card and the History total for paid bills.
SELECT COUNT(*)::bigint AS n,
       COALESCE(SUM((total_amount->>'amount')::bigint), 0)::bigint AS total,
       COALESCE(MAX(total_amount->>'currency'), '')::text AS currency
FROM financial.expenses
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('bearer_type')::text IS NULL OR bearer_type = sqlc.narg('bearer_type'))
  AND (sqlc.narg('bearer_id')::uuid IS NULL OR bearer_id = sqlc.narg('bearer_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('source_type')::text IS NULL OR source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('source_id')::uuid IS NULL OR source_id = sqlc.narg('source_id'))
  AND (sqlc.narg('incurred_from')::date IS NULL OR incurred_date >= sqlc.narg('incurred_from'))
  AND (sqlc.narg('paid_from')::date IS NULL OR paid_date >= sqlc.narg('paid_from'))
  AND (sqlc.narg('paid_to')::date IS NULL OR paid_date <= sqlc.narg('paid_to'))
  AND (sqlc.narg('incurred_to')::date IS NULL OR incurred_date <= sqlc.narg('incurred_to'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('max_amount'))
  AND (sqlc.narg('search')::text IS NULL OR (
        app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
      ));

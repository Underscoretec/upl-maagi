-- Track C — invoice creation on the pgx write path.
--
-- CreateInvoice / CreateInvoiceItem insert EXACTLY the columns the GORM model
-- (domain.Invoice / domain.InvoiceItem via db.Create) writes — no more, no less
-- — so a pgx-created row is byte-identical to a GORM-created one. Deliberately
-- OMITTED (left to their DB defaults, exactly as GORM leaves them): the legacy
-- numeric money columns (subtotal/tax_amount/discount_amount/total_amount/
-- paid_amount), the GENERATED columns (balance_amount; item subtotal/tax_amount/
-- discount_amount/total), version (gorm:"-"), deleted_at, and the unmapped
-- owner_id/customer_id/renter_id/late_fee_percentage/discount_rate.
--
-- Tenant isolation is enforced by RLS on the RunInTenantTx connection (no
-- tenant_id predicate here) — the tenant_id VALUE is still written from the
-- domain, matching GORM.

-- name: CreateInvoice :exec
INSERT INTO financial.invoices (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    invoice_number, external_id, invoice_type, title, description, currency,
    subtotal_amount, tax_amount_json, discount_amount_json, total_amount_json,
    paid_amount_json, outstanding_amount,
    client_id, client_name, client_email, client_phone,
    client_street, client_city, client_region, client_postal_code, client_country,
    billing_street, billing_city, billing_region, billing_postal_code, billing_country,
    status, status_history,
    issue_date, due_date, sent_date, paid_date, cancelled_date,
    property_id, contract_id, project_id,
    lease_id, billing_role, lease_type, period_start, period_end,
    country, amount_in_words, rule_set_snapshot,
    recurring_schedule_id, schedule_occurrence,
    payments, payment_terms, payment_methods,
    tax_rate, tax_type, tax_registration,
    template, language, notes, terms,
    reminders_sent, last_reminder_at, next_reminder_at,
    tags, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18,
    $19, $20, $21, $22,
    $23, $24, $25, $26, $27,
    $28, $29, $30, $31, $32,
    $33, $34,
    $35, $36, $37, $38, $39,
    $40, $41, $42,
    $43, $44, $45, $46, $47,
    $48, $49, $50,
    $51, $52,
    $53, $54, $55,
    $56, $57, $58,
    $59, $60, $61, $62,
    $63, $64, $65,
    $66, $67
);

-- name: CreateInvoiceItem :exec
-- InvoiceItem maps property_id + service_id and has NO metadata field, so
-- metadata is left to its DB default '{}' exactly as GORM leaves it.
INSERT INTO financial.invoice_items (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    invoice_id, item_type, description, quantity,
    unit_price, tax_rate,
    unit_price_json, total_price, tax_amount_json,
    category, product_code,
    code, kind, display_order,
    calc_kind, base, rate_bp,
    taxable, commission_eligible, refundable, applies_first_period,
    property_id, service_id
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12,
    $13, $14, $15,
    $16, $17,
    $18, $19, $20,
    $21, $22, $23,
    $24, $25, $26, $27,
    $28, $29
);

-- name: RecurringInvoiceExistsForLeasePeriod :one
-- Idempotency probe for the pgx rolling-sweep write path — mirrors
-- InvoiceRepository.RecurringInvoiceExists (billing_role='recurring'). RLS on the
-- RunInTenantTx connection scopes it to the caller's tenant.
SELECT EXISTS (
    SELECT 1 FROM financial.invoices
    WHERE lease_id = $1 AND billing_role = 'recurring' AND period_start = $2
) AS exists;

-- name: FirstInvoiceExistsForLeasePeriod :one
-- Idempotency probe for the pgx first-invoice (lease-activation) write path —
-- mirrors InvoiceRepository.FirstInvoiceExists (billing_role='first'). RLS-scoped
-- by the RunInTenantTx connection.
SELECT EXISTS (
    SELECT 1 FROM financial.invoices
    WHERE lease_id = $1 AND billing_role = 'first' AND period_start = $2
) AS exists;

-- name: OpeningBalanceExistsForLease :one
-- Idempotency probe for the pgx opening-balance (carried-arrears seed) write
-- path — mirrors InvoiceRepository.OpeningBalanceExists (billing_role=
-- 'opening_balance'). At most one per lease, so keyed on lease alone (no period).
-- RLS-scoped by the RunInTenantTx connection.
SELECT EXISTS (
    SELECT 1 FROM financial.invoices
    WHERE lease_id = $1 AND billing_role = 'opening_balance'
) AS exists;

-- Phase 1 reads (Track C) — point/single-row invoice reads. No tenant_id
-- predicate by design: RLS on the RunInTenantTx connection scopes these, even
-- where the GORM path adds a redundant tenant_id filter on top (matching the
-- transaction/commission sqlc readers' convention).

-- name: GetInvoiceByID :one
-- Backs InvoiceRepository.GetByID (no tenant param — mirrors the GORM path,
-- which relies entirely on the ambient RLS connection) and .FindByID (which
-- does carry a tenantID param on the domain interface, but its GORM body's
-- "AND tenant_id = ?" is redundant with RLS, so the same query serves both).
SELECT * FROM financial.invoices WHERE id = $1;

-- name: GetInvoiceItemsByInvoiceID :many
-- Loads an invoice's line items — the child side of the aggregate reads above.
-- Deliberately has NO ORDER BY, matching GORM's Preload("Items") (which never
-- adds one either), so both paths get the same physical scan order for the
-- same underlying rows.
SELECT * FROM financial.invoice_items WHERE invoice_id = $1;

-- name: GetInvoiceByNumber :one
-- Backs both GetByNumber and FindByNumber — their GORM bodies filter on the
-- same (tenant_id, invoice_number) pair (just in different Where() argument
-- order), and the tenant_id half is redundant with RLS, so one query serves
-- both; they differ only in their not-found handling (domain error vs nil,nil).
SELECT * FROM financial.invoices WHERE invoice_number = $1;

-- name: FindInvoiceByExternalID :one
-- Backs FindByExternalID. tenant_id is RLS-scoped (see header note).
SELECT * FROM financial.invoices WHERE external_id = $1;

-- name: GetInvoiceByDocumentID :one
-- Backs GetByDocumentID (metadata->>'document_id' lookup). The explicit ::text
-- cast on the param keeps sqlc from inferring it as the overridden metadata
-- column's json.RawMessage go_type (the LHS is a jsonb->>text extraction, not
-- the metadata column itself). tenant_id is RLS-scoped (see header note).
SELECT * FROM financial.invoices WHERE metadata ->> 'document_id' = sqlc.arg(document_id)::text;

-- name: FindRecurringInvoiceForLeasePeriod :one
-- Backs FindRecurringInvoiceForLeasePeriod: the invoice for a lease's billing
-- period, matched on the period_start MONTH. A billing_role='recurring' invoice
-- wins; otherwise first/renewal/manual invoices (lease_id or legacy contract_id)
-- count too. Cancelled, opening_balance, penalty and adjustment are skipped. tenant_id is RLS-scoped (see header note).
SELECT * FROM financial.invoices
WHERE (lease_id = $1 OR contract_id = $1)
  AND COALESCE(billing_role, '') NOT IN ('opening_balance', 'penalty', 'adjustment')
  AND status <> 'cancelled'
  AND date_trunc('month', period_start) = date_trunc('month', $2::timestamptz)
ORDER BY (billing_role = 'recurring') DESC NULLS LAST, period_start DESC
LIMIT 1;

-- Phase 2 (aggregates wave) — static-shape SUM/COUNT/GROUP-BY reads. Unlike the
-- point reads above, these carry an explicit tenant_id predicate (matching the
-- GORM bodies exactly) rather than relying solely on RLS, because several join
-- across schemas (rental.leases, financial.payment_allocations) where the extra
-- predicate also disambiguates the join, not just tenant isolation.

-- name: GetInvoiceStats :one
-- Backs GetInvoiceStats. Merges the GORM path's two queries (a Count then a
-- Select) into one pass since both share the identical WHERE clause — same
-- result, one round trip. Money extraction mirrors the GORM comment exactly:
-- SUM() cannot run on the raw jsonb columns, so each amount is pulled via
-- ->>'amount' and cast to bigint first.
SELECT
    COUNT(*) AS total_invoices,
    COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS total_amount,
    COALESCE(SUM((paid_amount_json->>'amount')::bigint), 0)::bigint AS paid_amount,
    COALESCE(SUM((outstanding_amount->>'amount')::bigint), 0)::bigint AS outstanding_amount,
    COALESCE(SUM(CASE WHEN due_date < CURRENT_TIMESTAMP AND status IN ('sent', 'partial') THEN (outstanding_amount->>'amount')::bigint ELSE 0 END), 0)::bigint AS overdue_amount
FROM financial.invoices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date);

-- name: OutstandingByLease :one
-- Backs OutstandingByLease: a lease's outstanding balance across its billed
-- (non-draft/cancelled) invoices, matched on either lease_id or the legacy
-- contract_id pointer (mirrors GetByLease). The explicit ::text cast on
-- currency keeps sqlc from falling back to interface{} — the LHS is a jsonb
-- ->>text extraction of an overridden (domain.Money) column, not the column
-- itself, so its own type must be spelled out. COALESCE+NULLIF to 'XOF'
-- mirrors the Go-side default the GORM path applies both when MAX() has no
-- rows to aggregate (NULL) and when it returns an empty string, so the column
-- is never NULL to scan and the fallback matches exactly.
SELECT
    COALESCE(SUM((outstanding_amount->>'amount')::bigint), 0)::bigint AS total,
    COALESCE(NULLIF(MAX(outstanding_amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.invoices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (lease_id = sqlc.arg(lease_id) OR contract_id = sqlc.arg(lease_id))
  AND status NOT IN ('draft', 'cancelled');

-- name: OutstandingByLeases :many
-- Backs OutstandingByLeases: the batched form of OutstandingByLease — one
-- query's worth of outstanding totals for a SET of leases, grouped by
-- lease id (matched the same way OutstandingByLease matches a single lease,
-- on either lease_id or the legacy contract_id pointer), so the renter
-- statements List() seam (N+1 fix) can resolve every invoice-mode lease's
-- outstanding in one round trip instead of one OutstandingByLease call per
-- lease. Same predicate/casts as OutstandingByLease, so a lease's total here
-- is identical to calling OutstandingByLease for it alone. A lease with zero
-- billed invoices simply has no row in the result (the caller defaults it to
-- zero, same as OutstandingByLease's COALESCE would for that lease alone).
SELECT
    COALESCE(lease_id, contract_id) AS lease_id,
    COALESCE(SUM((outstanding_amount->>'amount')::bigint), 0)::bigint AS total,
    COALESCE(NULLIF(MAX(outstanding_amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.invoices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (lease_id = ANY(sqlc.arg(lease_ids)::uuid[]) OR contract_id = ANY(sqlc.arg(lease_ids)::uuid[]))
  AND status NOT IN ('draft', 'cancelled')
GROUP BY COALESCE(lease_id, contract_id);

-- name: ArrearsForLeaseBefore :one
-- Backs ArrearsForLeaseBefore: the carried-forward arrears on a lease's billed,
-- still-outstanding invoices whose period starts before a cut-off. No cast on
-- period_start/before_date: both sides stay `date` (matching how the GORM
-- raw-SQL version's date-column comparison against a bound time.Time
-- resolves — Postgres infers the parameter as `date`, truncating any
-- time-of-day, which is the correct semantics against a DATE column).
SELECT
    COALESCE(SUM((outstanding_amount->>'amount')::bigint), 0)::bigint AS total,
    MIN(period_start)::date AS first_period,
    MAX(period_start)::date AS last_period,
    COUNT(*) AS cnt
FROM financial.invoices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (lease_id = sqlc.arg(lease_id) OR contract_id = sqlc.arg(lease_id))
  AND status NOT IN ('draft', 'cancelled')
  AND period_start IS NOT NULL
  AND period_start < sqlc.arg(before_date)
  AND (outstanding_amount->>'amount')::bigint > 0;

-- name: LeaseInvoiceSummaryFiguresForLease :one
-- Backs LeaseInvoiceSummaryFiguresForLease (IF-11 G6): the invoice set windowed
-- by period_start, split by due_date <= as_of so collection rate/arrears only
-- reflect what is actually due now. due_date/period_start stay `date` (see
-- ArrearsForLeaseBefore's comment on why no cast is used).
SELECT
    COALESCE(SUM(total), 0)::bigint AS billed,
    COALESCE(SUM(total - outstanding), 0)::bigint AS collected,
    COALESCE(SUM(total) FILTER (WHERE due_date <= sqlc.arg(as_of)), 0)::bigint AS billed_to_date,
    COALESCE(SUM(total - outstanding) FILTER (WHERE due_date <= sqlc.arg(as_of)), 0)::bigint AS collected_to_date,
    COALESCE(SUM(outstanding) FILTER (WHERE due_date <= sqlc.arg(as_of)), 0)::bigint AS arrears_due,
    COALESCE(SUM(outstanding) FILTER (WHERE due_date > sqlc.arg(as_of)), 0)::bigint AS scheduled_ahead,
    COUNT(*) FILTER (WHERE due_date <= sqlc.arg(as_of)) AS expected,
    COUNT(*) FILTER (WHERE due_date <= sqlc.arg(as_of) AND outstanding = 0) AS received,
    COUNT(*) FILTER (WHERE due_date <= sqlc.arg(as_of) AND outstanding > 0) AS overdue
FROM (
    SELECT (total_amount_json->>'amount')::bigint AS total,
           GREATEST((outstanding_amount->>'amount')::bigint, 0) AS outstanding,
           due_date
    FROM financial.invoices
    WHERE tenant_id = sqlc.arg(tenant_id)
      AND (lease_id = sqlc.arg(lease_id) OR contract_id = sqlc.arg(lease_id))
      AND status NOT IN ('draft', 'cancelled')
      AND period_start >= sqlc.arg(period_start)
      AND period_start <= sqlc.arg(period_end)
) inv;

-- name: OwnerStatementBilledFiguresForLease :one
-- Backs the billed/unpaid half of OwnerStatementFiguresForLease (IF-7): the
-- period's billed invoices for one lease. Arrears comes from
-- ArrearsForLeaseBefore and Recovered from OwnerStatementRecoveredForLease —
-- kept as separate queries since they read different tables.
SELECT
    COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS rent_due,
    COALESCE(SUM(GREATEST((outstanding_amount->>'amount')::bigint, 0)), 0)::bigint AS unpaid
FROM financial.invoices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (lease_id = sqlc.arg(lease_id) OR contract_id = sqlc.arg(lease_id))
  AND status NOT IN ('draft', 'cancelled')
  AND period_start >= sqlc.arg(period_start)
  AND period_start <= sqlc.arg(period_end);

-- name: OwnerStatementRecoveredForLease :one
-- Backs the Recovered half of OwnerStatementFiguresForLease (IF-7): settlement
-- allocations applied to the lease's invoices in the period (clearance-date
-- attribution). applied_at is already timestamptz, matching the GORM predicate
-- with no cast needed.
SELECT COALESCE(SUM((a.amount->>'amount')::bigint), 0)::bigint AS recovered
FROM financial.payment_allocations a
JOIN financial.invoices i ON i.id = a.invoice_id
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
  AND a.applied_at >= sqlc.arg(period_start)
  AND a.applied_at <= sqlc.arg(period_end);

-- name: OwnerStatementPostedCommissionForLease :one
-- Posted agency commission (§8): Σ of the agency_commission ledger legs keyed by
-- the period's settlement allocations (source_id = allocation id), plus the leg
-- count so the caller can distinguish a genuine 0 (0% commission booked) from
-- "none posted yet" (legacy / pre-conversion) and fall back to re-computing.
SELECT COALESCE(SUM((le.amount->>'amount')::bigint), 0)::bigint AS posted_commission,
       COUNT(*)::bigint AS leg_count
FROM financial.payment_allocations a
JOIN financial.invoices i ON i.id = a.invoice_id
JOIN financial.ledger_entries le ON le.source_id = a.id
     AND le.tenant_id = sqlc.arg(tenant_id)
     AND le.account_type = 'agency'
     AND le.source_type = 'agency_commission'
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
  AND a.applied_at >= sqlc.arg(period_start)
  AND a.applied_at <= sqlc.arg(period_end);

-- name: OwnerStatementMonthlyPostedCommissionForLease :many
-- Per-month posted agency commission (§8) for a lease/year — same monthly
-- bucketing on applied_at as OwnerStatementMonthlyFiguresForLease's recovered CTE.
-- One row per month that had any agency_commission leg; leg_count>0 marks the
-- month as "commission posted" so the caller sums the posted figure.
SELECT EXTRACT(MONTH FROM date_trunc('month', a.applied_at))::int AS month,
       COALESCE(SUM((le.amount->>'amount')::bigint), 0)::bigint AS posted_commission,
       COUNT(*)::bigint AS leg_count
FROM financial.payment_allocations a
JOIN financial.invoices i ON i.id = a.invoice_id
JOIN financial.ledger_entries le ON le.source_id = a.id
     AND le.tenant_id = sqlc.arg(tenant_id)
     AND le.account_type = 'agency'
     AND le.source_type = 'agency_commission'
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
  AND a.applied_at >= make_date(sqlc.arg(year)::int, 1, 1)
  AND a.applied_at < make_date(sqlc.arg(year)::int + 1, 1, 1)
GROUP BY date_trunc('month', a.applied_at);

-- name: OwnerStatementMonthlyFiguresForLease :many
-- Batched (single round-trip) owner-statement figures for ALL 12 calendar months
-- of a year for one lease — the annual equivalent of 12× {ArrearsForLeaseBefore +
-- OwnerStatementBilledFiguresForLease + OwnerStatementRecoveredForLease}. Returns
-- exactly 12 rows (month 1..12). Each month's figures match the single-period
-- queries for that month: rent_due/unpaid from invoices billed in the month
-- (period_start), recovered from allocations applied in the month (applied_at),
-- and arrears = still-outstanding invoices whose period starts before the month.
WITH months AS (
    SELECT generate_series(
        make_date(sqlc.arg(year)::int, 1, 1),
        make_date(sqlc.arg(year)::int, 12, 1),
        interval '1 month'
    )::date AS m_start
),
billed AS (
    SELECT date_trunc('month', period_start)::date AS m,
           SUM((total_amount_json->>'amount')::bigint) AS rent_due,
           SUM(GREATEST((outstanding_amount->>'amount')::bigint, 0)) AS unpaid
    FROM financial.invoices
    WHERE tenant_id = sqlc.arg(tenant_id)
      AND (lease_id = sqlc.arg(lease_id) OR contract_id = sqlc.arg(lease_id))
      AND status NOT IN ('draft', 'cancelled')
      AND period_start >= make_date(sqlc.arg(year)::int, 1, 1)
      AND period_start < make_date(sqlc.arg(year)::int + 1, 1, 1)
    GROUP BY 1
),
recovered AS (
    SELECT date_trunc('month', a.applied_at)::date AS m,
           SUM((a.amount->>'amount')::bigint) AS recovered
    FROM financial.payment_allocations a
    JOIN financial.invoices i ON i.id = a.invoice_id
    WHERE i.tenant_id = sqlc.arg(tenant_id)
      AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
      AND a.applied_at >= make_date(sqlc.arg(year)::int, 1, 1)
      AND a.applied_at < make_date(sqlc.arg(year)::int + 1, 1, 1)
    GROUP BY 1
)
SELECT
    EXTRACT(MONTH FROM months.m_start)::int AS month,
    COALESCE(b.rent_due, 0)::bigint AS rent_due,
    COALESCE(b.unpaid, 0)::bigint AS unpaid,
    COALESCE(r.recovered, 0)::bigint AS recovered,
    COALESCE((
        SELECT SUM((inv2.outstanding_amount->>'amount')::bigint)
        FROM financial.invoices inv2
        WHERE inv2.tenant_id = sqlc.arg(tenant_id)
          AND (inv2.lease_id = sqlc.arg(lease_id) OR inv2.contract_id = sqlc.arg(lease_id))
          AND inv2.status NOT IN ('draft', 'cancelled')
          AND inv2.period_start IS NOT NULL
          AND inv2.period_start < months.m_start
          AND (inv2.outstanding_amount->>'amount')::bigint > 0
    ), 0)::bigint AS arrears
FROM months
LEFT JOIN billed b ON b.m = months.m_start
LEFT JOIN recovered r ON r.m = months.m_start
ORDER BY months.m_start;

-- name: InvoiceModeTenantBilledTotals :one
-- Backs the billed/outstanding half of InvoiceModeTenantTotalsForPeriod
-- (IF-11 G3): tenant-wide rent figures for INVOICE-MODE leases only (the join
-- to rental.leases keeps schedule-mode leases' dual-run shadow invoices out).
SELECT
    COALESCE(SUM((i.total_amount_json->>'amount')::bigint), 0)::bigint AS billed,
    COALESCE(SUM(GREATEST((i.outstanding_amount->>'amount')::bigint, 0)), 0)::bigint AS outstanding
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled')
  AND i.period_start >= sqlc.arg(from_date)
  AND i.period_start <= sqlc.arg(to_date);

-- name: InvoiceModeTenantCollectedTotal :one
-- Backs the Collected half of InvoiceModeTenantTotalsForPeriod (IF-11 G3):
-- settlement allocations (clearance date) for the tenant's invoice-mode
-- leases' invoices in the period.
SELECT COALESCE(SUM((a.amount->>'amount')::bigint), 0)::bigint AS collected
FROM financial.payment_allocations a
JOIN financial.invoices i ON i.id = a.invoice_id
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND l.billing_mode = 'invoice'
  AND a.applied_at >= sqlc.arg(from_date)
  AND a.applied_at <= sqlc.arg(to_date);

-- Phase 3 (final deferred-reads wave) — paginated lists + dynamic-filter
-- reads. Paginated methods pair a fixed-WHERE/ORDER `:many` page query with a
-- `:one` COUNT query (no LIMIT/OFFSET) computing the total, matching the
-- GORM bodies' two-query (Count then Find) shape exactly. Dynamic-filter
-- methods (AgencyInvoicePayments, RenterInvoicePayments) are each ONE static
-- query using the sqlc.narg('x')::type IS NULL OR col = sqlc.narg('x') idiom
-- (see renter_statement.sql's ListRenterStatementsForTenant precedent) —
-- every GORM switch-branch is decomposed into independent, orthogonal
-- optional predicates that AND together, rather than branching in SQL.

-- name: ListOpenInvoicesByClient :many
-- Backs FindOpenByClient: a client's issued, not-fully-paid invoices
-- (sent/viewed/partial/overdue). Allocation order (FIFO consumed by
-- CorrelatePayment): rent/other first, PENALTIES LAST, each oldest-due first —
-- so a partial payment clears principal before penalties. Explicit tenant_id
-- predicate matches the GORM body verbatim (redundant with RLS).
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND client_id = sqlc.arg('client_id')
  AND status IN ('sent', 'viewed', 'partial', 'overdue')
ORDER BY
  (CASE WHEN invoice_type = 'penalty' OR billing_role = 'penalty' THEN 1 ELSE 0 END) ASC,
  due_date ASC;

-- name: ListOpenInvoicesByClientAndLease :many
-- Backs FindOpenByClientAndLease: a client's open invoices for ONE lease, in the
-- same allocation order (penalties last, oldest-due first). Used by the renter
-- pay-toward-account flow, which is per-lease (the ledger double-entry and avis
-- are per-lease), so settlement must never span the renter's other leases.
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND client_id = sqlc.arg('client_id')
  AND COALESCE(lease_id, contract_id) = sqlc.arg('lease_id')
  AND status IN ('sent', 'viewed', 'partial', 'overdue')
ORDER BY
  (CASE WHEN invoice_type = 'penalty' OR billing_role = 'penalty' THEN 1 ELSE 0 END) ASC,
  due_date ASC;

-- name: ListRecurringInvoicePeriodStarts :many
-- Backs ListRecurringInvoicePeriodStarts: every issued recurring invoice's
-- period_start for a lease (the rolling generator's "already issued" set).
-- No tenant_id predicate — the GORM body has none either (lease_id alone);
-- the sqlc dispatch scopes via database.TenantFromContext(ctx), matching the
-- getByIDSQLC convention for methods with no tenantID parameter.
SELECT period_start FROM financial.invoices
WHERE lease_id = sqlc.arg('lease_id')
  AND billing_role = 'recurring'
  AND period_start IS NOT NULL;

-- name: ListLeaseBilledPeriods :many
-- Backs ListLeaseBilledPeriods: the span every recurring or first invoice of a
-- lease bills (imported or generated), so the rolling generator never issues a
-- period that overlaps one. Same tenant scoping as ListRecurringInvoicePeriodStarts.
SELECT period_start, COALESCE(period_end, period_start)::date AS period_end
FROM financial.invoices
WHERE lease_id = sqlc.arg('lease_id')
  AND billing_role IN ('recurring', 'first')
  AND period_start IS NOT NULL;

-- name: ListLatestRecurringInvoicesForTenant :many
-- Backs LatestRecurringInvoicesForTenant: DISTINCT ON (lease_id) collapses to
-- the single most-recent-period billing_role='recurring' invoice per lease.
SELECT DISTINCT ON (lease_id) lease_id, id, invoice_number
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND billing_role = 'recurring'
  AND lease_id IS NOT NULL
ORDER BY lease_id, period_start DESC;

-- name: ListInvoicesByTenant :many
-- Backs GetByTenant's page.
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountInvoicesByTenant :one
-- Backs GetByTenant's total.
SELECT COUNT(*) FROM financial.invoices WHERE tenant_id = sqlc.arg('tenant_id');

-- name: ListInvoicesByClient :many
-- Backs GetByClient's page.
SELECT * FROM financial.invoices
WHERE client_id = sqlc.arg('client_id') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountInvoicesByClient :one
-- Backs GetByClient's total.
SELECT COUNT(*) FROM financial.invoices
WHERE client_id = sqlc.arg('client_id') AND tenant_id = sqlc.arg('tenant_id');

-- name: ListInvoicesByStatus :many
-- Backs GetByStatus's page.
SELECT * FROM financial.invoices
WHERE status = sqlc.arg('status') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountInvoicesByStatus :one
-- Backs GetByStatus's total.
SELECT COUNT(*) FROM financial.invoices
WHERE status = sqlc.arg('status') AND tenant_id = sqlc.arg('tenant_id');

-- name: ListInvoicesByDateRange :many
-- Backs GetByDateRange's page.
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND created_at BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date')
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountInvoicesByDateRange :one
-- Backs GetByDateRange's total.
SELECT COUNT(*) FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND created_at BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date');

-- name: ListOverdueInvoices :many
-- Backs GetOverdueInvoices's page. due_date stays `date` with no cast on the
-- `now` param (matching ArrearsForLeaseBefore's comment: Postgres resolves
-- the parameter as `date` against a date column, truncating time-of-day).
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND due_date < sqlc.arg('now')
  AND status IN ('sent', 'partial')
ORDER BY due_date ASC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountOverdueInvoices :one
-- Backs GetOverdueInvoices's total.
SELECT COUNT(*) FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND due_date < sqlc.arg('now')
  AND status IN ('sent', 'partial');

-- name: ListInvoicesByProperty :many
-- Backs GetByProperty (no pagination, no total — matches the GORM body).
SELECT * FROM financial.invoices
WHERE property_id = sqlc.arg('property_id') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC;

-- name: ListInvoicesByLease :many
-- Backs GetByLease (no pagination, no total). Matches on either lease_id or
-- the legacy contract_id pointer, most-recent issue_date first.
SELECT * FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (lease_id = sqlc.arg('lease_id') OR contract_id = sqlc.arg('lease_id'))
ORDER BY issue_date DESC;

-- name: UpcomingDueInvoicesForLease :many
-- Backs UpcomingDueInvoicesForLease, replacing the private
-- dueInvoices(where string, ...) raw-WHERE helper with the static shape this
-- caller uses (see OverdueInvoicesForTenant below for the tenant-wide
-- sibling). JOINs rental.leases only to source the id — the same shape the
-- GORM raw SQL joins for, even though this variant doesn't filter on
-- billing_mode.
SELECT i.id AS invoice_id, COALESCE(i.lease_id, i.contract_id) AS lease_id, i.due_date,
       (i.outstanding_amount->>'amount')::bigint AS amount,
       COALESCE(i.outstanding_amount->>'currency', 'XOF')::text AS currency
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id')
  AND (i.lease_id = sqlc.arg('lease_id') OR i.contract_id = sqlc.arg('lease_id'))
  AND i.status NOT IN ('draft', 'cancelled', 'paid')
  AND (i.outstanding_amount->>'amount')::bigint > 0
  AND i.due_date >= sqlc.arg('today')
ORDER BY i.due_date ASC;

-- name: OverdueInvoicesForTenant :many
-- Backs OverdueInvoicesForTenant, the tenant-wide sibling of
-- UpcomingDueInvoicesForLease: issued, not-fully-paid invoices past due for a
-- tenant's INVOICE-MODE leases only (the billing_mode join keeps
-- schedule-mode shadow invoices out).
SELECT i.id AS invoice_id, COALESCE(i.lease_id, i.contract_id) AS lease_id, i.due_date,
       (i.outstanding_amount->>'amount')::bigint AS amount,
       COALESCE(i.outstanding_amount->>'currency', 'XOF')::text AS currency
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled', 'paid')
  AND (i.outstanding_amount->>'amount')::bigint > 0
  AND i.due_date < sqlc.arg('today')
ORDER BY i.due_date ASC;

-- name: OpenInvoicesForLeaseBefore :many
-- Backs OpenInvoicesForLeaseBefore: the itemised drill-down behind
-- ArrearsForLeaseBefore — same lease, same cut-off, same predicate — oldest
-- period first.
SELECT id, invoice_number, period_start,
       (outstanding_amount->>'amount')::bigint AS outstanding
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (lease_id = sqlc.arg('lease_id') OR contract_id = sqlc.arg('lease_id'))
  AND status NOT IN ('draft', 'cancelled')
  AND period_start IS NOT NULL
  AND period_start < sqlc.arg('before_date')
  AND (outstanding_amount->>'amount')::bigint > 0
ORDER BY period_start ASC;

-- name: RenterNextDueInvoice :one
-- Backs RenterNextDueInvoice: a renter's earliest still-owed invoice across
-- their invoice-mode leases. Fixed-shape (no optional filters), single row.
-- invoice_id/lease_id are cast ::text (not left as uuid) because the domain
-- row (RenterInvoicePaymentRow) carries them as plain strings, matching the
-- GORM raw SQL's own ::text casts. period_start/period_end/due_date mix a
-- `date` column with a `timestamptz` fallback (created_at) in COALESCE,
-- exactly like the GORM raw SQL; each date-typed branch is cast ::timestamptz
-- explicitly so the result type is unambiguous to both Postgres and sqlc,
-- with the same effective values Postgres's own implicit COALESCE type
-- resolution would produce.
SELECT i.id::text AS invoice_id,
       COALESCE(i.lease_id, i.contract_id)::text AS lease_id,
       COALESCE(p.title, p.property_code, 'Property')::text AS property_name,
       COALESCE(i.period_start::timestamptz, i.due_date::timestamptz, i.created_at) AS period_start,
       COALESCE(i.period_end::timestamptz, i.period_start::timestamptz, i.due_date::timestamptz, i.created_at) AS period_end,
       COALESCE(i.due_date::timestamptz, i.period_start::timestamptz, i.created_at) AS due_date,
       (i.total_amount_json->>'amount')::numeric AS amount,
       COALESCE(i.total_amount_json->>'currency', i.outstanding_amount->>'currency', 'XOF')::text AS currency,
       ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric)::numeric AS paid_amount,
       (i.outstanding_amount->>'amount')::numeric AS balance,
       (CASE WHEN i.due_date < now() THEN 'overdue' ELSE 'pending' END)::text AS status
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
LEFT JOIN property.properties p ON p.id = l.property_id
WHERE l.renter_id = sqlc.arg('renter_id') AND l.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice' AND l.deleted_at IS NULL
  AND i.status NOT IN ('draft', 'cancelled')
  AND (i.outstanding_amount->>'amount')::numeric > 0
ORDER BY COALESCE(i.due_date, i.period_start) ASC
LIMIT 1;

-- name: ListRenterInvoicePayments :many
-- Backs RenterInvoicePayments's page. Same COALESCE/::text/::timestamptz
-- shape as RenterNextDueInvoice above, plus the newest-due-first ordering and
-- the three OPTIONAL filters (year, lease_id, status) as independent
-- sqlc.narg predicates. `status` decomposes the GORM switch's four synthetic
-- values (paid/overdue/partial/pending) into one OR-chain gated by a nullable
-- text narg: passing a NULL narg (any value outside those four, including
-- "") disables the filter entirely, matching the GORM switch having no
-- default branch.
-- payment_method surfaces the latest settling allocation's method (set on
-- correlation from the settling financial.payments.payment_method — see
-- PaymentService.ApplyCompletedPaymentToInvoice) so the renter portal shows
-- e.g. "wave"/"orange_money" instead of leaving the field null.
SELECT i.id::text AS invoice_id,
       COALESCE(i.lease_id, i.contract_id)::text AS lease_id,
       COALESCE(p.title, p.property_code, 'Property')::text AS property_name,
       COALESCE(i.period_start::timestamptz, i.due_date::timestamptz, i.created_at) AS period_start,
       COALESCE(i.period_end::timestamptz, i.period_start::timestamptz, i.due_date::timestamptz, i.created_at) AS period_end,
       COALESCE(i.due_date::timestamptz, i.period_start::timestamptz, i.created_at) AS due_date,
       (i.total_amount_json->>'amount')::numeric AS amount,
       COALESCE(i.total_amount_json->>'currency', i.outstanding_amount->>'currency', 'XOF')::text AS currency,
       ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric)::numeric AS paid_amount,
       (i.outstanding_amount->>'amount')::numeric AS balance,
       (CASE
           WHEN (i.outstanding_amount->>'amount')::numeric <= 0 THEN 'paid'
           WHEN i.due_date < now() THEN 'overdue'
           WHEN ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric) > 0 THEN 'partial'
           ELSE 'pending'
       END)::text AS status,
       COALESCE(
             (SELECT MAX(pa.applied_at) FROM financial.payment_allocations pa WHERE pa.invoice_id = i.id),
             (SELECT COALESCE(p2.completed_at, p2.created_at) FROM financial.payments p2
                 WHERE p2.invoice_id = i.id AND p2.status = 'completed'
                 ORDER BY COALESCE(p2.completed_at, p2.created_at) DESC LIMIT 1)
       )::timestamptz AS payment_date,
       COALESCE(
             (SELECT pa.method FROM financial.payment_allocations pa
                 WHERE pa.invoice_id = i.id
                 ORDER BY pa.applied_at DESC LIMIT 1),
             -- Fall back to the settling payment's method: the legacy
             -- "mark invoice as paid" handler can settle the invoice before the
             -- correlator runs, leaving no allocation row (the correlator then
             -- finds nothing open to allocate). financial.payments still carries
             -- the method. Mirrors the schedule-mode COALESCE(rp, fp) fallback.
             (SELECT p2.payment_method FROM financial.payments p2
                 WHERE p2.invoice_id = i.id AND p2.status = 'completed'
                 ORDER BY COALESCE(p2.completed_at, p2.created_at) DESC LIMIT 1),
             ''
       )::text AS payment_method
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
LEFT JOIN property.properties p ON p.id = l.property_id
WHERE l.renter_id = sqlc.arg('renter_id') AND l.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice' AND l.deleted_at IS NULL
  AND i.status NOT IN ('draft', 'cancelled')
  AND (sqlc.narg('year')::int IS NULL
       OR EXTRACT(YEAR FROM COALESCE(i.due_date, i.period_start, i.created_at::date)) = sqlc.narg('year'))
  AND (sqlc.narg('lease_id')::uuid IS NULL OR COALESCE(i.lease_id, i.contract_id) = sqlc.narg('lease_id'))
  AND (
        sqlc.narg('status')::text IS NULL
        OR (sqlc.narg('status') = 'paid' AND (i.outstanding_amount->>'amount')::numeric <= 0)
        OR (sqlc.narg('status') = 'overdue' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date < now())
        OR (sqlc.narg('status') = 'partial' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date >= now()
            AND ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric) > 0)
        OR (sqlc.narg('status') = 'pending' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date >= now()
            AND ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric) <= 0)
      )
ORDER BY COALESCE(i.due_date, i.period_start) DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterInvoicePayments :one
-- Backs RenterInvoicePayments's total — same joins + filters, no pagination.
SELECT COUNT(*)
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE l.renter_id = sqlc.arg('renter_id') AND l.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice' AND l.deleted_at IS NULL
  AND i.status NOT IN ('draft', 'cancelled')
  AND (sqlc.narg('year')::int IS NULL
       OR EXTRACT(YEAR FROM COALESCE(i.due_date, i.period_start, i.created_at::date)) = sqlc.narg('year'))
  AND (sqlc.narg('lease_id')::uuid IS NULL OR COALESCE(i.lease_id, i.contract_id) = sqlc.narg('lease_id'))
  AND (
        sqlc.narg('status')::text IS NULL
        OR (sqlc.narg('status') = 'paid' AND (i.outstanding_amount->>'amount')::numeric <= 0)
        OR (sqlc.narg('status') = 'overdue' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date < now())
        OR (sqlc.narg('status') = 'partial' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date >= now()
            AND ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric) > 0)
        OR (sqlc.narg('status') = 'pending' AND (i.outstanding_amount->>'amount')::numeric > 0 AND i.due_date >= now()
            AND ((i.total_amount_json->>'amount')::numeric - (i.outstanding_amount->>'amount')::numeric) <= 0)
      );

-- name: ListAgencyInvoicePayments :many
-- Backs AgencyInvoicePayments's page. The GORM `filter` switch (all/overdue/
-- pending/due_range) decomposes into independent optional predicates: the Go
-- dispatch sets due_before for "overdue", due_after_or_eq for "pending",
-- due_range_from/to for "due_range", and require_outstanding for the two
-- outstanding>0 variants — "all" leaves every narg NULL and
-- require_outstanding false, so the whole block is a no-op, matching the
-- GORM switch's "all" branch (no extra predicate).
SELECT i.id AS invoice_id, COALESCE(i.lease_id, i.contract_id) AS lease_id, i.due_date,
       (i.total_amount_json->>'amount')::bigint AS total_amount,
       (i.outstanding_amount->>'amount')::bigint AS outstanding,
       COALESCE(i.total_amount_json->>'currency', i.outstanding_amount->>'currency', 'XOF')::text AS currency,
       i.status AS status
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled')
  AND (sqlc.narg('due_before')::timestamptz IS NULL OR i.due_date < sqlc.narg('due_before'))
  AND (sqlc.narg('due_after_or_eq')::timestamptz IS NULL OR i.due_date >= sqlc.narg('due_after_or_eq'))
  AND (NOT sqlc.arg('require_outstanding')::boolean OR (i.outstanding_amount->>'amount')::bigint > 0)
  AND (sqlc.narg('due_range_from')::timestamptz IS NULL OR i.due_date >= sqlc.narg('due_range_from'))
  AND (sqlc.narg('due_range_to')::timestamptz IS NULL OR i.due_date <= sqlc.narg('due_range_to'))
ORDER BY i.due_date ASC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountAgencyInvoicePayments :one
-- Backs AgencyInvoicePayments's total — same filters, no pagination.
SELECT COUNT(*)
FROM financial.invoices i
JOIN rental.leases l ON l.id = COALESCE(i.lease_id, i.contract_id) AND l.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id')
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled')
  AND (sqlc.narg('due_before')::timestamptz IS NULL OR i.due_date < sqlc.narg('due_before'))
  AND (sqlc.narg('due_after_or_eq')::timestamptz IS NULL OR i.due_date >= sqlc.narg('due_after_or_eq'))
  AND (NOT sqlc.arg('require_outstanding')::boolean OR (i.outstanding_amount->>'amount')::bigint > 0)
  AND (sqlc.narg('due_range_from')::timestamptz IS NULL OR i.due_date >= sqlc.narg('due_range_from'))
  AND (sqlc.narg('due_range_to')::timestamptz IS NULL OR i.due_date <= sqlc.narg('due_range_to'));

-- name: InvoiceRevenueByDay :many
-- Backs GetRevenueByPeriod's period="day" (and default) branch. The GORM body
-- queries the UNQUALIFIED "invoices" table (missing the "financial." schema
-- prefix) and SUMs the legacy plain-numeric total_amount column into a
-- domain.RevenueData.Amount field typed sharedDomain.Money (which implements
-- sql.Scanner expecting a JSON-shaped value, not a bare numeric) — both would
-- fail against a real deployment (confirmed zero production callers: only
-- mock repositories implement this method to satisfy the interface). Since
-- there is no working behaviour to faithfully port, this query is corrected
-- (schema-qualified financial.invoices; the Money-shaped total_amount_json
-- column extracted the same way every other invoice aggregate does) so the
-- sqlc path is the first actually-working implementation; the untouched GORM
-- body remains exactly as broken as before when the pilot is off.
SELECT DATE(created_at)::text AS period,
       COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS amount,
       COUNT(*) AS count
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND created_at BETWEEN sqlc.arg('from_date') AND sqlc.arg('to_date')
  AND status = 'paid'
GROUP BY period
ORDER BY period;

-- name: InvoiceRevenueByWeek :many
-- Backs GetRevenueByPeriod's period="week" branch. See InvoiceRevenueByDay.
SELECT DATE_TRUNC('week', created_at)::text AS period,
       COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS amount,
       COUNT(*) AS count
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND created_at BETWEEN sqlc.arg('from_date') AND sqlc.arg('to_date')
  AND status = 'paid'
GROUP BY period
ORDER BY period;

-- name: InvoiceRevenueByMonth :many
-- Backs GetRevenueByPeriod's period="month" branch. See InvoiceRevenueByDay.
SELECT DATE_TRUNC('month', created_at)::text AS period,
       COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS amount,
       COUNT(*) AS count
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id')
  AND created_at BETWEEN sqlc.arg('from_date') AND sqlc.arg('to_date')
  AND status = 'paid'
GROUP BY period
ORDER BY period;

-- Phase B (Bundle 4) — remaining invoice writes (Update/Delete/bulk/leaf reads
-- for the domain-interface bare methods) on the pgx write path, completing the
-- invoice repository's GORM-exit.

-- name: UpdateInvoice :execrows
-- Mirrors InvoiceRepository.Update's GORM Save(): Save() sends the WHOLE
-- struct on every call (autoUpdateTime stamps updated_at unconditionally), so
-- every mutable column is rewritten here too — same column set as
-- CreateInvoice, minus the immutable id/tenant_id/created_at/created_by.
-- updated_at MUST be stamped by the caller (invoiceToUpdateParams) before this
-- runs, exactly mirroring GORM's autoUpdateTime tag. WHERE is id+tenant_id (RLS
-- also scopes the connection, but the explicit tenant_id predicate matches the
-- Vendor/Disbursement Update convention and gives a rows-affected
-- not-found/stale signal the GORM Save() call site never had — a strict
-- improvement, not a behaviour change, since every caller loads-then-saves the
-- same tenant's row).
UPDATE financial.invoices
SET
    updated_at = sqlc.arg('updated_at'), updated_by = sqlc.arg('updated_by'),
    invoice_number = sqlc.arg('invoice_number'), external_id = sqlc.arg('external_id'),
    invoice_type = sqlc.arg('invoice_type'), title = sqlc.arg('title'),
    description = sqlc.arg('description'), currency = sqlc.arg('currency'),
    subtotal_amount = sqlc.arg('subtotal_amount'), tax_amount_json = sqlc.arg('tax_amount_json'),
    discount_amount_json = sqlc.arg('discount_amount_json'), total_amount_json = sqlc.arg('total_amount_json'),
    paid_amount_json = sqlc.arg('paid_amount_json'), outstanding_amount = sqlc.arg('outstanding_amount'),
    client_id = sqlc.arg('client_id'), client_name = sqlc.arg('client_name'),
    client_email = sqlc.arg('client_email'), client_phone = sqlc.arg('client_phone'),
    client_street = sqlc.arg('client_street'), client_city = sqlc.arg('client_city'),
    client_region = sqlc.arg('client_region'), client_postal_code = sqlc.arg('client_postal_code'),
    client_country = sqlc.arg('client_country'),
    billing_street = sqlc.arg('billing_street'), billing_city = sqlc.arg('billing_city'),
    billing_region = sqlc.arg('billing_region'), billing_postal_code = sqlc.arg('billing_postal_code'),
    billing_country = sqlc.arg('billing_country'),
    status = sqlc.arg('status'), status_history = sqlc.arg('status_history'),
    issue_date = sqlc.arg('issue_date'), due_date = sqlc.arg('due_date'),
    sent_date = sqlc.arg('sent_date'), paid_date = sqlc.arg('paid_date'), cancelled_date = sqlc.arg('cancelled_date'),
    property_id = sqlc.arg('property_id'), contract_id = sqlc.arg('contract_id'), project_id = sqlc.arg('project_id'),
    lease_id = sqlc.arg('lease_id'), billing_role = sqlc.arg('billing_role'), lease_type = sqlc.arg('lease_type'),
    period_start = sqlc.arg('period_start'), period_end = sqlc.arg('period_end'),
    country = sqlc.arg('country'), amount_in_words = sqlc.arg('amount_in_words'),
    rule_set_snapshot = sqlc.arg('rule_set_snapshot'),
    recurring_schedule_id = sqlc.arg('recurring_schedule_id'), schedule_occurrence = sqlc.arg('schedule_occurrence'),
    payments = sqlc.arg('payments'), payment_terms = sqlc.arg('payment_terms'), payment_methods = sqlc.arg('payment_methods'),
    tax_rate = sqlc.arg('tax_rate'), tax_type = sqlc.arg('tax_type'), tax_registration = sqlc.arg('tax_registration'),
    template = sqlc.arg('template'), language = sqlc.arg('language'), notes = sqlc.arg('notes'), terms = sqlc.arg('terms'),
    reminders_sent = sqlc.arg('reminders_sent'), last_reminder_at = sqlc.arg('last_reminder_at'), next_reminder_at = sqlc.arg('next_reminder_at'),
    tags = sqlc.arg('tags'), metadata = sqlc.arg('metadata')
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: UpdateInvoiceMetadata :execrows
-- Column-targeted metadata-only write (metadata + updated_at/updated_by). Unlike
-- UpdateInvoice (which rewrites the WHOLE aggregate from an in-memory struct),
-- this touches ONLY the metadata column, so a caller holding a stale invoice
-- snapshot (e.g. the async avis/PDF render, which loads the invoice on
-- invoice.created and saves back the PDF path ~seconds later) can record the PDF
-- info WITHOUT clobbering a concurrent settlement's status/paid_amount/
-- outstanding writes. WHERE is id+tenant_id (RLS also scopes the connection);
-- :execrows gives a not-found/stale signal.
UPDATE financial.invoices
SET metadata = sqlc.arg('metadata'),
    updated_at = sqlc.arg('updated_at'),
    updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteInvoice :execrows
-- Mirrors InvoiceRepository.Delete: domain.Invoice has no deleted_at column
-- (unlike rental.leases), so GORM's Delete(&domain.Invoice{}, "id = ?", id) is
-- already a hard DELETE — this is a byte-for-byte port, just with an added
-- tenant_id predicate (defense-in-depth; RLS already scopes the connection).
DELETE FROM financial.invoices WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: BulkUpdateInvoiceStatus :exec
-- Mirrors InvoiceRepository.BulkUpdateStatus's GORM body exactly: no tenant_id
-- predicate (relies solely on RLS, same as the GORM path relied solely on
-- ambient session scoping) and no status-transition guard.
UPDATE financial.invoices SET status = sqlc.arg('status') WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: BulkSendInvoices :exec
-- Mirrors InvoiceRepository.BulkSend's GORM body exactly: status→sent +
-- sent_date, only for currently-draft invoices, no tenant_id predicate
-- (RLS-scoped, matching the GORM path).
UPDATE financial.invoices
SET status = 'sent', sent_date = sqlc.arg('sent_date')
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND status = 'draft';

-- name: TenantOutstandingAmount :one
-- Corrected implementation backing GetOutstandingAmount (Phase B, Bundle 4).
-- The historical GORM body (`SUM(outstanding_amount)` on the raw jsonb column,
-- no ->>'amount' extraction) always errors ("function sum(jsonb) does not
-- exist") — a pre-existing bug, not a faithfully-portable behaviour, and it has
-- zero production callers (only mocks/the domain interface reference it — see
-- invoice_sqlc_reader.go's package doc). This mirrors the same "fix it since
-- there's nothing faithful to port" precedent GetRevenueByPeriod's sqlc version
-- already set.
SELECT COALESCE(SUM((outstanding_amount->>'amount')::bigint), 0)::bigint AS total
FROM financial.invoices
WHERE tenant_id = sqlc.arg('tenant_id') AND (outstanding_amount->>'amount')::numeric > 0;

-- name: OwnerStatementWithheldForLease :one
-- Renter withholding (property tax redesign §6.2): the rent the renter withheld for the owner's tax on the
-- lease's invoices billed in the period (rent_withholding lines, as a positive amount).
SELECT COALESCE(-SUM((ii.total_price->>'amount')::bigint), 0)::bigint AS withheld
FROM financial.invoice_items ii
JOIN financial.invoices i ON i.id = ii.invoice_id
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
  AND i.status NOT IN ('draft', 'cancelled')
  AND ii.kind = 'rent_withholding'
  AND i.period_start >= sqlc.arg(period_start)
  AND i.period_start <= sqlc.arg(period_end);

-- name: OwnerStatementMonthlyWithheldForLease :many
-- The monthly equivalent of OwnerStatementWithheldForLease for a year (months with withholding only).
SELECT EXTRACT(MONTH FROM i.period_start)::int AS month,
       COALESCE(-SUM((ii.total_price->>'amount')::bigint), 0)::bigint AS withheld
FROM financial.invoice_items ii
JOIN financial.invoices i ON i.id = ii.invoice_id
WHERE i.tenant_id = sqlc.arg(tenant_id)
  AND (i.lease_id = sqlc.arg(lease_id) OR i.contract_id = sqlc.arg(lease_id))
  AND i.status NOT IN ('draft', 'cancelled')
  AND ii.kind = 'rent_withholding'
  AND i.period_start >= make_date(sqlc.arg(year)::int, 1, 1)
  AND i.period_start < make_date(sqlc.arg(year)::int + 1, 1, 1)
GROUP BY 1;

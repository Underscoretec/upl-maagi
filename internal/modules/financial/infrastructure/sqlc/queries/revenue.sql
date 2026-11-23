-- Aggregates wave — RevenueRepository's static SUM/GROUP BY methods
-- (GetRevenueStats, GetRevenueByCategory, GetRevenueGrowth,
-- GetProjectedRevenue). New seam: RevenueRepository had no sqlc reader before
-- this file. Every query below carries an explicit tenant_id predicate
-- matching the GORM path; RLS on the RunInTenantTx connection is a second,
-- redundant layer, same posture as ledger_entry.sql.
--
-- financial.revenues.amount is a plain BIGINT column (not jsonb) paired with
-- a separate `currency` column — see the schema/domain reconciliation
-- referenced in sqlc.yaml. The GORM aggregate bodies hardcode "XOF" as the
-- Money currency for every result regardless of the row's actual currency
-- value; that is a pre-existing simplification in revenue_repository.go, not
-- something this migration changes — the Go dispatch layer keeps hardcoding
-- "XOF" to stay byte-for-byte compatible with the GORM path.
--
-- CRUD (Create/GetByID/Update/Delete) and the list methods (GetByTenant,
-- GetByPeriod, GetBySource, GetByDateRange) stay on GORM — they are simple
-- point/paginated reads and writes, out of scope for the aggregates wave.

-- name: SumRevenueByDateRange :one
-- Mirrors the "total revenue" / "previous period revenue" queries inside
-- GetRevenueStats — called twice with different [from, to] windows.
SELECT COALESCE(SUM(amount), 0)::bigint AS total
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz;

-- name: RevenueByCategory :many
-- Mirrors GetRevenueByCategory (category, amount, count; ORDER BY amount
-- DESC) and doubles as the ByCategory breakdown inside GetRevenueStats, which
-- only needs category+amount and does not care about row order (it folds the
-- rows into a map).
SELECT category,
       COALESCE(SUM(amount), 0)::bigint AS amount,
       COUNT(*) AS count
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY category
ORDER BY amount DESC;

-- name: RevenueBySource :many
-- Mirrors the BySource breakdown inside GetRevenueStats.
SELECT source,
       COALESCE(SUM(amount), 0)::bigint AS amount
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY source;

-- name: RevenueMonthly :many
-- Mirrors the MonthlyRevenue breakdown inside GetRevenueStats.
SELECT to_char(revenue_date, 'YYYY-MM') AS month,
       COALESCE(SUM(amount), 0)::bigint AS amount,
       COUNT(*) AS count
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY to_char(revenue_date, 'YYYY-MM')
ORDER BY month;

-- GetRevenueGrowth groups by one of three fixed date-truncation expressions
-- selected by the caller-supplied `period` string ("day"/"week"/"month",
-- defaulting to "day"). That is a fixed 3-way enumeration, not a dynamic
-- filter, so it is implemented as three separate compiled queries; the Go
-- dispatch layer picks one via the same switch the GORM path used to build
-- `groupBy`.

-- name: RevenueGrowthByDay :many
-- Mirrors GetRevenueGrowth(period="day") (also the default branch). GROUP BY
-- repeats the to_char(...) expression rather than the "period" output alias —
-- unlike ORDER BY, Postgres's GROUP BY does not resolve SELECT-list aliases.
SELECT to_char(revenue_date, 'YYYY-MM-DD') AS period,
       COALESCE(SUM(amount), 0)::bigint AS amount
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY to_char(revenue_date, 'YYYY-MM-DD')
ORDER BY period;

-- name: RevenueGrowthByWeek :many
-- Mirrors GetRevenueGrowth(period="week"). See RevenueGrowthByDay above for
-- why GROUP BY repeats the expression instead of the "period" alias.
SELECT to_char(date_trunc('week', revenue_date), 'YYYY-MM-DD') AS period,
       COALESCE(SUM(amount), 0)::bigint AS amount
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY to_char(date_trunc('week', revenue_date), 'YYYY-MM-DD')
ORDER BY period;

-- name: RevenueGrowthByMonth :many
-- Mirrors GetRevenueGrowth(period="month"). See RevenueGrowthByDay above for
-- why GROUP BY repeats the expression instead of the "period" alias.
SELECT to_char(revenue_date, 'YYYY-MM') AS period,
       COALESCE(SUM(amount), 0)::bigint AS amount
FROM financial.revenues
WHERE tenant_id = $1
  AND revenue_date >= sqlc.arg(from_date)::timestamptz
  AND revenue_date <= sqlc.arg(to_date)::timestamptz
GROUP BY to_char(revenue_date, 'YYYY-MM')
ORDER BY period;

-- Deferred-reads phase (final): the four paginated/date-range list methods
-- (GetByTenant, GetByPeriod, GetBySource, GetByDateRange). Each carries an
-- explicit tenant_id predicate, same posture as the aggregates above (RLS on
-- the RunInTenantTx connection is a second, redundant layer). SELECT * so all
-- four share the generated full-row model (one mapper), same pattern as the
-- owner_account.sql / renter_account.sql point-read queries.

-- name: ListRevenuesByTenant :many
-- Mirrors RevenueRepository.GetByTenant: all of the tenant's revenue records,
-- revenue_date DESC, paginated.
SELECT * FROM financial.revenues
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY revenue_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRevenuesByTenant :one
-- Total for ListRevenuesByTenant — same tenant_id predicate, no pagination.
SELECT COUNT(*) AS count FROM financial.revenues WHERE tenant_id = sqlc.arg('tenant_id');

-- name: ListRevenuesByPeriod :many
-- Mirrors RevenueRepository.GetByPeriod: tenant_id + period exact match,
-- revenue_date DESC, paginated.
SELECT * FROM financial.revenues
WHERE tenant_id = sqlc.arg('tenant_id') AND period = sqlc.arg('period')
ORDER BY revenue_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRevenuesByPeriod :one
-- Total for ListRevenuesByPeriod — same predicates, no pagination.
SELECT COUNT(*) AS count
FROM financial.revenues
WHERE tenant_id = sqlc.arg('tenant_id') AND period = sqlc.arg('period');

-- name: ListRevenuesBySource :many
-- Mirrors RevenueRepository.GetBySource: source + tenant_id exact match,
-- revenue_date DESC, paginated.
SELECT * FROM financial.revenues
WHERE source = sqlc.arg('source') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY revenue_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRevenuesBySource :one
-- Total for ListRevenuesBySource — same predicates, no pagination.
SELECT COUNT(*) AS count
FROM financial.revenues
WHERE source = sqlc.arg('source') AND tenant_id = sqlc.arg('tenant_id');

-- name: ListRevenuesByDateRange :many
-- Mirrors RevenueRepository.GetByDateRange: tenant_id + revenue_date BETWEEN
-- [start_date, end_date] inclusive, revenue_date DESC. Not paginated (the
-- domain method returns the whole slice, no total) — matching GORM exactly.
SELECT * FROM financial.revenues
WHERE tenant_id = sqlc.arg('tenant_id')
  AND revenue_date BETWEEN sqlc.arg('start_date')::timestamptz AND sqlc.arg('end_date')::timestamptz
ORDER BY revenue_date DESC;

-- name: AvgMonthlyRevenue :one
-- Mirrors GetProjectedRevenue's average-monthly-revenue subquery (average of
-- the per-month SUM over the trailing 6-month window the Go layer computes).
-- Cast to bigint (Postgres round-half-away-from-zero) so sqlc emits a plain
-- int64 — the GORM Raw() body scanned the numeric AVG() result directly into
-- an int64 Go field, which only round-trips cleanly for a whole-number
-- average; casting in SQL makes the rounding explicit instead of relying on
-- the database driver's numeric-to-int64 string parsing.
SELECT COALESCE(AVG(monthly_sum), 0)::bigint AS avg
FROM (
  SELECT COALESCE(SUM(amount), 0) AS monthly_sum
  FROM financial.revenues
  WHERE tenant_id = $1
    AND revenue_date >= sqlc.arg(from_date)::timestamptz
    AND revenue_date <= sqlc.arg(to_date)::timestamptz
  GROUP BY to_char(revenue_date, 'YYYY-MM')
) AS monthly_avgs;

-- name: GetRevenueByID :one
-- Mirrors RevenueRepository.GetByID (db.First(&revenue, "id = ?", id)). No
-- tenant_id predicate by design — the GORM path relied entirely on the
-- RLS-scoped connection from TenantContextMiddleware, so the sqlc reader
-- derives tenant scope from database.TenantFromContext(ctx) instead, same
-- pattern as recurring_schedule_sqlc_reader.go's getByIDSQLC.
SELECT * FROM financial.revenues WHERE id = $1;

-- Phase B (GORM-exit) — writes. Revenue.BeforeCreate/BeforeUpdate (transaction.go)
-- copy Amount.Amount → the `amount` BIGINT column and Amount.Currency → `currency`
-- before every GORM write; there is no pgx equivalent of a GORM hook, so the Go
-- mapper (revenue_sqlc_writer.go) derives amount/currency from the domain's
-- Amount field explicitly instead of reading AmountValue/Currency. `category` is
-- written ONCE from RevenueType — Category (gorm:"-") is in-memory only and must
-- NOT be re-emitted (GORM's dual-mapping-to-one-column bug this struct's comment
-- documents). version/recognition_date/is_recurring/recurring_frequency/
-- next_expected_date/is_projected/confidence_score/description have no matching
-- domain.Revenue field, so they are left out of the column list entirely — exactly
-- like a GORM db.Create(revenue), which only ever writes the columns backing its
-- own struct fields, letting the table defaults (version=0, recognition_date=now(),
-- is_recurring=false, is_projected=false) apply for the rest.

-- name: CreateRevenue :exec
INSERT INTO financial.revenues (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    revenue_number, category, source,
    amount, currency,
    period, start_date, end_date, revenue_date,
    property_id, transaction_id, agent_id,
    subcategory, notes, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11,
    $12, $13, $14, $15,
    $16, $17, $18,
    $19, $20, $21
);

-- name: UpdateRevenue :execrows
-- Mirrors RevenueRepository.Update (db.Save(revenue)). id/tenant_id/created_at/
-- created_by are immutable and excluded from SET, same convention as
-- UpdateDisbursement — WHERE is id+tenant_id only.
UPDATE financial.revenues
SET
    updated_at = $3, updated_by = $4,
    category = $5, source = $6,
    amount = $7, currency = $8,
    period = $9, start_date = $10, end_date = $11, revenue_date = $12,
    property_id = $13, transaction_id = $14, agent_id = $15,
    subcategory = $16, notes = $17, metadata = $18
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteRevenue :exec
-- Mirrors RevenueRepository.Delete (db.Delete(&domain.Revenue{}, "id = ?", id)).
-- The GORM call carries no tenant_id predicate (RLS-only isolation on that path);
-- this query adds one defensively, matching every other Phase B leaf writer's
-- belt-and-braces posture — RLS on the RunInTenantTx connection already scopes it.
DELETE FROM financial.revenues WHERE id = $1 AND tenant_id = $2;

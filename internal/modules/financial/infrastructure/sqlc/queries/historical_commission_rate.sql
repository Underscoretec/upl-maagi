-- Track C — Phase 1 reads: historical_commission_rates. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant, so this query carries no
-- tenant_id predicate (mirroring the other Phase 1 read queries). SELECT * so the
-- shared FinancialHistoricalCommissionRate model is generated.

-- name: FindHistoricalCommissionRateAt :one
-- Mirrors HistoricalCommissionRateRepository.FindRateAt: the rate row whose period
-- covers asOf for the given owner. Deliberately does NOT filter by property_id so
-- owner-level rates (property_id IS NULL) are returned when no property-specific
-- row exists. When periods overlap, the row with the most recent period_start
-- wins (ORDER BY period_start DESC LIMIT 1), matching the GORM path.
--
-- as_of is compared as a timestamptz (not a bare date): the GORM path passes a
-- time.Time bound, so the driver sends a timestamptz and Postgres casts the DATE
-- columns up to timestamptz for the comparison. Casting the argument here keeps
-- the day-boundary semantics identical to GORM instead of truncating to a date.
SELECT * FROM financial.historical_commission_rates
WHERE owner_id = sqlc.arg(owner_id)
  AND period_start <= sqlc.arg(as_of)::timestamptz
  AND period_end >= sqlc.arg(as_of)::timestamptz
ORDER BY period_start DESC
LIMIT 1;

-- Phase B (GORM-exit): write. HistoricalCommissionRate has no explicit
-- BeforeCreate hook, but relies on GORM's default primary-key + autoCreateTime/
-- autoUpdateTime behaviour: id has `default:gen_random_uuid()` and is omitted
-- from the INSERT when zero (letting Postgres generate it), and created_at/
-- updated_at have `autoCreateTime`/`autoUpdateTime` (GORM sets both to time.Now()
-- in Go before the INSERT when the fields are zero, which they always are here
-- — NewHistoricalCommissionRate never sets them). historical_commission_rate_sqlc_writer.go
-- reproduces both behaviours in Go (generate the ID, stamp both timestamps)
-- before binding params, so this query always receives fully-populated values —
-- there is no server-side DEFAULT to lean on here. updated_by has no column on
-- this table (see FinancialHistoricalCommissionRate — no domain field either).

-- name: CreateHistoricalCommissionRate :exec
-- Mirrors HistoricalCommissionRateRepository.Create (plain db.Create(row); GORM's
-- PK-default + auto-timestamp hooks reproduced in Go by the writer).
INSERT INTO financial.historical_commission_rates (
    id, tenant_id, owner_id, property_id,
    period_start, period_end, rate,
    source_statement_id, notes,
    created_at, updated_at, created_by
) VALUES (
    $1, $2, $3, $4,
    $5, $6, $7,
    $8, $9,
    $10, $11, $12
);

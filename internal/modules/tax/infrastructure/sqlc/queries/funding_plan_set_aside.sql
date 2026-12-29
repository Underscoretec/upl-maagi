-- funding_plan_set_aside.sql — sqlc queries for tax.funding_plan_set_asides and the reads the deduction run needs
-- (property tax redesign P0.3 part B). The table is FORCE RLS on tenant_id; every query also filters on it.

-- name: ListRunningFundingPlanVersionsForOwner :many
-- The owner's active plan versions whose period includes the day, on plans whose tax mandate is still active.
SELECT v.*
FROM tax.funding_plan_versions v
JOIN tax.funding_plans p ON p.id = v.plan_id AND p.tenant_id = v.tenant_id
JOIN engagement.engagements e ON e.id = p.mandate_id AND e.tenant_id = p.tenant_id
WHERE v.tenant_id = sqlc.arg('tenant_id')
  AND p.owner_id = sqlc.arg('owner_id')
  AND v.status = 'active'
  AND v.effective_from <= sqlc.arg('day')::date
  AND (v.effective_to IS NULL OR v.effective_to >= sqlc.arg('day')::date)
  AND e.status = 'active'
ORDER BY v.effective_from DESC, v.version_number DESC;

-- name: ListFundingPlanMandateProperties :many
-- The property of the tax mandate of each of the owner's plans, with the plan currency.
SELECT p.id AS plan_id, p.currency, e.property_id AS mandate_property_id
FROM tax.funding_plans p
JOIN engagement.engagements e ON e.id = p.mandate_id AND e.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.owner_id = sqlc.arg('owner_id');

-- name: GetFundingPlanSetAsideByAllocation :one
SELECT * FROM tax.funding_plan_set_asides WHERE tenant_id = $1 AND allocation_id = $2;

-- name: InsertFundingPlanSetAside :execrows
-- ON CONFLICT DO NOTHING: a replay of an allocation, of a missed period or of a release changes nothing.
INSERT INTO tax.funding_plan_set_asides (
    id, tenant_id, plan_id, version_id, owner_id, kind, allocation_id, property_id, period_start, fiscal_year,
    target_increment, carried_in, wanted, amount, shortfall, shortfall_rule, currency, ledger_transaction_id,
    reason, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, sqlc.narg('allocation_id'), sqlc.narg('property_id'), $7, $8,
    $9, $10, $11, $12, $13, $14, $15, sqlc.narg('ledger_transaction_id'),
    $16, $17
)
ON CONFLICT DO NOTHING;

-- name: GetFundingPlanPeriodTotals :one
-- What a plan has set aside in a month and a fiscal year, what one version has targeted and set aside in
-- the month, and whether the version has any row for the month yet.
SELECT
    COALESCE(SUM(amount) FILTER (WHERE kind = 'set_aside' AND period_start = sqlc.arg('period_start')::date), 0)::bigint AS plan_period_set_aside,
    COALESCE(SUM(amount) FILTER (WHERE kind = 'set_aside' AND fiscal_year = sqlc.arg('fiscal_year')::int), 0)::bigint AS plan_year_set_aside,
    COALESCE(SUM(amount) FILTER (WHERE kind = 'set_aside' AND period_start = sqlc.arg('period_start')::date
                                   AND version_id = sqlc.arg('version_id')), 0)::bigint AS version_period_set_aside,
    COALESCE(SUM(target_increment + carried_in) FILTER (WHERE kind IN ('set_aside', 'missed_period')
                                   AND period_start = sqlc.arg('period_start')::date
                                   AND version_id = sqlc.arg('version_id')), 0)::bigint AS version_period_target,
    (COUNT(*) FILTER (WHERE kind IN ('set_aside', 'missed_period') AND period_start = sqlc.arg('period_start')::date
                        AND version_id = sqlc.arg('version_id')) > 0)::boolean AS version_has_period
FROM tax.funding_plan_set_asides
WHERE tenant_id = sqlc.arg('tenant_id') AND plan_id = sqlc.arg('plan_id');

-- name: GetLatestFundingPlanPeriodBefore :one
-- The most recent period of the plan before the given month and the shortfall its last row left.
SELECT period_start, shortfall
FROM tax.funding_plan_set_asides
WHERE tenant_id = $1 AND plan_id = $2 AND kind IN ('set_aside', 'missed_period') AND period_start < sqlc.arg('before')::date
ORDER BY period_start DESC, created_at DESC, id DESC
LIMIT 1;

-- name: GetFundingPlanReserveHeld :one
-- What the plan has put in the reserve and neither released nor paid to the tax authority: the plan's own share
-- of the owner's tax reserve.
SELECT (COALESCE(SUM(amount) FILTER (WHERE kind = 'set_aside'), 0)
        - COALESCE(SUM(amount) FILTER (WHERE kind = 'release'), 0)
        - COALESCE(SUM(amount) FILTER (WHERE kind = 'payment'), 0))::bigint AS held
FROM tax.funding_plan_set_asides
WHERE tenant_id = $1 AND plan_id = $2;

-- name: ListFundingPlanPeriods :many
-- One row per version and month: planned, set aside and the gap the month's last decision left.
SELECT version_id, period_start,
       SUM(target_increment + carried_in)::bigint AS planned,
       COALESCE(SUM(amount) FILTER (WHERE kind = 'set_aside'), 0)::bigint AS set_aside,
       COALESCE((ARRAY_AGG(shortfall ORDER BY created_at DESC, id DESC))[1], 0)::bigint AS shortfall
FROM tax.funding_plan_set_asides
WHERE tenant_id = $1 AND plan_id = $2 AND kind IN ('set_aside', 'missed_period')
GROUP BY version_id, period_start
ORDER BY period_start DESC, version_id;

-- name: SumUnpaidObligationsForOwnerYear :one
-- Instalments the owner's tax files still owe (not paid, cancelled or waived), optionally of one fiscal year
-- and only those already due on a day.
SELECT COALESCE(SUM(GREATEST((i.amount->>'amount')::bigint - COALESCE((i.paid_amount->>'amount')::bigint, 0), 0)), 0)::bigint AS unpaid
FROM tax.tax_installments i
JOIN tax.annual_dossiers d ON d.id = i.dossier_id AND d.tenant_id = i.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id')
  AND d.taxpayer_owner_id = sqlc.arg('owner_id')
  AND (sqlc.narg('fiscal_year')::int IS NULL OR fy.fiscal_year = sqlc.narg('fiscal_year')::int)
  AND i.payment_status NOT IN ('paid', 'cancelled', 'waived')
  AND (sqlc.narg('due_on')::date IS NULL OR i.due_date::date <= sqlc.narg('due_on')::date);

-- name: SumAssessedForOwnerYear :one
-- What the DGI notices of the owner's tax files of a fiscal year assess (the totals of notices not
-- cancelled, a notice recorded by its total alone included), for the files whose asset covers one of the
-- properties.
SELECT COALESCE(SUM(COALESCE((tn.amount->>'amount')::bigint, 0)), 0)::bigint AS assessed, COUNT(DISTINCT tn.id)::bigint AS notices
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.tax_notices tn ON tn.dossier_id = d.id AND tn.tenant_id = d.tenant_id AND tn.status <> 'cancelled'
WHERE d.tenant_id = sqlc.arg('tenant_id')
  AND d.taxpayer_owner_id = sqlc.arg('owner_id')
  AND fy.fiscal_year = sqlc.arg('fiscal_year')::int
  AND EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
              WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
                AND tap.property_id = ANY(sqlc.arg('property_ids')::uuid[]));

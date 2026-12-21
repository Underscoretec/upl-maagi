-- funding_plan.sql — sqlc queries for tax.funding_plans and tax.funding_plan_versions (property tax
-- redesign P0.3: the owner-approved deduction plan). Both tables are FORCE RLS on tenant_id.

-- name: CreateFundingPlan :exec
INSERT INTO tax.funding_plans (id, tenant_id, owner_id, mandate_id, currency, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetFundingPlanByID :one
SELECT * FROM tax.funding_plans WHERE id = $1 AND tenant_id = $2;

-- name: LockFundingPlan :one
SELECT id FROM tax.funding_plans WHERE id = $1 AND tenant_id = $2 FOR UPDATE;

-- name: GetFundingPlanByOwnerMandate :one
SELECT * FROM tax.funding_plans WHERE tenant_id = $1 AND owner_id = $2 AND mandate_id = $3;

-- name: CountFundingPlans :one
SELECT COUNT(*) FROM tax.funding_plans
WHERE tenant_id = $1
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid);

-- name: ListFundingPlans :many
SELECT * FROM tax.funding_plans
WHERE tenant_id = $1
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
ORDER BY created_at DESC, id
LIMIT $2 OFFSET $3;

-- name: MaxFundingPlanVersionNumber :one
SELECT COALESCE(MAX(version_number), 0)::int FROM tax.funding_plan_versions
WHERE tenant_id = $1 AND plan_id = $2;

-- name: CreateFundingPlanVersion :exec
INSERT INTO tax.funding_plan_versions (
    id, tenant_id, plan_id, version_number, status,
    frequency, amount_method, fixed_amount, percent_bps,
    covers_all_properties, property_ids, effective_from, effective_to,
    cap_per_period, cap_per_fiscal_year, reserve_ceiling,
    shortfall_rule, termination_handling, notes,
    created_by, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13,
    $14, $15, $16,
    $17, $18, $19,
    $20, $21, $22
);

-- name: UpdateFundingPlanVersion :execrows
UPDATE tax.funding_plan_versions SET
    status = $3,
    frequency = $4, amount_method = $5, fixed_amount = $6, percent_bps = $7,
    covers_all_properties = $8, property_ids = $9, effective_from = $10, effective_to = $11,
    cap_per_period = $12, cap_per_fiscal_year = $13, reserve_ceiling = $14,
    shortfall_rule = $15, termination_handling = $16, notes = $17,
    updated_at = $18,
    proposed_by = $19, proposed_at = $20,
    withdrawn_by = $21, withdrawn_at = $22,
    decided_by = $23, decided_at = $24, decided_ip = $25, decision_reason = $26,
    activated_at = $27, superseded_at = $28,
    terminated_by = $29, terminated_at = $30, termination_reason = $31
WHERE id = $1 AND tenant_id = $2 AND status = sqlc.arg(expected_status)::text;

-- name: GetFundingPlanVersion :one
SELECT * FROM tax.funding_plan_versions WHERE id = $1 AND tenant_id = $2;

-- name: ListFundingPlanVersions :many
SELECT * FROM tax.funding_plan_versions
WHERE tenant_id = $1 AND plan_id = $2
ORDER BY version_number DESC;

-- name: ListFundingPlanVersionsByPlans :many
SELECT * FROM tax.funding_plan_versions
WHERE tenant_id = $1 AND plan_id = ANY(sqlc.arg(plan_ids)::uuid[])
ORDER BY plan_id, version_number DESC;

-- name: GetActiveFundingPlanVersion :one
SELECT * FROM tax.funding_plan_versions
WHERE tenant_id = $1 AND plan_id = $2 AND status = 'active';

-- name: ListApprovedFundingPlanVersionsDue :many
-- Approved versions whose effective_from has been reached, ready to become active.
SELECT * FROM tax.funding_plan_versions
WHERE tenant_id = $1 AND status = 'approved' AND effective_from <= sqlc.arg(as_of)::date
ORDER BY plan_id, effective_from;

-- name: GetTaxMandate :one
-- The tax mandate behind a plan: an engagement of type tax. owner_currency is the owner account's currency
-- when the owner has one.
SELECT e.id, e.owner_id, e.status,
       COALESCE((SELECT oa.currency FROM financial.owner_accounts oa
                  WHERE oa.tenant_id = e.tenant_id AND oa.owner_id = e.owner_id AND oa.status <> 'closed'
                  ORDER BY oa.created_at LIMIT 1), '')::text AS owner_currency
FROM engagement.engagements e
WHERE e.id = $1 AND e.tenant_id = $2 AND e.engagement_type = 'tax';

-- Owner recovery plans: an owner who owes the agency repays over several disbursements, on
-- instalments set in an agreement and approved by the agency owner. The owner funds read model
-- (owner_funds.sql) leaves the instalments not yet due out of what the owner owes now.

-- name: CreateOwnerRecoveryPlan :one
INSERT INTO financial.owner_recovery_plans
    (tenant_id, owner_id, currency, total_amount, debt_amount, agreement_ref, notes, created_by)
VALUES (sqlc.arg(tenant_id), sqlc.arg(owner_id), sqlc.arg(currency), sqlc.arg(total_amount),
        sqlc.arg(debt_amount), sqlc.arg(agreement_ref), sqlc.arg(notes), sqlc.arg(created_by))
RETURNING id;

-- name: InsertOwnerRecoveryPlanInstalment :exec
INSERT INTO financial.owner_recovery_plan_instalments (tenant_id, plan_id, seq, due_on, amount)
VALUES (sqlc.arg(tenant_id), sqlc.arg(plan_id), sqlc.arg(seq), sqlc.arg(due_on), sqlc.arg(amount));

-- name: HasOpenOwnerRecoveryPlan :one
SELECT EXISTS (
    SELECT 1 FROM financial.owner_recovery_plans rp
    WHERE rp.tenant_id = sqlc.arg(tenant_id) AND rp.owner_id = sqlc.arg(owner_id)
      AND rp.status IN ('requested', 'approved')
      -- an approved plan whose last instalment has fallen due is over
      AND (rp.status = 'requested' OR EXISTS (
            SELECT 1 FROM financial.owner_recovery_plan_instalments i
            WHERE i.plan_id = rp.id AND i.due_on > CURRENT_DATE))
)::boolean;

-- name: LockOwnerRecoveryPlan :one
SELECT id, owner_id, status::text AS status, created_by, total_amount
FROM financial.owner_recovery_plans
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: DecideOwnerRecoveryPlan :exec
-- Approve or reject a plan waiting for approval.
UPDATE financial.owner_recovery_plans
SET status = sqlc.arg(status), decided_by = sqlc.arg(actor_id), decided_at = now(),
    decision_reason = sqlc.arg(reason), updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'requested';

-- name: CancelOwnerRecoveryPlan :exec
UPDATE financial.owner_recovery_plans
SET status = 'cancelled', cancelled_by = sqlc.arg(actor_id), cancelled_at = now(),
    decision_reason = CASE WHEN sqlc.arg(reason)::text <> '' THEN sqlc.arg(reason)::text ELSE decision_reason END,
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status IN ('requested', 'approved');

-- name: ListOwnerRecoveryPlans :many
-- Plans, newest first (where each stands is worked out from its instalments in the service).
SELECT p.id, p.owner_id,
       COALESCE(oa.owner_name, '')::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(own.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(own.salutation, '') END, '')::text AS owner_salutation,
       p.currency, p.total_amount, p.debt_amount, p.agreement_ref, p.notes,
       p.status::text AS status,
       p.created_at,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', cu.first_name, cu.last_name)), ''), '')::text AS created_by_name,
       p.decided_at,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', du.first_name, du.last_name)), ''), '')::text AS decided_by_name,
       p.decision_reason, p.cancelled_at, p.created_by
FROM financial.owner_recovery_plans p
LEFT JOIN financial.owner_accounts oa
       ON oa.owner_id = p.owner_id AND oa.tenant_id = p.tenant_id AND oa.closed_at IS NULL
LEFT JOIN owner.owners own ON own.id = p.owner_id AND own.tenant_id = p.tenant_id
LEFT JOIN identity.users cu ON cu.id = p.created_by
LEFT JOIN identity.users du ON du.id = p.decided_by
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR p.owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('id')::uuid IS NULL OR p.id = sqlc.narg('id')::uuid)
ORDER BY p.created_at DESC
LIMIT 200;

-- name: ListOwnerRecoveryPlanInstalments :many
SELECT plan_id, seq, due_on, amount
FROM financial.owner_recovery_plan_instalments
WHERE tenant_id = sqlc.arg(tenant_id) AND plan_id = ANY(sqlc.arg(plan_ids)::uuid[])
ORDER BY plan_id, seq;

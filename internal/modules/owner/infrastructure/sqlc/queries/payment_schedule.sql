-- Owner payment_schedules — static CRUD (sqlc). Dynamic List/Search stay hand-pgx.
-- owner.payment_schedules is RLS-forced; the generated querier is bound to a
-- database.RunInTenantTx / InTenantTx pgx tx (SET LOCAL ROLE + app.current_tenant).

-- name: CreatePaymentSchedule :exec
INSERT INTO owner.payment_schedules (
    id, owner_id, schedule_type, payment_day1, payment_day2, is_active, auto_generate,
    preferred_payment_method, bank_account_id, last_executed, next_execution, configuration,
    notes, tenant_id, created_at, updated_at, created_by, updated_by, minimum_amount, hold_threshold
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
);

-- name: GetPaymentScheduleByOwner :one
SELECT id, owner_id, schedule_type, payment_day1, payment_day2, is_active, auto_generate,
       preferred_payment_method, bank_account_id, last_executed, next_execution, configuration,
       notes, tenant_id, created_at, updated_at, created_by, updated_by, minimum_amount, hold_threshold
FROM owner.payment_schedules
WHERE owner_id = $1 AND tenant_id = $2 AND is_active = true;

-- name: UpdatePaymentSchedule :execrows
UPDATE owner.payment_schedules SET
    owner_id = $2, schedule_type = $3, payment_day1 = $4, payment_day2 = $5, is_active = $6,
    auto_generate = $7, preferred_payment_method = $8, bank_account_id = $9, last_executed = $10,
    next_execution = $11, configuration = $12, notes = $13, updated_at = $14, updated_by = $15,
    minimum_amount = $16, hold_threshold = $17
WHERE id = $1 AND tenant_id = $18;

-- name: ListSchedulesDueForExecution :many
SELECT id, owner_id, schedule_type, payment_day1, payment_day2, is_active, auto_generate,
       preferred_payment_method, bank_account_id, last_executed, next_execution, configuration,
       notes, tenant_id, created_at, updated_at, created_by, updated_by, minimum_amount, hold_threshold
FROM owner.payment_schedules
WHERE tenant_id = $1 AND is_active = true AND auto_generate = true AND next_execution <= $2
ORDER BY next_execution ASC;

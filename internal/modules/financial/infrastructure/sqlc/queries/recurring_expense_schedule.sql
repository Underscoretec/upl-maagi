-- Track C — Phase 1 reads: recurring_expense_schedules. SELECT * so all reads
-- share the generated FinancialRecurringExpenseSchedule model (one mapper).
-- Only the fixed-shape reads are migrated here — List() stays on GORM because it
-- builds variable WHERE clauses from RecurringExpenseScheduleFilter.

-- name: GetRecurringExpenseScheduleByID :one
-- Mirrors RecurringExpenseScheduleRepository.GetByID (id lookup). Runs under
-- RunInTenantTx, so RLS scopes the row to the caller's tenant — the query carries
-- no tenant_id predicate by design.
SELECT * FROM financial.recurring_expense_schedules
WHERE id = $1;

-- Final deferred-reads phase: List's dynamic filter set. Tenant-scoped
-- (RunInTenantTx), so no tenant_id predicate — RLS scopes it, matching the
-- narg("NULL OR =") idiom from renter_statement.sql. Five OPTIONAL predicates
-- (status, frequency, property_id, vendor_id, name ILIKE search) exactly
-- mirroring RecurringExpenseScheduleFilter; ORDER BY created_at DESC matches
-- the GORM .Order("created_at DESC") call.

-- name: ListRecurringExpenseSchedulesFiltered :many
SELECT * FROM financial.recurring_expense_schedules
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('frequency')::text IS NULL OR frequency = sqlc.narg('frequency'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('search')::text IS NULL OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%')
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRecurringExpenseSchedulesFiltered :one
SELECT count(*) AS total FROM financial.recurring_expense_schedules
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('frequency')::text IS NULL OR frequency = sqlc.narg('frequency'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('search')::text IS NULL OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%');

-- Phase B (GORM-exit) — writes. RecurringExpenseSchedule has no BeforeCreate/
-- BeforeUpdate GORM hooks. amount/tax_amount/metadata are jsonb columns mapped
-- directly to sharedDomain.Money / *sharedDomain.Money / sharedDomain.JSONMap via
-- the sqlc.yaml column overrides (see the "amount is a Money-shaped jsonb
-- column" / "tax_amount is a NULLABLE Money-shaped jsonb column" entries), so the
-- Go mapper passes schedule.Amount / schedule.TaxAmount / schedule.Metadata
-- straight through — no json.RawMessage round-trip needed, unlike
-- recurring_invoice_schedules (a different table with no such overrides).
-- version has no matching domain field (gorm:"-" on AggregateRoot) and is left
-- out of the column list, letting the table default (1) apply — matching a
-- plain db.Create(schedule).

-- name: CreateRecurringExpenseSchedule :exec
INSERT INTO financial.recurring_expense_schedules (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    name, description, category, bearer_type, bearer_id, property_id, vendor_id,
    amount, tax_amount, frequency, start_date, end_date, next_generation_date,
    last_generated_at, last_generated_expense_id, auto_approve, status,
    failure_count, last_failure_at, last_failure_reason, paused_at, paused_reason,
    generated_count, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $17, $18, $19,
    $20, $21, $22, $23,
    $24, $25, $26, $27, $28,
    $29, $30
);

-- name: UpdateRecurringExpenseSchedule :execrows
-- Mirrors RecurringExpenseScheduleRepository.Update (Model(schedule).Where("id =
-- ? AND tenant_id = ?", ...).Save(schedule)). id/tenant_id/created_at/created_by
-- are immutable and excluded from SET — same convention as UpdateDisbursement.
UPDATE financial.recurring_expense_schedules
SET
    updated_at = $3, updated_by = $4,
    name = $5, description = $6, category = $7, bearer_type = $8, bearer_id = $9,
    property_id = $10, vendor_id = $11,
    amount = $12, tax_amount = $13, frequency = $14, start_date = $15, end_date = $16,
    next_generation_date = $17,
    last_generated_at = $18, last_generated_expense_id = $19, auto_approve = $20, status = $21,
    failure_count = $22, last_failure_at = $23, last_failure_reason = $24, paused_at = $25, paused_reason = $26,
    generated_count = $27, metadata = $28
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteRecurringExpenseSchedule :exec
-- Mirrors RecurringExpenseScheduleRepository.Delete (hard delete, id+tenant_id).
DELETE FROM financial.recurring_expense_schedules WHERE id = $1 AND tenant_id = $2;

-- name: ListDueRecurringExpenseSchedules :many
-- Mirrors RecurringExpenseScheduleRepository.GetDueForGeneration: active schedules
-- whose next_generation_date has arrived, oldest-due first, capped by limit. This
-- is the cross-tenant scheduler sweep — it runs under RunInSystemTx (no tenant
-- GUC), so it carries no tenant_id predicate and returns rows across all tenants.
--
-- Routed through the financial.list_due_recurring_expense_schedules SECURITY
-- DEFINER function (see migration 20260907185609) instead of querying the table
-- directly: financial.recurring_expense_schedules has FORCE ROW LEVEL SECURITY
-- with no NULL-tenant escape, so under RunInSystemTx (no tenant GUC) a
-- NOBYPASSRLS runtime role (prod app_user) would otherwise match zero rows. The
-- function returns the identical row shape, so recurringExpenseScheduleRowToDomain
-- maps it unchanged.
SELECT * FROM financial.list_due_recurring_expense_schedules($1, $2);

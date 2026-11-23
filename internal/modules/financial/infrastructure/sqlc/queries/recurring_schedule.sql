-- Batch 0 reads: recurring_invoice_schedules (RecurringScheduleRepository).
-- RLS on the RunInTenantTx connection scopes every row to the caller's
-- tenant, so this query carries no tenant_id predicate.

-- name: GetRecurringInvoiceScheduleByID :one
-- Mirrors RecurringScheduleRepository.GetByID. The domain interface method
-- takes no tenantID parameter — the GORM path relies entirely on the
-- RLS-scoped connection from TenantContextMiddleware — so the sqlc reader
-- derives tenant scope from database.TenantFromContext(ctx) instead, same
-- source of truth.
SELECT * FROM financial.recurring_invoice_schedules
WHERE id = $1;

-- Aggregates wave: GetScheduleStats. The GORM path issues 7 independent
-- COUNT queries (5 status counts + 2 forward-looking windows using
-- time.Now()-derived cutoffs); this collapses them into one row via
-- COUNT(*) FILTER, same fixed status literals, same two Go-computed cutoff
-- params. TotalGenerated/FailedGenerations are not part of the GORM query
-- either (ScheduleStats zero-values them) — not selected here either.

-- name: RecurringScheduleStats :one
-- Mirrors GetScheduleStats: tenant_id-scoped, fixed status literals, and the
-- "due within N" windows computed in Go (week_end = now+7d, month_end =
-- now+1mo) passed in as params, exactly like the GORM path's
-- time.Now().AddDate(...) cutoffs.
SELECT
  COUNT(*) AS total_schedules,
  COUNT(*) FILTER (WHERE status = 'active')    AS active_schedules,
  COUNT(*) FILTER (WHERE status = 'paused')    AS paused_schedules,
  COUNT(*) FILTER (WHERE status = 'completed') AS completed_schedules,
  COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_schedules,
  COUNT(*) FILTER (WHERE status = 'active' AND next_generation_date <= sqlc.arg(week_end)::timestamptz)  AS upcoming_this_week,
  COUNT(*) FILTER (WHERE status = 'active' AND next_generation_date <= sqlc.arg(month_end)::timestamptz) AS upcoming_this_month
FROM financial.recurring_invoice_schedules
WHERE tenant_id = $1;

-- Final deferred-reads phase: the remaining list/paginated methods on
-- RecurringScheduleRepository. All eight are tenant-scoped (tenantID is a
-- function parameter on every one of them, per domain.RecurringInvoiceScheduleRepository)
-- — none of these are the cross-tenant scheduler sweep, so they run under plain
-- RunInTenantTx with no SECURITY DEFINER function needed. RLS on the
-- RunInTenantTx connection scopes every row to the caller's tenant, so none of
-- these carry a tenant_id predicate, matching the Batch 0 precedent above (even
-- though the GORM bodies add a redundant tenant_id filter on top). None of the
-- GORM bodies call .Order(...), so none of these do either — row order is
-- whatever Postgres returns for the given WHERE clause (undefined by GORM, so
-- there is nothing to "match" beyond leaving it unspecified here too).

-- name: ListRecurringInvoiceSchedulesByTenant :many
-- Mirrors GetByTenant's page.
SELECT * FROM financial.recurring_invoice_schedules
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRecurringInvoiceSchedulesByTenant :one
-- Mirrors GetByTenant's total.
SELECT count(*) AS total FROM financial.recurring_invoice_schedules;

-- name: ListRecurringInvoiceSchedulesByClient :many
-- Mirrors GetByClient's page.
SELECT * FROM financial.recurring_invoice_schedules
WHERE client_id = $1
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRecurringInvoiceSchedulesByClient :one
-- Mirrors GetByClient's total.
SELECT count(*) AS total FROM financial.recurring_invoice_schedules
WHERE client_id = $1;

-- name: ListRecurringInvoiceSchedulesByStatus :many
-- Mirrors GetByStatus's page.
SELECT * FROM financial.recurring_invoice_schedules
WHERE status = $1
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRecurringInvoiceSchedulesByStatus :one
-- Mirrors GetByStatus's total.
SELECT count(*) AS total FROM financial.recurring_invoice_schedules
WHERE status = $1;

-- name: ListRecurringInvoiceSchedulesByProperty :many
-- Mirrors GetByProperty (no pagination).
SELECT * FROM financial.recurring_invoice_schedules
WHERE property_id = $1;

-- name: ListActiveRecurringInvoiceSchedules :many
-- Mirrors GetActiveSchedules: fixed status='active' literal, no pagination.
SELECT * FROM financial.recurring_invoice_schedules
WHERE status = 'active';

-- name: ListRecurringInvoiceSchedulesByFrequency :many
-- Mirrors GetSchedulesByFrequency.
SELECT * FROM financial.recurring_invoice_schedules
WHERE frequency = $1;

-- name: ListActiveRecurringInvoiceSchedulesDueBy :many
-- Shared by TWO domain methods whose GORM bodies issue the identical query
-- shape (status='active' AND next_generation_date <= a Go-computed cutoff),
-- differing only in how the caller computes the cutoff:
--   - GetSchedulesDueForGeneration: cutoff = beforeTime (caller-supplied, the
--     generation service passes time.Now().UTC()).
--   - GetUpcomingGenerations: cutoff = time.Now().AddDate(0, 0, daysAhead).
-- Both are tenant-scoped (RLS via RunInTenantTx); NOT the cross-tenant
-- scheduler sweep (that's RecurringExpenseScheduleRepository.GetDueForGeneration,
-- a different repository/table with no tenantID parameter at all).
SELECT * FROM financial.recurring_invoice_schedules
WHERE status = 'active' AND next_generation_date <= sqlc.arg('cutoff')::timestamptz;

-- Phase B (GORM-exit) — writes. RecurringInvoiceSchedule has no BeforeCreate/
-- BeforeUpdate GORM hooks. items_template/metadata/payment_methods/tags are
-- json.RawMessage per the sqlc.yaml column overrides above (NOT the shared
-- JSONMap/Money overrides — this table has neither), so the Go mapper marshals
-- them explicitly (jsonRawMessageFromBytes / marshalJSONSlice, same helpers
-- invoice_pgx_writer.go uses). deleted_at and version have no matching domain
-- field (there is no gorm.DeletedAt on this struct, and Version is gorm:"-" on
-- AggregateRoot) and are left out of the column list, letting the table
-- defaults (NULL, 1) apply — matching a plain db.Create(schedule).

-- name: CreateRecurringInvoiceSchedule :exec
INSERT INTO financial.recurring_invoice_schedules (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    name, description, client_id, client_name, client_email, client_phone,
    invoice_title, invoice_description, currency,
    frequency, interval_value, start_date, end_date, next_generation_date,
    days_in_advance, due_days_offset, auto_send,
    status, max_occurrences, current_occurrence,
    property_id, contract_id, project_id,
    items_template, tax_rate, payment_terms, payment_methods,
    template, language, notes, terms,
    last_generated_at, last_invoice_id, total_generated,
    last_error, failure_count,
    tags, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15,
    $16, $17, $18, $19, $20,
    $21, $22, $23,
    $24, $25, $26,
    $27, $28, $29,
    $30, $31, $32, $33,
    $34, $35, $36, $37,
    $38, $39, $40,
    $41, $42,
    $43, $44
);

-- name: UpdateRecurringInvoiceSchedule :execrows
-- Mirrors RecurringScheduleRepository.Update (db.Save(schedule)). id/tenant_id/
-- created_at/created_by are immutable and excluded from SET — same convention
-- as UpdateDisbursement.
UPDATE financial.recurring_invoice_schedules
SET
    updated_at = $3, updated_by = $4,
    name = $5, description = $6, client_id = $7, client_name = $8, client_email = $9, client_phone = $10,
    invoice_title = $11, invoice_description = $12, currency = $13,
    frequency = $14, interval_value = $15, start_date = $16, end_date = $17, next_generation_date = $18,
    days_in_advance = $19, due_days_offset = $20, auto_send = $21,
    status = $22, max_occurrences = $23, current_occurrence = $24,
    property_id = $25, contract_id = $26, project_id = $27,
    items_template = $28, tax_rate = $29, payment_terms = $30, payment_methods = $31,
    template = $32, language = $33, notes = $34, terms = $35,
    last_generated_at = $36, last_invoice_id = $37, total_generated = $38,
    last_error = $39, failure_count = $40,
    tags = $41, metadata = $42
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteRecurringInvoiceSchedule :exec
-- Mirrors RecurringScheduleRepository.Delete (hard delete). The GORM call
-- (db.Delete(&domain.RecurringInvoiceSchedule{}, "id = ?", id)) carries no
-- tenant_id predicate (RLS-only isolation); this query adds one defensively,
-- matching every other Phase B leaf writer's belt-and-braces posture.
DELETE FROM financial.recurring_invoice_schedules WHERE id = $1 AND tenant_id = $2;

-- Bulk operations. The GORM bodies (BulkUpdateStatus, called by BulkPause/
-- BulkResume with a fixed status) carry NO tenant_id predicate at all
-- (`Where("id IN (?)", scheduleIDs)`) — RLS-only isolation, same posture kept
-- here. sqlc.slice expands scheduleIDs as `= ANY($1::uuid[])`-equivalent.

-- name: BulkUpdateRecurringInvoiceScheduleStatus :exec
UPDATE financial.recurring_invoice_schedules
SET status = sqlc.arg('status')
WHERE id = ANY(sqlc.arg('ids')::uuid[]);

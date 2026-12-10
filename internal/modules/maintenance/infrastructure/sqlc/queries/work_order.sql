-- maintenance.work_orders — FORCE row-level security. Every query is bound to a
-- tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
-- scopes every row exactly like the retired raw-pgx path. Mirrors
-- domain.WorkOrderRepository. work_order_number has a GLOBAL unique index
-- (cross-tenant). estimated_cost/actual_cost are Money-as-jsonb; the embedded
-- RecurrencePattern is stored as flat columns (frequency, "interval",
-- day_of_week, day_of_month, month_of_year, end_date, max_occurrences).

-- name: CreateWorkOrder :exec
INSERT INTO maintenance.work_orders (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    work_order_number, maintenance_request_id, property_id,
    title, description, category, priority, status, type,
    contractor_id, assigned_at, assigned_by,
    scheduled_start_date, scheduled_end_date, actual_start_date, actual_end_date,
    estimated_cost, actual_cost,
    budget_approved, approved_by, approved_at,
    location, access_instructions, contact_person, contact_phone,
    work_performed, materials_used, completion_notes,
    quality_rating, quality_notes, follow_up_required, follow_up_date, follow_up_notes,
    warranty_period, warranty_expiry, warranty_notes,
    before_images, after_images, documents,
    is_recurring, next_scheduled_date, parent_work_order_id,
    frequency, "interval", day_of_week, day_of_month, month_of_year, end_date, max_occurrences
) VALUES (
    $1,$2,$3,$4,$5,$6,
    $7,$8,$9,
    $10,$11,$12,$13,$14,$15,
    $16,$17,$18,
    $19,$20,$21,$22,
    $23,$24,
    $25,$26,$27,
    $28,$29,$30,$31,
    $32,$33,$34,
    $35,$36,$37,$38,$39,
    $40,$41,$42,
    $43,$44,$45,
    $46,$47,$48,
    $49,$50,$51,$52,$53,$54,$55
);

-- name: UpdateWorkOrder :execrows
UPDATE maintenance.work_orders SET
    updated_at = $2,
    updated_by = $3,
    work_order_number = $4,
    maintenance_request_id = $5,
    property_id = $6,
    title = $7,
    description = $8,
    category = $9,
    priority = $10,
    status = $11,
    type = $12,
    contractor_id = $13,
    assigned_at = $14,
    assigned_by = $15,
    scheduled_start_date = $16,
    scheduled_end_date = $17,
    actual_start_date = $18,
    actual_end_date = $19,
    estimated_cost = $20,
    actual_cost = $21,
    budget_approved = $22,
    approved_by = $23,
    approved_at = $24,
    location = $25,
    access_instructions = $26,
    contact_person = $27,
    contact_phone = $28,
    work_performed = $29,
    materials_used = $30,
    completion_notes = $31,
    quality_rating = $32,
    quality_notes = $33,
    follow_up_required = $34,
    follow_up_date = $35,
    follow_up_notes = $36,
    warranty_period = $37,
    warranty_expiry = $38,
    warranty_notes = $39,
    before_images = $40,
    after_images = $41,
    documents = $42,
    is_recurring = $43,
    next_scheduled_date = $44,
    parent_work_order_id = $45,
    frequency = $46,
    "interval" = $47,
    day_of_week = $48,
    day_of_month = $49,
    month_of_year = $50,
    end_date = $51,
    max_occurrences = $52
WHERE id = $1;

-- name: DeleteWorkOrder :execrows
DELETE FROM maintenance.work_orders WHERE id = $1;

-- name: GetWorkOrderByID :one
SELECT * FROM maintenance.work_orders WHERE id = $1 LIMIT 1;

-- name: GetWorkOrderByIDWithTenant :one
SELECT * FROM maintenance.work_orders WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetWorkOrderByMaintenanceRequest :one
SELECT * FROM maintenance.work_orders
WHERE maintenance_request_id = $1 AND tenant_id = $2 LIMIT 1;

-- name: FindWorkOrdersByProperty :many
SELECT * FROM maintenance.work_orders
WHERE property_id = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersByContractor :many
SELECT * FROM maintenance.work_orders
WHERE contractor_id = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersByStatus :many
SELECT * FROM maintenance.work_orders
WHERE status = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersByType :many
SELECT * FROM maintenance.work_orders
WHERE type = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersByCategory :many
SELECT * FROM maintenance.work_orders
WHERE category = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersByPriority :many
SELECT * FROM maintenance.work_orders
WHERE priority = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindOverdueWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE scheduled_end_date IS NOT NULL AND scheduled_end_date < now()
  AND status NOT IN ('completed','cancelled') AND tenant_id = $1
ORDER BY scheduled_end_date ASC;

-- name: FindWorkOrdersScheduledForRange :many
SELECT * FROM maintenance.work_orders
WHERE ((scheduled_start_date BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date'))
    OR (scheduled_end_date BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date')))
  AND tenant_id = sqlc.arg('tenant_id')
ORDER BY scheduled_start_date ASC;

-- name: FindUnscheduledWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE scheduled_start_date IS NULL AND status IN ('pending','assigned') AND tenant_id = $1
ORDER BY created_at DESC;

-- name: FindWorkOrdersByDateRange :many
SELECT * FROM maintenance.work_orders
WHERE created_at BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC;

-- name: FindRecurringWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE is_recurring = true AND tenant_id = $1 ORDER BY created_at DESC;

-- name: FindWorkOrdersByParent :many
SELECT * FROM maintenance.work_orders
WHERE parent_work_order_id = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindWorkOrdersDueForRecurrence :many
SELECT * FROM maintenance.work_orders
WHERE is_recurring = true AND next_scheduled_date IS NOT NULL AND next_scheduled_date <= now()
  AND tenant_id = $1
ORDER BY next_scheduled_date ASC;

-- name: FindWorkOrdersCompletedInRange :many
SELECT * FROM maintenance.work_orders
WHERE actual_end_date BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date')
  AND status = 'completed' AND tenant_id = sqlc.arg('tenant_id')
ORDER BY actual_end_date DESC;

-- name: FindWorkOrdersRequiringQualityReview :many
SELECT * FROM maintenance.work_orders
WHERE status = 'completed' AND quality_rating IS NULL AND tenant_id = $1
ORDER BY actual_end_date DESC;

-- name: FindWorkOrdersByQualityRating :many
SELECT * FROM maintenance.work_orders
WHERE quality_rating BETWEEN sqlc.arg('min_rating') AND sqlc.arg('max_rating') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY quality_rating DESC;

-- name: FindWorkOrdersRequiringFollowUp :many
SELECT * FROM maintenance.work_orders
WHERE follow_up_required = true AND follow_up_date IS NOT NULL AND tenant_id = $1
ORDER BY follow_up_date ASC;

-- name: FindWorkOrdersRequiringBudgetApproval :many
SELECT * FROM maintenance.work_orders
WHERE budget_approved = false AND tenant_id = $1 ORDER BY created_at DESC;

-- name: FindWorkOrdersBudgetApproved :many
SELECT * FROM maintenance.work_orders
WHERE budget_approved = true AND tenant_id = $1 ORDER BY created_at DESC;

-- name: FindWorkOrdersByCostRange :many
SELECT * FROM maintenance.work_orders
WHERE (estimated_cost->>'amount')::numeric BETWEEN sqlc.arg('min_cost')::bigint AND sqlc.arg('max_cost')::bigint
  AND estimated_cost->>'currency' = sqlc.arg('currency')::text
  AND tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC;

-- name: FindWarrantyWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE warranty_period IS NOT NULL AND warranty_period > 0 AND tenant_id = $1
ORDER BY created_at DESC;

-- name: FindWorkOrdersExpiringWarranties :many
SELECT * FROM maintenance.work_orders
WHERE warranty_expiry IS NOT NULL AND warranty_expiry <= sqlc.arg('cutoff') AND warranty_expiry > now()
  AND tenant_id = sqlc.arg('tenant_id')
ORDER BY warranty_expiry ASC;

-- name: ListWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY created_at DESC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');

-- name: CountWorkOrders :one
SELECT count(*) FROM maintenance.work_orders WHERE tenant_id = $1;

-- name: CountWorkOrdersByStatus :one
SELECT count(*) FROM maintenance.work_orders WHERE status = $1 AND tenant_id = $2;

-- name: CountWorkOrdersByContractor :one
SELECT count(*) FROM maintenance.work_orders WHERE contractor_id = $1 AND tenant_id = $2;

-- name: CountWorkOrdersByCategory :one
SELECT count(*) FROM maintenance.work_orders WHERE category = $1 AND tenant_id = $2;

-- name: SearchWorkOrders :many
SELECT * FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('maintenance_request_id')::uuid IS NULL OR maintenance_request_id = sqlc.narg('maintenance_request_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('contractor_id')::uuid IS NULL OR contractor_id = sqlc.narg('contractor_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type'))
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('scheduled_start_after')::timestamptz IS NULL OR scheduled_start_date >= sqlc.narg('scheduled_start_after'))
  AND (sqlc.narg('scheduled_start_before')::timestamptz IS NULL OR scheduled_start_date <= sqlc.narg('scheduled_start_before'))
  AND (sqlc.narg('scheduled_end_after')::timestamptz IS NULL OR scheduled_end_date >= sqlc.narg('scheduled_end_after'))
  AND (sqlc.narg('scheduled_end_before')::timestamptz IS NULL OR scheduled_end_date <= sqlc.narg('scheduled_end_before'))
  AND (sqlc.narg('completed_after')::timestamptz IS NULL OR actual_end_date >= sqlc.narg('completed_after'))
  AND (sqlc.narg('completed_before')::timestamptz IS NULL OR actual_end_date <= sqlc.narg('completed_before'))
  AND (sqlc.narg('min_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric >= sqlc.narg('min_est')::bigint)
  AND (sqlc.narg('max_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric <= sqlc.narg('max_est')::bigint)
  AND (sqlc.narg('min_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric >= sqlc.narg('min_act')::bigint)
  AND (sqlc.narg('max_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric <= sqlc.narg('max_act')::bigint)
  AND (sqlc.narg('currency')::text IS NULL OR estimated_cost->>'currency' = sqlc.narg('currency') OR actual_cost->>'currency' = sqlc.narg('currency'))
  AND (sqlc.narg('overdue')::boolean IS NOT TRUE OR (scheduled_end_date IS NOT NULL AND scheduled_end_date < now() AND status NOT IN ('completed','cancelled')))
  AND (sqlc.narg('unscheduled')::boolean IS NOT TRUE OR (scheduled_start_date IS NULL AND status IN ('pending','assigned')))
  AND (sqlc.narg('req_approval')::boolean IS NOT TRUE OR budget_approved = false)
  AND (sqlc.narg('budget_approved')::boolean IS NULL OR budget_approved = sqlc.narg('budget_approved'))
  AND (sqlc.narg('is_recurring')::boolean IS NULL OR is_recurring = sqlc.narg('is_recurring'))
  AND (sqlc.narg('req_follow_up')::boolean IS NOT TRUE OR follow_up_required = true)
  AND (sqlc.narg('req_quality_review')::boolean IS NOT TRUE OR (status = 'completed' AND quality_rating IS NULL))
  AND (sqlc.narg('min_quality')::int IS NULL OR quality_rating >= sqlc.narg('min_quality'))
  AND (sqlc.narg('max_quality')::int IS NULL OR quality_rating <= sqlc.narg('max_quality'))
  AND (sqlc.narg('with_warranty')::boolean IS NULL
       OR (sqlc.narg('with_warranty') = true AND warranty_period IS NOT NULL AND warranty_period > 0)
       OR (sqlc.narg('with_warranty') = false AND (warranty_period IS NULL OR warranty_period = 0)))
  AND (sqlc.narg('warranty_cutoff')::timestamptz IS NULL OR (warranty_expiry IS NOT NULL AND warranty_expiry <= sqlc.narg('warranty_cutoff') AND warranty_expiry > now()))
  AND (sqlc.narg('search')::text IS NULL OR (app.search_key(title) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(work_order_number) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'))
ORDER BY
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text <> 'desc' THEN created_at END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text = 'desc' THEN created_at END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'scheduled_start_date' AND sqlc.narg('sort_dir')::text <> 'desc' THEN scheduled_start_date END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'scheduled_start_date' AND sqlc.narg('sort_dir')::text = 'desc' THEN scheduled_start_date END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'priority' AND sqlc.narg('sort_dir')::text <> 'desc' THEN priority END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'priority' AND sqlc.narg('sort_dir')::text = 'desc' THEN priority END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'status' AND sqlc.narg('sort_dir')::text <> 'desc' THEN status END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'status' AND sqlc.narg('sort_dir')::text = 'desc' THEN status END DESC NULLS LAST,
  created_at DESC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');

-- maintenance.maintenance_requests — FORCE row-level security. Every query is
-- bound to a tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id),
-- so RLS scopes every row exactly like the retired raw-pgx path. Mirrors
-- domain.MaintenanceRequestRepository. The domain aggregate maps to the UNPREFIXED
-- columns; the parallel contact_info_*/initial_assessment_*/recurrence_pattern_*/
-- warranty_details_* columns are NOT touched. estimated_cost/actual_cost are
-- Money-as-jsonb; embedded VOs (ContactInfo flat, PreferredTimeSlot,
-- InitialAssessment, RecurrencePattern, WarrantyDetails) are flat columns.

-- name: CreateMaintenanceRequest :exec
INSERT INTO maintenance.maintenance_requests (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    property_id, unit_id, requestor_id, requestor_type, location_type, cost_allocation,
    title, description, category, priority, status, previous_status,
    location_details, access_instructions,
    name, email, phone, alternate_phone, preferred_contact, available_from, available_to,
    requested_at, preferred_date, start_time, end_time, urgent_by,
    assessed_by, assessed_at, severity, urgency_level, estimated_duration, required_skills, safety_considerations, notes,
    estimated_cost, approval_required, approved_by, approved_at, rejection_reason,
    assigned_to, assigned_at, assigned_by,
    work_order_id, work_order_created_at,
    completed_at, completion_notes, actual_cost,
    satisfaction_rating, customer_feedback, feedback_date,
    before_images, after_images, document_urls, communication_log,
    is_recurring, frequency, "interval", day_of_week, day_of_month, month_of_year, end_date, max_occurrences, parent_request_id,
    is_warranty_claim, original_work_order_id,
    original_work_date, warranty_period, warranty_expiry, contractor_id, warranty_type, claim_reason, is_valid_claim, claim_reviewed_by, claim_reviewed_at, claim_notes
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('created_at'), sqlc.arg('updated_at'), sqlc.arg('created_by'), sqlc.arg('updated_by'),
    sqlc.arg('property_id'), sqlc.arg('unit_id'), sqlc.arg('requestor_id'), sqlc.arg('requestor_type'), sqlc.arg('location_type'), sqlc.arg('cost_allocation'),
    sqlc.arg('title'), sqlc.arg('description'), sqlc.arg('category'), sqlc.arg('priority'), sqlc.arg('status'), sqlc.arg('previous_status'),
    sqlc.arg('location_details'), sqlc.arg('access_instructions'),
    sqlc.arg('name'), sqlc.arg('email'), sqlc.arg('phone'), sqlc.arg('alternate_phone'), sqlc.arg('preferred_contact'), sqlc.arg('available_from'), sqlc.arg('available_to'),
    sqlc.arg('requested_at'), sqlc.arg('preferred_date'), sqlc.arg('start_time'), sqlc.arg('end_time'), sqlc.arg('urgent_by'),
    sqlc.arg('assessed_by'), sqlc.arg('assessed_at'), sqlc.arg('severity'), sqlc.arg('urgency_level'), sqlc.arg('estimated_duration'), sqlc.arg('required_skills'), sqlc.arg('safety_considerations'), sqlc.arg('notes'),
    sqlc.arg('estimated_cost'), sqlc.arg('approval_required'), sqlc.arg('approved_by'), sqlc.arg('approved_at'), sqlc.arg('rejection_reason'),
    sqlc.arg('assigned_to'), sqlc.arg('assigned_at'), sqlc.arg('assigned_by'),
    sqlc.arg('work_order_id'), sqlc.arg('work_order_created_at'),
    sqlc.arg('completed_at'), sqlc.arg('completion_notes'), sqlc.arg('actual_cost'),
    sqlc.arg('satisfaction_rating'), sqlc.arg('customer_feedback'), sqlc.arg('feedback_date'),
    sqlc.arg('before_images'), sqlc.arg('after_images'), sqlc.arg('document_urls'), sqlc.arg('communication_log'),
    sqlc.arg('is_recurring'), sqlc.arg('frequency'), sqlc.arg('interval'), sqlc.arg('day_of_week'), sqlc.arg('day_of_month'), sqlc.arg('month_of_year'), sqlc.arg('end_date'), sqlc.arg('max_occurrences'), sqlc.arg('parent_request_id'),
    sqlc.arg('is_warranty_claim'), sqlc.arg('original_work_order_id'),
    sqlc.arg('original_work_date'), sqlc.arg('warranty_period'), sqlc.arg('warranty_expiry'), sqlc.arg('contractor_id'), sqlc.arg('warranty_type'), sqlc.arg('claim_reason'), sqlc.arg('is_valid_claim'), sqlc.arg('claim_reviewed_by'), sqlc.arg('claim_reviewed_at'), sqlc.arg('claim_notes')
);

-- name: UpdateMaintenanceRequest :execrows
UPDATE maintenance.maintenance_requests SET
    updated_at = sqlc.arg('updated_at'),
    updated_by = sqlc.arg('updated_by'),
    property_id = sqlc.arg('property_id'),
    unit_id = sqlc.arg('unit_id'),
    requestor_id = sqlc.arg('requestor_id'),
    requestor_type = sqlc.arg('requestor_type'),
    location_type = sqlc.arg('location_type'),
    cost_allocation = sqlc.arg('cost_allocation'),
    title = sqlc.arg('title'),
    description = sqlc.arg('description'),
    category = sqlc.arg('category'),
    priority = sqlc.arg('priority'),
    status = sqlc.arg('status'),
    previous_status = sqlc.arg('previous_status'),
    location_details = sqlc.arg('location_details'),
    access_instructions = sqlc.arg('access_instructions'),
    name = sqlc.arg('name'),
    email = sqlc.arg('email'),
    phone = sqlc.arg('phone'),
    alternate_phone = sqlc.arg('alternate_phone'),
    preferred_contact = sqlc.arg('preferred_contact'),
    available_from = sqlc.arg('available_from'),
    available_to = sqlc.arg('available_to'),
    requested_at = sqlc.arg('requested_at'),
    preferred_date = sqlc.arg('preferred_date'),
    start_time = sqlc.arg('start_time'),
    end_time = sqlc.arg('end_time'),
    urgent_by = sqlc.arg('urgent_by'),
    assessed_by = sqlc.arg('assessed_by'),
    assessed_at = sqlc.arg('assessed_at'),
    severity = sqlc.arg('severity'),
    urgency_level = sqlc.arg('urgency_level'),
    estimated_duration = sqlc.arg('estimated_duration'),
    required_skills = sqlc.arg('required_skills'),
    safety_considerations = sqlc.arg('safety_considerations'),
    notes = sqlc.arg('notes'),
    estimated_cost = sqlc.arg('estimated_cost'),
    approval_required = sqlc.arg('approval_required'),
    approved_by = sqlc.arg('approved_by'),
    approved_at = sqlc.arg('approved_at'),
    rejection_reason = sqlc.arg('rejection_reason'),
    assigned_to = sqlc.arg('assigned_to'),
    assigned_at = sqlc.arg('assigned_at'),
    assigned_by = sqlc.arg('assigned_by'),
    work_order_id = sqlc.arg('work_order_id'),
    work_order_created_at = sqlc.arg('work_order_created_at'),
    completed_at = sqlc.arg('completed_at'),
    completion_notes = sqlc.arg('completion_notes'),
    actual_cost = sqlc.arg('actual_cost'),
    satisfaction_rating = sqlc.arg('satisfaction_rating'),
    customer_feedback = sqlc.arg('customer_feedback'),
    feedback_date = sqlc.arg('feedback_date'),
    before_images = sqlc.arg('before_images'),
    after_images = sqlc.arg('after_images'),
    document_urls = sqlc.arg('document_urls'),
    communication_log = sqlc.arg('communication_log'),
    is_recurring = sqlc.arg('is_recurring'),
    frequency = sqlc.arg('frequency'),
    "interval" = sqlc.arg('interval'),
    day_of_week = sqlc.arg('day_of_week'),
    day_of_month = sqlc.arg('day_of_month'),
    month_of_year = sqlc.arg('month_of_year'),
    end_date = sqlc.arg('end_date'),
    max_occurrences = sqlc.arg('max_occurrences'),
    parent_request_id = sqlc.arg('parent_request_id'),
    is_warranty_claim = sqlc.arg('is_warranty_claim'),
    original_work_order_id = sqlc.arg('original_work_order_id'),
    original_work_date = sqlc.arg('original_work_date'),
    warranty_period = sqlc.arg('warranty_period'),
    warranty_expiry = sqlc.arg('warranty_expiry'),
    contractor_id = sqlc.arg('contractor_id'),
    warranty_type = sqlc.arg('warranty_type'),
    claim_reason = sqlc.arg('claim_reason'),
    is_valid_claim = sqlc.arg('is_valid_claim'),
    claim_reviewed_by = sqlc.arg('claim_reviewed_by'),
    claim_reviewed_at = sqlc.arg('claim_reviewed_at'),
    claim_notes = sqlc.arg('claim_notes')
WHERE id = sqlc.arg('id');

-- name: DeleteMaintenanceRequest :execrows
DELETE FROM maintenance.maintenance_requests WHERE id = $1;

-- name: GetMaintenanceRequestByID :one
SELECT * FROM maintenance.maintenance_requests WHERE id = $1 LIMIT 1;

-- name: GetMaintenanceRequestByIDWithTenant :one
SELECT * FROM maintenance.maintenance_requests WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: FindMaintenanceRequestsByProperty :many
SELECT * FROM maintenance.maintenance_requests
WHERE property_id = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByRequestor :many
SELECT * FROM maintenance.maintenance_requests
WHERE requestor_id = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByStatus :many
SELECT * FROM maintenance.maintenance_requests
WHERE status = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByCategory :many
SELECT * FROM maintenance.maintenance_requests
WHERE category = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByPriority :many
SELECT * FROM maintenance.maintenance_requests
WHERE priority = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByAssignee :many
SELECT * FROM maintenance.maintenance_requests
WHERE assigned_to = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindPendingMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE status IN ('submitted','reviewing','assessing') AND tenant_id = $1
ORDER BY requested_at DESC;

-- name: FindEmergencyMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE priority = 'emergency' AND tenant_id = $1 ORDER BY requested_at DESC;

-- name: FindOverdueMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE tenant_id = $1
  AND status NOT IN ('completed','cancelled') AND (
    (urgent_by IS NOT NULL AND urgent_by < now()) OR
    (priority = 'emergency' AND requested_at < now() - interval '4 hours') OR
    (priority = 'urgent' AND requested_at < now() - interval '24 hours') OR
    (priority = 'high' AND requested_at < now() - interval '72 hours') OR
    (priority = 'medium' AND requested_at < now() - interval '7 days') OR
    (priority = 'low' AND requested_at < now() - interval '30 days')
  )
ORDER BY requested_at ASC;

-- name: FindMaintenanceRequestsRequiringApproval :many
SELECT * FROM maintenance.maintenance_requests
WHERE approval_required = true AND approved_by IS NULL AND tenant_id = $1
ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByDateRange :many
SELECT * FROM maintenance.maintenance_requests
WHERE requested_at BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsCompletedInRange :many
SELECT * FROM maintenance.maintenance_requests
WHERE completed_at BETWEEN sqlc.arg('start_date') AND sqlc.arg('end_date') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY completed_at DESC;

-- name: FindWarrantyClaimMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE is_warranty_claim = true AND tenant_id = $1 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByOriginalWorkOrder :many
SELECT * FROM maintenance.maintenance_requests
WHERE original_work_order_id = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindRecurringMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE is_recurring = true AND tenant_id = $1 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsByParent :many
SELECT * FROM maintenance.maintenance_requests
WHERE parent_request_id = $1 AND tenant_id = $2 ORDER BY requested_at DESC;

-- name: FindMaintenanceRequestsNeedingFeedback :many
SELECT * FROM maintenance.maintenance_requests
WHERE status = 'completed' AND satisfaction_rating IS NULL AND tenant_id = $1
ORDER BY completed_at DESC;

-- name: FindMaintenanceRequestsByRatingRange :many
SELECT * FROM maintenance.maintenance_requests
WHERE satisfaction_rating BETWEEN sqlc.arg('min_rating') AND sqlc.arg('max_rating') AND tenant_id = sqlc.arg('tenant_id')
ORDER BY satisfaction_rating DESC;

-- name: ListMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY requested_at DESC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');

-- name: CountMaintenanceRequests :one
SELECT count(*) FROM maintenance.maintenance_requests WHERE tenant_id = $1;

-- name: CountMaintenanceRequestsByStatus :one
SELECT count(*) FROM maintenance.maintenance_requests WHERE status = $1 AND tenant_id = $2;

-- name: CountMaintenanceRequestsByCategory :one
SELECT count(*) FROM maintenance.maintenance_requests WHERE category = $1 AND tenant_id = $2;

-- name: GetPropertyNames :many
SELECT id, title FROM property.properties WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: GetUnitNumbers :many
SELECT id, unit_number FROM property.units WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: SearchMaintenanceRequests :many
SELECT * FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('unit_id')::uuid IS NULL OR unit_id = sqlc.narg('unit_id'))
  AND (sqlc.narg('requestor_id')::uuid IS NULL OR requestor_id = sqlc.narg('requestor_id'))
  AND (sqlc.narg('requestor_type')::text IS NULL OR requestor_type = sqlc.narg('requestor_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')))
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('assigned_to')::uuid IS NULL OR assigned_to = sqlc.narg('assigned_to'))
  AND (sqlc.narg('requested_after')::timestamptz IS NULL OR requested_at >= sqlc.narg('requested_after'))
  AND (sqlc.narg('requested_before')::timestamptz IS NULL OR requested_at <= sqlc.narg('requested_before'))
  AND (sqlc.narg('completed_after')::timestamptz IS NULL OR completed_at >= sqlc.narg('completed_after'))
  AND (sqlc.narg('completed_before')::timestamptz IS NULL OR completed_at <= sqlc.narg('completed_before'))
  AND (sqlc.narg('min_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric >= sqlc.narg('min_est')::bigint)
  AND (sqlc.narg('max_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric <= sqlc.narg('max_est')::bigint)
  AND (sqlc.narg('min_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric >= sqlc.narg('min_act')::bigint)
  AND (sqlc.narg('max_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric <= sqlc.narg('max_act')::bigint)
  AND (sqlc.narg('currency')::text IS NULL OR estimated_cost->>'currency' = sqlc.narg('currency') OR actual_cost->>'currency' = sqlc.narg('currency'))
  AND (sqlc.narg('emergency_only')::boolean IS NOT TRUE OR priority = 'emergency')
  AND (sqlc.narg('overdue_only')::boolean IS NOT TRUE OR (
        status NOT IN ('completed','cancelled') AND (
          (urgent_by IS NOT NULL AND urgent_by < now()) OR
          (priority = 'emergency' AND requested_at < now() - interval '4 hours') OR
          (priority = 'urgent' AND requested_at < now() - interval '24 hours') OR
          (priority = 'high' AND requested_at < now() - interval '72 hours') OR
          (priority = 'medium' AND requested_at < now() - interval '7 days') OR
          (priority = 'low' AND requested_at < now() - interval '30 days')
        )))
  AND (sqlc.narg('requiring_approval')::boolean IS NOT TRUE OR (approval_required = true AND approved_by IS NULL))
  AND (sqlc.narg('is_recurring')::boolean IS NULL OR is_recurring = sqlc.narg('is_recurring'))
  AND (sqlc.narg('is_warranty_claim')::boolean IS NULL OR is_warranty_claim = sqlc.narg('is_warranty_claim'))
  AND (sqlc.narg('needing_feedback')::boolean IS NOT TRUE OR (status = 'completed' AND satisfaction_rating IS NULL))
  AND (sqlc.narg('min_satisfaction')::int IS NULL OR satisfaction_rating >= sqlc.narg('min_satisfaction'))
  AND (sqlc.narg('max_satisfaction')::int IS NULL OR satisfaction_rating <= sqlc.narg('max_satisfaction'))
  AND (sqlc.narg('search')::text IS NULL OR (app.search_key(title) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'))
  AND (sqlc.narg('scope_requestor_ids')::uuid[] IS NULL OR requestor_id = ANY(sqlc.narg('scope_requestor_ids')::uuid[]) OR unit_id = ANY(sqlc.narg('scope_unit_ids')::uuid[]))
ORDER BY
  CASE WHEN sqlc.narg('sort_by')::text = 'requested_at' AND sqlc.narg('sort_dir')::text <> 'desc' THEN requested_at END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'requested_at' AND sqlc.narg('sort_dir')::text = 'desc' THEN requested_at END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'priority' AND sqlc.narg('sort_dir')::text <> 'desc' THEN priority END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'priority' AND sqlc.narg('sort_dir')::text = 'desc' THEN priority END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'status' AND sqlc.narg('sort_dir')::text <> 'desc' THEN status END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'status' AND sqlc.narg('sort_dir')::text = 'desc' THEN status END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'completed_at' AND sqlc.narg('sort_dir')::text <> 'desc' THEN completed_at END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'completed_at' AND sqlc.narg('sort_dir')::text = 'desc' THEN completed_at END DESC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text <> 'desc' THEN created_at END ASC NULLS LAST,
  CASE WHEN sqlc.narg('sort_by')::text = 'created_at' AND sqlc.narg('sort_dir')::text = 'desc' THEN created_at END DESC NULLS LAST,
  requested_at DESC
LIMIT sqlc.narg('lim') OFFSET sqlc.narg('off');

-- name: CountSearchMaintenanceRequests :one
SELECT count(*) FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('unit_id')::uuid IS NULL OR unit_id = sqlc.narg('unit_id'))
  AND (sqlc.narg('requestor_id')::uuid IS NULL OR requestor_id = sqlc.narg('requestor_id'))
  AND (sqlc.narg('requestor_type')::text IS NULL OR requestor_type = sqlc.narg('requestor_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')))
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('assigned_to')::uuid IS NULL OR assigned_to = sqlc.narg('assigned_to'))
  AND (sqlc.narg('requested_after')::timestamptz IS NULL OR requested_at >= sqlc.narg('requested_after'))
  AND (sqlc.narg('requested_before')::timestamptz IS NULL OR requested_at <= sqlc.narg('requested_before'))
  AND (sqlc.narg('completed_after')::timestamptz IS NULL OR completed_at >= sqlc.narg('completed_after'))
  AND (sqlc.narg('completed_before')::timestamptz IS NULL OR completed_at <= sqlc.narg('completed_before'))
  AND (sqlc.narg('min_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric >= sqlc.narg('min_est')::bigint)
  AND (sqlc.narg('max_est')::bigint IS NULL OR (estimated_cost->>'amount')::numeric <= sqlc.narg('max_est')::bigint)
  AND (sqlc.narg('min_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric >= sqlc.narg('min_act')::bigint)
  AND (sqlc.narg('max_act')::bigint IS NULL OR (actual_cost->>'amount')::numeric <= sqlc.narg('max_act')::bigint)
  AND (sqlc.narg('currency')::text IS NULL OR estimated_cost->>'currency' = sqlc.narg('currency') OR actual_cost->>'currency' = sqlc.narg('currency'))
  AND (sqlc.narg('emergency_only')::boolean IS NOT TRUE OR priority = 'emergency')
  AND (sqlc.narg('overdue_only')::boolean IS NOT TRUE OR (
        status NOT IN ('completed','cancelled') AND (
          (urgent_by IS NOT NULL AND urgent_by < now()) OR
          (priority = 'emergency' AND requested_at < now() - interval '4 hours') OR
          (priority = 'urgent' AND requested_at < now() - interval '24 hours') OR
          (priority = 'high' AND requested_at < now() - interval '72 hours') OR
          (priority = 'medium' AND requested_at < now() - interval '7 days') OR
          (priority = 'low' AND requested_at < now() - interval '30 days')
        )))
  AND (sqlc.narg('requiring_approval')::boolean IS NOT TRUE OR (approval_required = true AND approved_by IS NULL))
  AND (sqlc.narg('is_recurring')::boolean IS NULL OR is_recurring = sqlc.narg('is_recurring'))
  AND (sqlc.narg('is_warranty_claim')::boolean IS NULL OR is_warranty_claim = sqlc.narg('is_warranty_claim'))
  AND (sqlc.narg('needing_feedback')::boolean IS NOT TRUE OR (status = 'completed' AND satisfaction_rating IS NULL))
  AND (sqlc.narg('min_satisfaction')::int IS NULL OR satisfaction_rating >= sqlc.narg('min_satisfaction'))
  AND (sqlc.narg('max_satisfaction')::int IS NULL OR satisfaction_rating <= sqlc.narg('max_satisfaction'))
  AND (sqlc.narg('search')::text IS NULL OR (app.search_key(title) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'))
  AND (sqlc.narg('scope_requestor_ids')::uuid[] IS NULL OR requestor_id = ANY(sqlc.narg('scope_requestor_ids')::uuid[]) OR unit_id = ANY(sqlc.narg('scope_unit_ids')::uuid[]));

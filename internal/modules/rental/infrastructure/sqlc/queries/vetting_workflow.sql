-- rental.vetting_workflows — prospect vetting workflow. FORCE RLS; bound via
-- rentalsqlc.NewQuerier to a RunInTenantTx tx. jsonb columns → json.RawMessage.
-- The domain maps a subset of the columns; legacy columns (background_check_*,
-- employment/reference/credit_check_*, decision_*, external_provider/_reference_id,
-- reviewer_id, income_*, estimated_completion) are never written by the domain and
-- keep their DB defaults; version is gorm:"-".

-- name: CreateVettingWorkflow :exec
INSERT INTO rental.vetting_workflows (
    id, tenant_id, prospect_id, workflow_name, workflow_type, vetting_rules,
    auto_approve, requires_manual_review, status, started_at, completed_at,
    estimated_duration, actual_duration, verification_steps, completed_steps,
    total_steps, overall_score, score_breakdown, pass_threshold, results,
    failure_reasons, warnings, critical_issues, external_providers, api_calls_log,
    manual_review_required, reviewed_at, reviewed_by, review_notes, review_decision,
    retry_count, max_retries, last_error, error_details, created_by, updated_by,
    created_at, updated_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
    $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38
);

-- name: UpsertVettingWorkflow :exec
INSERT INTO rental.vetting_workflows (
    id, tenant_id, prospect_id, workflow_name, workflow_type, vetting_rules,
    auto_approve, requires_manual_review, status, started_at, completed_at,
    estimated_duration, actual_duration, verification_steps, completed_steps,
    total_steps, overall_score, score_breakdown, pass_threshold, results,
    failure_reasons, warnings, critical_issues, external_providers, api_calls_log,
    manual_review_required, reviewed_at, reviewed_by, review_notes, review_decision,
    retry_count, max_retries, last_error, error_details, created_by, updated_by,
    created_at, updated_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
    $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38
)
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id, prospect_id = EXCLUDED.prospect_id,
    workflow_name = EXCLUDED.workflow_name, workflow_type = EXCLUDED.workflow_type,
    vetting_rules = EXCLUDED.vetting_rules, auto_approve = EXCLUDED.auto_approve,
    requires_manual_review = EXCLUDED.requires_manual_review, status = EXCLUDED.status,
    started_at = EXCLUDED.started_at, completed_at = EXCLUDED.completed_at,
    estimated_duration = EXCLUDED.estimated_duration, actual_duration = EXCLUDED.actual_duration,
    verification_steps = EXCLUDED.verification_steps, completed_steps = EXCLUDED.completed_steps,
    total_steps = EXCLUDED.total_steps, overall_score = EXCLUDED.overall_score,
    score_breakdown = EXCLUDED.score_breakdown, pass_threshold = EXCLUDED.pass_threshold,
    results = EXCLUDED.results, failure_reasons = EXCLUDED.failure_reasons,
    warnings = EXCLUDED.warnings, critical_issues = EXCLUDED.critical_issues,
    external_providers = EXCLUDED.external_providers, api_calls_log = EXCLUDED.api_calls_log,
    manual_review_required = EXCLUDED.manual_review_required, reviewed_at = EXCLUDED.reviewed_at,
    reviewed_by = EXCLUDED.reviewed_by, review_notes = EXCLUDED.review_notes,
    review_decision = EXCLUDED.review_decision, retry_count = EXCLUDED.retry_count,
    max_retries = EXCLUDED.max_retries, last_error = EXCLUDED.last_error,
    error_details = EXCLUDED.error_details, updated_by = EXCLUDED.updated_by,
    updated_at = EXCLUDED.updated_at;

-- name: UpdateVettingSteps :exec
UPDATE rental.vetting_workflows
SET verification_steps = $2, completed_steps = $3, updated_at = $4
WHERE id = $1;

-- name: GetVettingWorkflowByID :many
SELECT * FROM rental.vetting_workflows WHERE id = $1 LIMIT 1;

-- name: GetVettingWorkflowByIDTenant :many
SELECT * FROM rental.vetting_workflows WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetVettingWorkflowByProspect :many
SELECT * FROM rental.vetting_workflows
WHERE prospect_id = $1 AND tenant_id = $2
ORDER BY started_at DESC NULLS LAST, id DESC
LIMIT 1;

-- name: FindVettingWorkflowsByProspect :many
SELECT * FROM rental.vetting_workflows
WHERE prospect_id = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindVettingWorkflowsByStatus :many
SELECT * FROM rental.vetting_workflows
WHERE status = $1 AND tenant_id = $2 ORDER BY created_at DESC;

-- name: FindVettingWorkflowsByStatusIn :many
SELECT * FROM rental.vetting_workflows
WHERE status = ANY($1::text[]) AND tenant_id = $2 ORDER BY created_at ASC;

-- name: FindCompletedVettingWorkflows :many
SELECT * FROM rental.vetting_workflows
WHERE status = ANY($1::text[]) AND tenant_id = $2 ORDER BY completed_at DESC;

-- name: ListVettingWorkflows :many
SELECT * FROM rental.vetting_workflows WHERE tenant_id = $1 ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountVettingWorkflows :one
SELECT count(*) FROM rental.vetting_workflows WHERE tenant_id = $1;

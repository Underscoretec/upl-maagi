-- name: CreateTask :exec
INSERT INTO task.tasks (
    id, tenant_id, assignee_user_id, category, title, description,
    related_entity_type, related_entity_id, status, priority,
    due_at, snoozed_until, completed_at, reminder_sent_at, overdue_notified_at,
    created_at, updated_at, created_by, updated_by,
    source, source_key, source_params, time_spent_minutes
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, $18, $19,
    sqlc.narg('source'), sqlc.narg('source_key'), sqlc.arg('source_params'), sqlc.narg('time_spent_minutes')
)
ON CONFLICT (tenant_id, source, source_key) WHERE source IS NOT NULL AND status NOT IN ('done', 'cancelled') DO NOTHING;

-- name: UpdateTask :execrows
UPDATE task.tasks SET
    assignee_user_id = $3,
    category = $4,
    title = $5,
    description = $6,
    related_entity_type = $7,
    related_entity_id = $8,
    status = $9,
    priority = $10,
    due_at = $11,
    snoozed_until = $12,
    completed_at = $13,
    reminder_sent_at = $14,
    overdue_notified_at = $15,
    updated_at = $16,
    updated_by = $17,
    source_params = sqlc.arg('source_params'),
    time_spent_minutes = sqlc.narg('time_spent_minutes')
WHERE id = $1 AND tenant_id = $2;

-- name: GetTaskByID :one
SELECT * FROM task.tasks
WHERE id = $1 AND tenant_id = $2;

-- name: MarkTaskReminderSent :execrows
UPDATE task.tasks SET reminder_sent_at = $3
WHERE id = $1 AND tenant_id = $2;

-- name: MarkTaskOverdueNotified :execrows
UPDATE task.tasks SET overdue_notified_at = $3
WHERE id = $1 AND tenant_id = $2;

-- name: ListOpenSourcedTasks :many
-- The tasks a source module holds open (not done or cancelled), for its sync.
SELECT * FROM task.tasks
WHERE tenant_id = sqlc.arg('tenant_id') AND source = sqlc.arg('source') AND status NOT IN ('done', 'cancelled')
ORDER BY created_at;

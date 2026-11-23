-- name: CreateTask :exec
INSERT INTO task.tasks (
    id, tenant_id, assignee_user_id, category, title, description,
    related_entity_type, related_entity_id, status, priority,
    due_at, snoozed_until, completed_at, reminder_sent_at, overdue_notified_at,
    created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, $18, $19
);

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
    updated_by = $17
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

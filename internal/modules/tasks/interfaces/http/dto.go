package http

import (
	"time"

	"maagi/internal/modules/tasks/domain"
)

// CreateTaskRequest is the body for POST /api/v1/tasks.
type CreateTaskRequest struct {
	Category          string     `json:"category" binding:"required"`
	Title             string     `json:"title" binding:"required"`
	Description       string     `json:"description,omitempty"`
	Priority          string     `json:"priority,omitempty"`
	AssigneeUserID    string     `json:"assignee_user_id,omitempty"`
	RelatedEntityType string     `json:"related_entity_type,omitempty"`
	RelatedEntityID   string     `json:"related_entity_id,omitempty"`
	DueAt             *time.Time `json:"due_at,omitempty"`
}

// PatchTaskRequest is the body for PATCH /api/v1/tasks/:id — the unified
// action dispatcher (no verb URLs; action + its fields in the payload).
//
//	action == "assign" | "reassign" → assignee_user_id
//	action == "start"               → (no fields)
//	action == "complete"            → (no fields)
//	action == "snooze"              → snoozed_until
//	action == "cancel"              → reason
//	action == "set_time_spent"      → time_spent_minutes (null clears it)
type PatchTaskRequest struct {
	Action           string     `json:"action" binding:"required"`
	AssigneeUserID   string     `json:"assignee_user_id,omitempty"`
	SnoozedUntil     *time.Time `json:"snoozed_until,omitempty"`
	Reason           string     `json:"reason,omitempty"`
	TimeSpentMinutes *int       `json:"time_spent_minutes,omitempty"`
}

// TaskListResponse is the response for GET /api/v1/tasks.
type TaskListResponse struct {
	Tasks  []*domain.Task `json:"tasks"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

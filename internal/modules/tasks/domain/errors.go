package domain

import "errors"

// Sentinel domain errors for Task validation and lifecycle-transition guards.
var (
	ErrTenantIDRequired  = errors.New("tenant id is required")
	ErrTitleRequired     = errors.New("title is required")
	ErrInvalidCategory   = errors.New("invalid task category")
	ErrInvalidPriority   = errors.New("invalid task priority")
	ErrInvalidStatus     = errors.New("invalid task status")
	ErrAssigneeRequired  = errors.New("assignee user id is required")
	ErrTaskNotAssigned   = errors.New("task has no current assignee to reassign from")
	ErrTaskTerminal      = errors.New("task is in a terminal status (done or cancelled) and cannot be modified")
	ErrInvalidTransition = errors.New("invalid task status transition")
	ErrInvalidSnoozeTime = errors.New("snoozed_until must be a future time")
	ErrTaskNotFound      = errors.New("task not found")
)

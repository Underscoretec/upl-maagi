// Package http implements the tasks module's REST API — the interfaces layer
// over application/services.TaskService.
package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tasks/application/services"
	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TaskHandler serves the tasks module's HTTP endpoints.
type TaskHandler struct {
	taskService *services.TaskService
}

// NewTaskHandler constructs a TaskHandler.
func NewTaskHandler(taskService *services.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTask handles POST /api/v1/tasks.
//
// @Summary Create a task
// @Tags tasks
// @Accept json
// @Produce json
// @Param body body CreateTaskRequest true "Task payload"
// @Success 201 {object} domain.Task
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "USER_NOT_AUTHENTICATED", "User not authenticated", err)
		return
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid request payload", err)
		return
	}

	svcReq := services.CreateTaskRequest{
		Category:          domain.TaskCategory(req.Category),
		Title:             req.Title,
		Description:       req.Description,
		Priority:          domain.TaskPriority(req.Priority),
		RelatedEntityType: req.RelatedEntityType,
		DueAt:             req.DueAt,
	}
	if req.AssigneeUserID != "" {
		id, perr := sharedDomain.ParseID(req.AssigneeUserID)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ASSIGNEE_ID", "assignee_user_id must be a valid UUID", perr)
			return
		}
		svcReq.AssigneeUserID = &id
	}
	if req.RelatedEntityID != "" {
		id, perr := sharedDomain.ParseID(req.RelatedEntityID)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_RELATED_ENTITY_ID", "related_entity_id must be a valid UUID", perr)
			return
		}
		svcReq.RelatedEntityID = &id
	}

	task, err := h.taskService.CreateTask(c.Request.Context(), tenantID, userID, svcReq)
	if err != nil {
		mapTaskError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Task created successfully", task)
}

// GetTask handles GET /api/v1/tasks/:id.
//
// @Summary Get a task by ID
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID (UUID)"
// @Success 200 {object} domain.Task
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}
	taskID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_TASK_ID", "Invalid task ID", err)
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), taskID, tenantID)
	if err != nil {
		mapTaskError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Task retrieved successfully", task)
}

// ListTasks handles GET /api/v1/tasks.
//
// @Summary List tasks
// @Tags tasks
// @Produce json
// @Param assignee_user_id query string false "Filter by assignee"
// @Param unassigned query bool false "Only unassigned tasks (assignee_user_id IS NULL) — the agency queue. Ignored when assignee_user_id is set."
// @Param status query string false "Comma-separated statuses"
// @Param category query string false "Comma-separated categories"
// @Param overdue query bool false "Only overdue (open/in_progress, due in the past)"
// @Param related_entity_type query string false "Only tasks about this kind of record"
// @Param related_entity_id query string false "Only tasks about this record"
// @Param source query string false "Only tasks a module opened (tax)"
// @Param source_key_prefix query string false "Only sourced tasks whose key starts with this"
// @Param limit query int false "Page size (default 50)"
// @Param offset query int false "Page offset"
// @Success 200 {object} TaskListResponse
// @Security BearerAuth
// @Router /tasks [get]
func (h *TaskHandler) ListTasks(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}

	filter := domain.TaskFilter{
		TenantID: tenantID,
		Limit:    parseIntQueryParam(c.Query("limit"), 50),
		Offset:   parseIntQueryParam(c.Query("offset"), 0),
	}

	if raw := c.Query("assignee_user_id"); raw != "" {
		id, perr := sharedDomain.ParseID(raw)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ASSIGNEE_ID", "assignee_user_id must be a valid UUID", perr)
			return
		}
		filter.AssigneeUserID = &id
	}
	if raw := c.Query("status"); raw != "" {
		for _, s := range splitCSV(raw) {
			filter.Statuses = append(filter.Statuses, domain.TaskStatus(s))
		}
	}
	if raw := c.Query("category"); raw != "" {
		for _, cat := range splitCSV(raw) {
			filter.Categories = append(filter.Categories, domain.TaskCategory(cat))
		}
	}
	if c.Query("overdue") == "true" {
		now := timeNow()
		filter.OverdueAsOf = &now
	}
	if c.Query("unassigned") == "true" {
		filter.Unassigned = true
	}
	filter.RelatedEntityType = c.Query("related_entity_type")
	if raw := c.Query("related_entity_id"); raw != "" {
		id, perr := sharedDomain.ParseID(raw)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_RELATED_ENTITY_ID", "related_entity_id must be a valid UUID", perr)
			return
		}
		filter.RelatedEntityID = &id
	}
	filter.Source = c.Query("source")
	filter.SourceKeyPrefix = c.Query("source_key_prefix")

	tasks, total, err := h.taskService.ListTasks(c.Request.Context(), filter)
	if err != nil {
		mapTaskError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Tasks retrieved successfully", TaskListResponse{
		Tasks: tasks, Total: total, Limit: filter.Limit, Offset: filter.Offset,
	})
}

// PatchTask handles PATCH /api/v1/tasks/:id — the unified action dispatcher
// (no verb URLs; action + fields in the payload).
//
// @Summary Transition a task (action dispatcher)
// @Description action selects the operation: assign, reassign, start, complete, snooze, cancel, set_time_spent.
// @Description A task a module opened (source set) is completed and cancelled by that module only: TASK_MANAGED_BY_SOURCE.
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID (UUID)"
// @Param body body PatchTaskRequest true "Transition payload"
// @Success 200 {object} domain.Task
// @Failure 400 {object} presentation.APIErrorResponse "UNKNOWN_ACTION | INVALID_PAYLOAD"
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "TASK_MANAGED_BY_SOURCE"
// @Failure 422 {object} presentation.APIErrorResponse "INVALID_TRANSITION"
// @Security BearerAuth
// @Router /tasks/{id} [patch]
func (h *TaskHandler) PatchTask(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "USER_NOT_AUTHENTICATED", "User not authenticated", err)
		return
	}
	taskID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_TASK_ID", "Invalid task ID", err)
		return
	}

	var req PatchTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid request payload", err)
		return
	}

	ctx := c.Request.Context()
	var task *domain.Task
	var svcErr error

	switch req.Action {
	case "assign", "reassign":
		if req.AssigneeUserID == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "ASSIGNEE_REQUIRED", "assignee_user_id is required for this action", nil)
			return
		}
		assigneeID, perr := sharedDomain.ParseID(req.AssigneeUserID)
		if perr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_ASSIGNEE_ID", "assignee_user_id must be a valid UUID", perr)
			return
		}
		if req.Action == "assign" {
			task, svcErr = h.taskService.Assign(ctx, taskID, tenantID, assigneeID, userID)
		} else {
			task, svcErr = h.taskService.Reassign(ctx, taskID, tenantID, assigneeID, userID)
		}

	case "start":
		task, svcErr = h.taskService.Start(ctx, taskID, tenantID, userID)

	case "complete":
		task, svcErr = h.taskService.Complete(ctx, taskID, tenantID, userID)

	case "snooze":
		if req.SnoozedUntil == nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "SNOOZED_UNTIL_REQUIRED", "snoozed_until is required for this action", nil)
			return
		}
		task, svcErr = h.taskService.Snooze(ctx, taskID, tenantID, *req.SnoozedUntil, userID)

	case "cancel":
		task, svcErr = h.taskService.Cancel(ctx, taskID, tenantID, req.Reason, userID)

	case "set_time_spent":
		task, svcErr = h.taskService.SetTimeSpent(ctx, taskID, tenantID, req.TimeSpentMinutes)

	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "UNKNOWN_ACTION",
			"Unknown action '"+req.Action+"'; supported actions: assign, reassign, start, complete, snooze, cancel, set_time_spent", nil)
		return
	}

	if svcErr != nil {
		mapTaskError(c, svcErr)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Task updated successfully", task)
}

// mapTaskError translates tasks-domain sentinel errors to HTTP responses.
func mapTaskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found", err)
	case errors.Is(err, domain.ErrTaskManagedBySource):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "TASK_MANAGED_BY_SOURCE", "This task closes when its record no longer needs work", err)
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrTaskTerminal), errors.Is(err, domain.ErrTaskNotAssigned):
		presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, "INVALID_TRANSITION", err.Error(), err)
	case errors.Is(err, domain.ErrInvalidSnoozeTime), errors.Is(err, domain.ErrAssigneeRequired),
		errors.Is(err, domain.ErrTitleRequired), errors.Is(err, domain.ErrInvalidCategory),
		errors.Is(err, domain.ErrInvalidPriority), errors.Is(err, domain.ErrTenantIDRequired),
		errors.Is(err, domain.ErrInvalidTimeSpent):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_INPUT", err.Error(), err)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "TASK_OPERATION_FAILED", "Task operation failed", err)
	}
}

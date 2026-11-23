package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/presentation"
)

// outboxActionVerbSunset is the RFC 1123 sunset date carried on the 410 Gone
// responses of the removed legacy action-verb POSTs (requeue/discard). The
// replacement is PATCH /api/v1/outbox/dead-letter/:id with an {"action":...} body.
const outboxActionVerbSunset = "Mon, 11 Aug 2026 00:00:00 GMT"

// OutboxHandler handles HTTP requests for the transactional outbox dead-letter queue.
// All endpoints are restricted to platform administrators (system/admin permission).
//
// Phase 1 (this handler): platform-admin only.
// Phase 2 (follow-up): tenant-scoped read-only endpoints for agency admins.
type OutboxHandler struct {
	store outbox.DeadLetterReader
}

// NewOutboxHandler creates a new OutboxHandler. Accepts the narrow
// DeadLetterReader interface so unit tests can pass an in-memory mock
// instead of duplicating handler logic in a test-only stub.
func NewOutboxHandler(store outbox.DeadLetterReader) *OutboxHandler {
	return &OutboxHandler{store: store}
}

// --- Response DTOs ---

// deadLetterEventResponse is the API representation of a dead-letter outbox event.
type deadLetterEventResponse struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	AggregateType     string     `json:"aggregate_type"`
	AggregateID       string     `json:"aggregate_id"`
	EventType         string     `json:"event_type"`
	EventVersion      int        `json:"event_version"`
	Status            string     `json:"status"`
	PublishedAttempts int        `json:"published_attempts"`
	LastError         *string    `json:"last_error"`
	CreatedAt         time.Time  `json:"created_at"`
	DeadLetteredAt    *time.Time `json:"dead_lettered_at"`
	DiscardReason     *string    `json:"discard_reason,omitempty"`
	DiscardedBy       *string    `json:"discarded_by,omitempty"`
	DiscardedAt       *time.Time `json:"discarded_at,omitempty"`
}

// outboxMetricsResponse is the API representation of outbox health snapshot.
type outboxMetricsResponse struct {
	UnpublishedCount int64                    `json:"unpublished_count"`
	DeadLetterCount  int64                    `json:"dead_letter_count"`
	DiscardedCount   int64                    `json:"discarded_count"`
	ByEventType      []eventTypeCountResponse `json:"by_event_type"`
}

// eventTypeCountResponse holds a per-event-type dead-letter count.
type eventTypeCountResponse struct {
	EventType string `json:"event_type"`
	Count     int64  `json:"count"`
}

// requeueRequest is the body for the requeue endpoint (currently no fields required,
// but typed struct allows future extension).
type requeueRequest struct{}

// discardRequest is the body for the discard endpoint.
type discardRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// requeueResponse is returned after a successful requeue.
type requeueResponse struct {
	ID         string `json:"id"`
	NewStatus  string `json:"new_status"`
	RequeuedBy string `json:"requeued_by"`
}

// discardResponse is returned after a successful discard.
type discardResponse struct {
	ID            string `json:"id"`
	NewStatus     string `json:"new_status"`
	DiscardReason string `json:"discard_reason"`
	DiscardedBy   string `json:"discarded_by"`
}

// toDeadLetterResponse converts an OutboxEvent to the response DTO.
func toDeadLetterResponse(e *outbox.OutboxEvent) deadLetterEventResponse {
	r := deadLetterEventResponse{
		ID:                e.ID,
		TenantID:          e.TenantID,
		AggregateType:     e.AggregateType,
		AggregateID:       e.AggregateID,
		EventType:         e.EventType,
		EventVersion:      e.EventVersion,
		Status:            e.Status,
		PublishedAttempts: e.PublishedAttempts,
		LastError:         e.LastError,
		CreatedAt:         e.CreatedAt,
		DeadLetteredAt:    e.DeadLetteredAt,
		DiscardReason:     e.DiscardReason,
		DiscardedAt:       e.DiscardedAt,
	}
	if e.DiscardedBy != nil {
		s := e.DiscardedBy.String()
		r.DiscardedBy = &s
	}
	return r
}

// ListDeadLetter handles GET /api/v1/outbox/dead-letter
//
//	@Summary		List dead-letter outbox events
//	@Description	Returns paginated dead-letter events wrapped in the standard {items,total,page,page_size,total_pages,has_next,has_previous} envelope. Filterable by event_type, tenant_id, and time range. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			event_type	query		string	false	"Filter by event type"
//	@Param			tenant_id	query		string	false	"Filter by tenant UUID"
//	@Param			from		query		string	false	"ISO-8601 lower bound for dead_lettered_at"
//	@Param			to			query		string	false	"ISO-8601 upper bound for dead_lettered_at"
//	@Param			page		query		int		false	"Page number, 1-indexed (default 1)"
//	@Param			page_size	query		int		false	"Items per page (default 20, max 100)"
//	@Success		200			{object}	presentation.SuccessResponse{data=presentation.PaginatedData}
//	@Failure		400			{object}	presentation.APIErrorResponse
//	@Failure		401			{object}	presentation.APIErrorResponse
//	@Failure		403			{object}	presentation.APIErrorResponse
//	@Failure		500			{object}	presentation.APIErrorResponse
//	@Router			/outbox/dead-letter [get]
func (h *OutboxHandler) ListDeadLetter(c *gin.Context) {
	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_pagination_params",
			"page and page_size must be integers", err)
		return
	}
	pp.Defaults()

	filters := outbox.DeadLetterFilters{
		Limit:  pp.PageSize,
		Offset: pp.Offset(),
	}

	if et := c.Query("event_type"); et != "" {
		filters.EventType = &et
	}
	if tid := c.Query("tenant_id"); tid != "" {
		filters.TenantID = &tid
	}
	if from := c.Query("from"); from != "" {
		t, err := time.Parse(time.RFC3339, from)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_from_time",
				"from must be an ISO-8601 datetime", err)
			return
		}
		filters.FromTime = &t
	}
	if to := c.Query("to"); to != "" {
		t, err := time.Parse(time.RFC3339, to)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_to_time",
				"to must be an ISO-8601 datetime", err)
			return
		}
		filters.ToTime = &t
	}

	total, err := h.store.CountDeadLetter(c.Request.Context(), filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count dead-letter events", err)
		return
	}

	events, err := h.store.ListDeadLetter(c.Request.Context(), filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list dead-letter events", err)
		return
	}

	items := make([]deadLetterEventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, toDeadLetterResponse(e))
	}

	presentation.SendPaginatedResponse(c, "Dead-letter events retrieved successfully",
		items, total, pp.Page, pp.PageSize)
}

// InspectDeadLetter handles GET /api/v1/outbox/dead-letter/:id
//
//	@Summary		Inspect a dead-letter event
//	@Description	Returns full details of a single outbox event by ID, including payload and error history. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"Outbox event UUID"
//	@Success		200	{object}	presentation.SuccessResponse
//	@Failure		401	{object}	presentation.APIErrorResponse
//	@Failure		403	{object}	presentation.APIErrorResponse
//	@Failure		404	{object}	presentation.APIErrorResponse
//	@Failure		500	{object}	presentation.APIErrorResponse
//	@Router			/outbox/dead-letter/{id} [get]
func (h *OutboxHandler) InspectDeadLetter(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_event_id",
			"event ID must be a valid UUID", err)
		return
	}

	event, err := h.store.GetDeadLetterEvent(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "event_not_found",
				fmt.Sprintf("outbox event %s not found", id), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get dead-letter event", err)
		return
	}

	if event.Status != "dead_letter" {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "event_not_in_dead_letter_state",
			fmt.Sprintf("event %s is in status %q, not dead_letter", id, event.Status), nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Dead-letter event retrieved successfully",
		toDeadLetterResponse(event))
}

// RequeueDeadLetter is the removed legacy action-verb endpoint.
//
// Removed: use PATCH /api/v1/outbox/dead-letter/:id with {"action":"requeue"}
// instead. Returns 410 Gone. See
// docs/proposals/api-simplification/patch-on-action-migration-outbox-dead-letter.md.
//
//	@Summary		(Removed) Requeue a dead-letter event
//	@Description	Removed — use PATCH /outbox/dead-letter/{id} with {"action":"requeue"} instead.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"Outbox event UUID"
//	@Failure		410	{object}	presentation.APIErrorResponse
//	@Deprecated
//	@Router			/outbox/dead-letter/{id}/requeue [post]
func (h *OutboxHandler) RequeueDeadLetter(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    outboxActionVerbSunset,
		Successor: "/api/v1/outbox/dead-letter/:id",
		Message:   `Use PATCH /api/v1/outbox/dead-letter/:id with {"action":"requeue"}`,
	})
}

// DiscardDeadLetter is the removed legacy action-verb endpoint.
//
// Removed: use PATCH /api/v1/outbox/dead-letter/:id with
// {"action":"discard","reason":"..."} instead. Returns 410 Gone.
//
//	@Summary		(Removed) Discard a dead-letter event
//	@Description	Removed — use PATCH /outbox/dead-letter/{id} with {"action":"discard","reason":"..."} instead.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id		path		string	true	"Outbox event UUID"
//	@Failure		410		{object}	presentation.APIErrorResponse
//	@Deprecated
//	@Router			/outbox/dead-letter/{id}/discard [post]
func (h *OutboxHandler) DiscardDeadLetter(c *gin.Context) {
	presentation.SendEndpointRemoved(c, presentation.DeprecationInfo{
		Sunset:    outboxActionVerbSunset,
		Successor: "/api/v1/outbox/dead-letter/:id",
		Message:   `Use PATCH /api/v1/outbox/dead-letter/:id with {"action":"discard","reason":"..."}`,
	})
}

// patchDeadLetterRequest is the body for the dispatcher endpoint. `Action`
// discriminates between the two state transitions; the action-specific fields
// are validated by the dispatcher per the closed-action-set rule.
type patchDeadLetterRequest struct {
	Action string `json:"action"`
	Reason string `json:"reason,omitempty"`
}

// PatchDeadLetter handles PATCH /api/v1/outbox/dead-letter/:id
//
//	@Summary		Apply an action to a dead-letter event
//	@Description	Single dispatcher for state transitions. action="requeue" resets to pending. action="discard" requires {"reason":"..."}. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"Outbox event UUID"
//	@Param			body	body		patchDeadLetterRequest	true	"Action + per-action fields"
//	@Success		200		{object}	presentation.SuccessResponse
//	@Failure		400		{object}	presentation.APIErrorResponse
//	@Failure		401		{object}	presentation.APIErrorResponse
//	@Failure		403		{object}	presentation.APIErrorResponse
//	@Failure		404		{object}	presentation.APIErrorResponse
//	@Failure		409		{object}	presentation.APIErrorResponse
//	@Failure		500		{object}	presentation.APIErrorResponse
//	@Router			/outbox/dead-letter/{id} [patch]
func (h *OutboxHandler) PatchDeadLetter(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_event_id",
			"event ID must be a valid UUID", err)
		return
	}

	var req patchDeadLetterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_missing",
			"request body must be a JSON object with an 'action' field", err)
		return
	}

	if req.Action == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_missing",
			"'action' field is required. Valid actions: requeue, discard.", nil)
		return
	}

	switch req.Action {
	case "requeue":
		h.dispatchRequeue(c, id)
	case "discard":
		if req.Reason == "" {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_field_missing",
				"'reason' is required when action='discard'", nil)
			return
		}
		h.dispatchDiscard(c, id, req.Reason)
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_unknown",
			fmt.Sprintf("Unknown action %q. Valid actions: requeue, discard.", req.Action), nil)
	}
}

// dispatchRequeue carries out the requeue transition once the dispatcher has
// validated the action. Behaviour is identical to the legacy POST handler
// minus the deprecation headers.
func (h *OutboxHandler) dispatchRequeue(c *gin.Context, id string) {
	event, err := h.store.GetDeadLetterEvent(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "event_not_found",
				fmt.Sprintf("outbox event %s not found", id), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get dead-letter event", err)
		return
	}

	if event.Status != "dead_letter" {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "event_not_in_dead_letter_state",
			fmt.Sprintf("event %s is in status %q, not dead_letter", id, event.Status), nil)
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "missing_user_context",
			"authenticated user context is required", nil)
		return
	}
	requeuedBy, err := parseUserUUID(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to parse user ID", err)
		return
	}

	if err := h.store.RequeueFromDeadLetter(c.Request.Context(), []string{id}, requeuedBy); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "requeue_failed",
			"Failed to requeue dead-letter event", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Event requeued successfully", requeueResponse{
		ID:         id,
		NewStatus:  "pending",
		RequeuedBy: requeuedBy.String(),
	})
}

// dispatchDiscard carries out the discard transition once the dispatcher has
// validated the action and reason. Behaviour is identical to the legacy POST
// handler minus the deprecation headers.
func (h *OutboxHandler) dispatchDiscard(c *gin.Context, id, reason string) {
	event, err := h.store.GetDeadLetterEvent(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "event_not_found",
				fmt.Sprintf("outbox event %s not found", id), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get dead-letter event", err)
		return
	}

	if event.Status != "dead_letter" {
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "event_not_in_dead_letter_state",
			fmt.Sprintf("event %s is in status %q, not dead_letter", id, event.Status), nil)
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "missing_user_context",
			"authenticated user context is required", nil)
		return
	}
	discardedBy, err := parseUserUUID(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to parse user ID", err)
		return
	}

	if err := h.store.DiscardFromDeadLetter(c.Request.Context(), []string{id}, reason, discardedBy); err != nil {
		if valErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_field_missing",
				valErr.Error(), nil)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "discard_failed",
			"Failed to discard dead-letter event", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Event discarded successfully", discardResponse{
		ID:            id,
		NewStatus:     "discarded",
		DiscardReason: reason,
		DiscardedBy:   discardedBy.String(),
	})
}

// OutboxMetrics handles GET /api/v1/outbox/metrics
//
//	@Summary		Outbox health snapshot
//	@Description	Returns counts of unpublished, dead-letter, and discarded events. Platform admin only.
//	@Tags			outbox
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	presentation.SuccessResponse
//	@Failure		401	{object}	presentation.APIErrorResponse
//	@Failure		403	{object}	presentation.APIErrorResponse
//	@Failure		500	{object}	presentation.APIErrorResponse
//	@Router			/outbox/metrics [get]
func (h *OutboxHandler) OutboxMetrics(c *gin.Context) {
	ctx := c.Request.Context()

	unpublished, err := h.store.CountUnpublished(ctx)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count unpublished events", err)
		return
	}

	deadLetter, err := h.store.CountByStatus(ctx, "dead_letter")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count dead-letter events", err)
		return
	}

	discarded, err := h.store.CountByStatus(ctx, "discarded")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count discarded events", err)
		return
	}

	resp := outboxMetricsResponse{
		UnpublishedCount: unpublished,
		DeadLetterCount:  deadLetter,
		DiscardedCount:   discarded,
		ByEventType:      []eventTypeCountResponse{},
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Outbox metrics retrieved successfully", resp)
}

// parseUserUUID coerces the user_id gin context value into a uuid.UUID. The
// auth middleware sets it as a domain.ID, but legacy and test paths pass
// strings or raw uuid.UUIDs — all three are accepted.
func parseUserUUID(val interface{}) (uuid.UUID, error) {
	switch v := val.(type) {
	case string:
		return uuid.Parse(v)
	case uuid.UUID:
		return v, nil
	case domain.ID:
		return v.UUID(), nil
	default:
		return uuid.Nil, fmt.Errorf("unsupported user_id type %T", val)
	}
}

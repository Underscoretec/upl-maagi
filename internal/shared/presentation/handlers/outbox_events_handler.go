package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/presentation"
)

// outbox_events_handler.go — find any outbox event and replay one that was
// published but that a consumer handler failed on (platform admin; the
// dead-letter endpoints only cover events the outbox could not publish):
//
//	GET   /api/v1/admin/outbox/events?aggregate_id=&event_type=&limit=
//	PATCH /api/v1/admin/outbox/events/:id   {"action":"replay","reason":"..."}

// OutboxEventReplayer is the store surface these endpoints need.
type OutboxEventReplayer interface {
	FindEvents(ctx context.Context, aggregateID, eventType string, limit int) ([]*outbox.OutboxEvent, error)
	ReplayPublished(ctx context.Context, eventID string, replayedBy uuid.UUID, reason string) error
}

var _ OutboxEventReplayer = (*outbox.OutboxStore)(nil)

// OutboxEventsHandler serves the outbox event endpoints.
type OutboxEventsHandler struct {
	store OutboxEventReplayer
}

// NewOutboxEventsHandler builds the handler.
func NewOutboxEventsHandler(store OutboxEventReplayer) *OutboxEventsHandler {
	return &OutboxEventsHandler{store: store}
}

type outboxEventResponse struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	AggregateType     string     `json:"aggregate_type"`
	AggregateID       string     `json:"aggregate_id"`
	EventType         string     `json:"event_type"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	PublishedAt       *time.Time `json:"published_at"`
	PublishedAttempts int        `json:"published_attempts"`
	LastError         *string    `json:"last_error"`
}

// FindEvents handles GET /admin/outbox/events: events for an aggregate and/or
// event type (at least one filter), newest first.
func (h *OutboxEventsHandler) FindEvents(c *gin.Context) {
	aggregateID, eventType := c.Query("aggregate_id"), c.Query("event_type")
	if aggregateID == "" && eventType == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_filter_required",
			"aggregate_id or event_type is required", nil)
		return
	}
	events, err := h.store.FindEvents(c.Request.Context(), aggregateID, eventType, 20)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find outbox events", err)
		return
	}
	items := make([]outboxEventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, outboxEventResponse{
			ID: e.ID, TenantID: e.TenantID, AggregateType: e.AggregateType, AggregateID: e.AggregateID,
			EventType: e.EventType, Status: e.Status, CreatedAt: e.CreatedAt, PublishedAt: e.PublishedAt,
			PublishedAttempts: e.PublishedAttempts, LastError: e.LastError,
		})
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Outbox events", gin.H{"items": items})
}

type patchOutboxEventRequest struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

// PatchEvent handles PATCH /admin/outbox/events/:id {"action":"replay","reason":"..."}.
func (h *OutboxEventsHandler) PatchEvent(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_event_id", "event ID must be a valid UUID", err)
		return
	}
	var req patchOutboxEventRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Action != "replay" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_unknown",
			`body must be {"action":"replay","reason":"..."}`, err)
		return
	}
	if req.Reason == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "outbox_action_field_missing",
			"'reason' is required to replay an event", nil)
		return
	}
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "missing_user_context", "authenticated user context is required", nil)
		return
	}
	replayedBy, err := parseUserUUID(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to parse user ID", err)
		return
	}

	err = h.store.ReplayPublished(c.Request.Context(), id, replayedBy, req.Reason)
	var domainErr *domain.DomainError
	switch {
	case err == nil:
		presentation.SendSuccessResponse(c, http.StatusOK, "Event queued for replay",
			gin.H{"id": id, "new_status": "pending", "replayed_by": replayedBy.String()})
	case errors.Is(err, outbox.ErrReplayTooSoon):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "outbox_replay_too_soon",
			"the event was published less than 2 minutes ago; replay it after that (the stream would drop it as a duplicate)", nil)
	case errors.As(err, &domainErr) && domainErr.Type == "not_found":
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "event_not_found",
			"no published outbox event with this id (dead-letter events are requeued from /admin/outbox/dlq)", nil)
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to replay event", err)
	}
}

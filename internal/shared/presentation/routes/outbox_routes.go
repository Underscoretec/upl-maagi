package routes

import (
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// OutboxDLQRoutes registers the dead-letter queue admin endpoints.
// All routes are gated by authentication and the SystemAdminOnly middleware
// (phase 1 — platform admin only per Bug #467 Q3 resolution).
//
// API-namespace migration: relocated /outbox → /admin/outbox (platform event-bus
// infra, SystemAdminOnly) and renamed the `dead-letter` segment to `dlq`. See
// docs/proposals/api-simplification/admin-prefix-and-settings-namespace.md.
// (The in-domain repair ops /outbox/replay-transactions-to-ledger and
// /outbox/reconcile-owner-balances in financial_routes.go deliberately STAY on
// /outbox — they are break-glass data repair, gated by middleware not URL.)
//
// Routes:
//
//	GET    /api/v1/admin/outbox/dlq         — list dead-letter events (paginated, filterable)
//	GET    /api/v1/admin/outbox/dlq/:id     — inspect single event (full payload + error history)
//	PATCH  /api/v1/admin/outbox/dlq/:id     — dispatcher; body: {"action":"requeue"|"discard","reason":"..."}
//	GET    /api/v1/admin/outbox/metrics     — snapshot {unpublished_count, dead_letter_count, ...}
//	GET    /api/v1/admin/outbox/events      — find events (any status) by aggregate_id / event_type
//	PATCH  /api/v1/admin/outbox/events/:id  — {"action":"replay","reason":"..."}: publish a published event again
func OutboxDLQRoutes(r *gin.RouterGroup, store *outbox.OutboxStore, authMiddleware gin.HandlerFunc) {
	handler := handlers.NewOutboxHandler(store)
	events := handlers.NewOutboxEventsHandler(store)

	group := r.Group("/admin/outbox")
	group.Use(authMiddleware)
	group.Use(middleware.TenantContextMiddleware())
	group.Use(middleware.SystemAdminOnlyMiddleware())
	{
		group.GET("/dlq", handler.ListDeadLetter)
		group.GET("/dlq/:id", handler.InspectDeadLetter)
		group.PATCH("/dlq/:id", handler.PatchDeadLetter)
		group.GET("/metrics", handler.OutboxMetrics)
		group.GET("/events", events.FindEvents)
		group.PATCH("/events/:id", events.PatchEvent)
	}
}

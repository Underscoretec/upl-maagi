// Package starter implements the Workflow Starter Consumer — the new
// seam that bridges domain events (already flowing through NATS JetStream
// via the outbox processor) to Temporal workflows.
//
// Per the proposal (§5.6), domain services continue to write events to
// the outbox; the outbox processor publishes them via EventBus to
// JetStream subjects; this consumer subscribes to allowlisted event
// types and starts the appropriate Temporal workflow via
// SignalWithStartWorkflow.
//
// Why via EventBus (which wraps JetStream) instead of raw JetStream?
// The project already has a Subscribe-based consumer pattern with
// per-event-type consumers, dispatch loops, retry handling, and
// observability hooks. Reusing it keeps the starter consistent with
// the rest of the codebase and avoids parallel NATS plumbing.
package starter

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"

	"maagi/internal/shared/domain"
)

// TenantFlagProvider reports whether the Temporal pilot is enabled for
// a given tenant. Implementations cache results (5-30s TTL recommended
// per the plan) so the consumer doesn't hammer the tenant repo on every
// JetStream message.
type TenantFlagProvider interface {
	IsTemporalEnabled(ctx context.Context, tenantID domain.ID) (bool, error)
}

// GlobalKillSwitch reports whether ALL Temporal workflow dispatch is
// currently disabled cluster-wide. Checked BEFORE the per-tenant flag
// inside the starter's Handle. Implementations should be cheap (a single
// env-var read or atomic load); the starter calls this on every event.
//
// Phase A of the rollout (see docs/architecture/temporal-workflow-orchestration.md
// §9) is "deploy with the kill switch ON so no workflows fire while we
// validate the prod chain." Flipping it OFF is what advances to Phase C.
//
// When the switch is engaged the starter returns nil (ACK) so events
// don't accumulate in JetStream — the existing fire-and-forget handlers
// (or, post-Phase D, the same handlers' authoritative path) do the work.
type GlobalKillSwitch interface {
	IsGloballyDisabled() bool
}

// nopKillSwitch always reports "not disabled" — useful in tests and as
// the default when no explicit switch is wired.
type nopKillSwitch struct{}

func (nopKillSwitch) IsGloballyDisabled() bool { return false }

// WorkflowRoute describes how to translate one domain event into a
// Temporal workflow call.
type WorkflowRoute struct {
	// EventType matches DomainEvent.GetEventType() — e.g. "rental.lease.activated".
	// This is the event-bus subscription key, equivalent to the JetStream
	// subject the outbox processor publishes on.
	EventType string

	// WorkflowType is the registered workflow function name.
	WorkflowType string

	// TaskQueue the worker for this workflow listens on.
	TaskQueue string

	// WorkflowID derives a deterministic workflow ID from the event.
	// Determinism is critical — re-delivery of the same event must
	// produce the same ID so REJECT_DUPLICATE catches duplicates.
	WorkflowID func(event domain.DomainEvent) (string, error)

	// WorkflowInput transforms the raw domain event into the typed
	// workflow input. When nil, the event itself is passed as the
	// single workflow argument.
	WorkflowInput func(event domain.DomainEvent) (any, error)

	// WorkflowExecutionTimeout caps the total workflow runtime. Zero
	// means "no cap" (Temporal default).
	WorkflowExecutionTimeout time.Duration

	// SignalName, when non-empty, switches this route from "start a
	// workflow" mode to "signal an existing workflow" mode (event-as-
	// signal bridge — see docs/architecture/temporal-workflow-orchestration.md
	// §6.3). The workflow ID is still derived via WorkflowID; the
	// payload is built via SignalInput; the workflow at that ID receives
	// the signal. If no workflow exists at the ID, the SDK returns a
	// "not found" error which is ACK'd (signal to non-existent is a
	// no-op — e.g. a payment received outside the workflow's lifetime).
	//
	// When set, the WorkflowType / TaskQueue / WorkflowInput /
	// WorkflowExecutionTimeout fields are ignored.
	SignalName string

	// SignalInput transforms the domain event into the signal payload.
	// When nil and SignalName is set, the workflow receives a nil payload
	// (still a valid Temporal signal, useful when the signal name itself
	// is sufficient — e.g. a "paid" signal with no data).
	SignalInput func(event domain.DomainEvent) (any, error)
}

// IsSignalRoute returns true when this route signals an existing workflow
// instead of starting a new one. Helper used by the route handler and by
// tests to keep the discrimination explicit.
func (r WorkflowRoute) IsSignalRoute() bool { return r.SignalName != "" }

// WorkflowStarter is the consumer. Construct with New, register routes
// via Register, then Start to subscribe via the event bus.
type WorkflowStarter struct {
	temporal client.Client
	bus      domain.EventBus
	flags    TenantFlagProvider
	kill     GlobalKillSwitch
	logger   domain.Logger

	mu      sync.RWMutex
	routes  []WorkflowRoute
	running bool
}

// New constructs a WorkflowStarter. Pass nil for kill to disable the
// global kill switch (equivalent to a no-op switch that never trips).
func New(temporalClient client.Client, bus domain.EventBus, flags TenantFlagProvider, kill GlobalKillSwitch, logger domain.Logger) *WorkflowStarter {
	if kill == nil {
		kill = nopKillSwitch{}
	}
	return &WorkflowStarter{
		temporal: temporalClient,
		bus:      bus,
		flags:    flags,
		kill:     kill,
		logger:   logger,
	}
}

// Register adds an event-type → workflow route. Safe to call before
// Start; registering after Start has no effect.
func (s *WorkflowStarter) Register(route WorkflowRoute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes = append(s.routes, route)
}

// Start subscribes to every registered event type via the event bus.
// Returns the first subscribe error, if any. Idempotent — calling
// Start on an already-running starter returns nil.
func (s *WorkflowStarter) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return nil
	}
	for _, r := range s.routes {
		handler := &routeHandler{
			temporal: s.temporal,
			bus:      s.bus,
			flags:    s.flags,
			kill:     s.kill,
			logger:   s.logger,
			route:    r,
			ctx:      ctx,
		}
		if err := s.bus.Subscribe(r.EventType, handler); err != nil {
			return err
		}
		s.logger.Info("workflow-starter: subscribed",
			domain.Field{Key: "event_type", Value: r.EventType},
			domain.Field{Key: "workflow_type", Value: r.WorkflowType},
			domain.Field{Key: "task_queue", Value: r.TaskQueue})
	}
	s.running = true
	return nil
}

// Routes returns a snapshot of registered routes. Useful for tests
// and the operator runbook.
func (s *WorkflowStarter) Routes() []WorkflowRoute {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]WorkflowRoute, len(s.routes))
	copy(out, s.routes)
	return out
}

// routeHandler implements domain.EventHandler for a single route.
type routeHandler struct {
	temporal client.Client
	bus      domain.EventBus
	flags    TenantFlagProvider
	kill     GlobalKillSwitch
	logger   domain.Logger
	route    WorkflowRoute
	ctx      context.Context // bootstrap-scoped context for ExecuteWorkflow
}

// GetEventType implements domain.EventHandler.
func (h *routeHandler) GetEventType() string {
	return h.route.EventType
}

// GetHandlerName is an optional interface the event bus checks for
// logging; implementing it gives the starter a stable identity in
// consumer-management logs.
func (h *routeHandler) GetHandlerName() string {
	return "workflow-starter-" + sanitizeForName(h.route.EventType)
}

// Handle implements domain.EventHandler. Returning nil ACKs the
// JetStream message; returning an error NAKs for redelivery.
//
// Three gates evaluated in this order (see
// docs/architecture/temporal-workflow-orchestration.md §7):
//
//  1. Global kill switch — emergency cluster-wide off. ACK + skip.
//  2. (Implicit) Per-workflow registration — handled by which routes
//     the starter has Subscribed to; events for unregistered workflows
//     never reach this Handle.
//  3. Per-tenant temporal_enabled flag — opt-OUT semantics now (default
//     true). When false for a tenant the starter skips so the legacy
//     fire-and-forget handler path stays authoritative for them.
func (h *routeHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	// Gate 1 — global kill switch. Nil-safe so direct routeHandler{}
	// construction in tests doesn't require setting kill explicitly.
	if h.kill != nil && h.kill.IsGloballyDisabled() {
		h.logger.Info("workflow-starter: skipped (global kill switch engaged)",
			domain.Field{Key: "event_type", Value: h.route.EventType})
		return nil // fall back to legacy handlers
	}

	tenantID := event.GetTenantID()

	// Gate 3 — per-tenant opt-out.
	enabled, err := h.flags.IsTemporalEnabled(ctx, tenantID)
	if err != nil {
		h.logger.Error("workflow-starter: flag lookup failed; skipping (legacy handlers cover)",
			domain.Field{Key: "event_type", Value: h.route.EventType},
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil // fail-safe: ACK so we don't redeliver-loop
	}
	if !enabled {
		return nil
	}

	wfID, err := h.route.WorkflowID(event)
	if err != nil {
		h.logger.Error("workflow-starter: failed to derive workflow id",
			domain.Field{Key: "event_type", Value: h.route.EventType},
			domain.Field{Key: "error", Value: err.Error()})
		return nil // bad payload — ACK; operator can re-trigger
	}

	// Signal-bridge route — send a signal to the existing workflow at
	// wfID instead of starting a new one. Signal-to-nonexistent ACKs
	// silently (the workflow may have completed before the event
	// arrived; that's a no-op by design).
	if h.route.IsSignalRoute() {
		return h.signalWorkflow(ctx, event, wfID, tenantID)
	}

	var input any = event
	if h.route.WorkflowInput != nil {
		input, err = h.route.WorkflowInput(event)
		if err != nil {
			h.logger.Error("workflow-starter: failed to transform input",
				domain.Field{Key: "event_type", Value: h.route.EventType},
				domain.Field{Key: "workflow_id", Value: wfID},
				domain.Field{Key: "error", Value: err.Error()})
			return nil
		}
	}

	opts := client.StartWorkflowOptions{
		ID:                       wfID,
		TaskQueue:                h.route.TaskQueue,
		WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowExecutionTimeout: h.route.WorkflowExecutionTimeout,
		// TenantId search attribute lets ops filter the Web UI by
		// tenant (e.g. TenantId="d0cfb0c3-…"). The attribute must be
		// registered on the namespace first — handled by the namespace
		// bootstrap (scripts/ops/temporal-prod.sh bootstrap, and the
		// dev `make temporal-bootstrap`). If the attribute isn't
		// registered the SDK still starts the workflow but logs a
		// warning; we treat that as recoverable.
		// See docs/proposals/agency/workflows/temporal/multi-tenancy.md
		SearchAttributes: map[string]any{
			"TenantId": tenantID.String(),
		},
	}

	if _, err := h.temporal.ExecuteWorkflow(h.ctx, opts, h.route.WorkflowType, input); err != nil {
		if isDuplicateWorkflowErr(err) {
			// Expected on re-delivery of the same event; not an error.
			h.logger.Info("workflow-starter: duplicate workflow rejected (expected on re-delivery)",
				domain.Field{Key: "workflow_id", Value: wfID})
			return nil
		}
		h.logger.Error("workflow-starter: ExecuteWorkflow failed",
			domain.Field{Key: "event_type", Value: h.route.EventType},
			domain.Field{Key: "workflow_id", Value: wfID},
			domain.Field{Key: "error", Value: err.Error()})
		return err // NAK for redelivery
	}

	h.logger.Info("workflow-starter: dispatched",
		domain.Field{Key: "event_type", Value: h.route.EventType},
		domain.Field{Key: "workflow_id", Value: wfID},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})
	return nil
}

// isDuplicateWorkflowErr string-matches rather than type-asserts so
// it's tolerant to SDK version changes in the concrete error type.
func isDuplicateWorkflowErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "workflow execution already started")
}

// isWorkflowNotFoundErr matches Temporal's "workflow not found" errors
// produced by SignalWorkflow when the target ID has no live workflow.
// Treated as a no-op (signal arrived after the workflow completed, or
// the workflow was never started). Same tolerance-to-SDK-changes
// rationale as isDuplicateWorkflowErr.
func isWorkflowNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "workflow not found") ||
		strings.Contains(msg, "EntityNotExistsError") ||
		strings.Contains(msg, "sql: no rows")
}

// signalWorkflow handles the event-as-signal bridge path. The signal
// payload comes from h.route.SignalInput (nil → nil payload). Errors
// route the same way as ExecuteWorkflow's: not-found and dup get ACK'd
// silently; transport errors get returned to NAK for redelivery.
func (h *routeHandler) signalWorkflow(ctx context.Context, event domain.DomainEvent, wfID string, tenantID domain.ID) error {
	var payload any
	if h.route.SignalInput != nil {
		var err error
		payload, err = h.route.SignalInput(event)
		if err != nil {
			h.logger.Error("workflow-starter: failed to build signal payload",
				domain.Field{Key: "event_type", Value: h.route.EventType},
				domain.Field{Key: "workflow_id", Value: wfID},
				domain.Field{Key: "signal_name", Value: h.route.SignalName},
				domain.Field{Key: "error", Value: err.Error()})
			return nil // ACK — bad payload won't fix itself on redelivery
		}
	}

	err := h.temporal.SignalWorkflow(h.ctx, wfID, "", h.route.SignalName, payload)
	if err == nil {
		h.logger.Info("workflow-starter: signal delivered",
			domain.Field{Key: "event_type", Value: h.route.EventType},
			domain.Field{Key: "workflow_id", Value: wfID},
			domain.Field{Key: "signal_name", Value: h.route.SignalName},
			domain.Field{Key: "tenant_id", Value: tenantID.String()})
		return nil
	}
	if isWorkflowNotFoundErr(err) {
		// No live workflow at that ID. Could be a signal arriving after
		// the workflow completed, OR a payment received outside the
		// workflow's lifetime (e.g. legacy lease whose PaymentCycle
		// workflow predates the rollout). Either way it's a no-op.
		h.logger.Info("workflow-starter: signal target not found — ACKing (no-op)",
			domain.Field{Key: "event_type", Value: h.route.EventType},
			domain.Field{Key: "workflow_id", Value: wfID},
			domain.Field{Key: "signal_name", Value: h.route.SignalName})
		return nil
	}
	h.logger.Error("workflow-starter: SignalWorkflow failed",
		domain.Field{Key: "event_type", Value: h.route.EventType},
		domain.Field{Key: "workflow_id", Value: wfID},
		domain.Field{Key: "signal_name", Value: h.route.SignalName},
		domain.Field{Key: "error", Value: err.Error()})
	return err // NAK for redelivery — transport issue
}

func sanitizeForName(s string) string {
	out := strings.ReplaceAll(s, ".", "_")
	out = strings.ReplaceAll(out, "*", "all")
	out = strings.ReplaceAll(out, ">", "multi")
	return out
}

// Compile-time sanity check that we implement the event handler interface.
var _ domain.EventHandler = (*routeHandler)(nil)

// Sentinel error for the bootstrap path when flags or bus are nil.
var errNotConfigured = errors.New("workflow starter not configured (bus or flags nil)")

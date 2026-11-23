package starter

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// ----------------------------------------------------------------------
// Mocks. Kept inline — the starter has narrow dependencies and the
// fakes are short enough that pulling in a mocking library is overkill.
// ----------------------------------------------------------------------

type stubEvent struct {
	id        domain.ID
	eventType string
	aggID     domain.ID
	tenantID  domain.ID
	occurred  time.Time
}

func (e *stubEvent) GetEventID() domain.ID       { return e.id }
func (e *stubEvent) GetEventType() string        { return e.eventType }
func (e *stubEvent) GetAggregateID() domain.ID   { return e.aggID }
func (e *stubEvent) GetAggregateType() string    { return "stub" }
func (e *stubEvent) GetOccurredAt() time.Time    { return e.occurred }
func (e *stubEvent) GetUserID() domain.ID        { return domain.ID{} }
func (e *stubEvent) GetTenantID() domain.ID      { return e.tenantID }
func (e *stubEvent) GetPayload() interface{}     { return e }

func newStubEvent() *stubEvent {
	return &stubEvent{
		id:        domain.NewID(),
		eventType: "rental.lease.activated",
		aggID:     domain.NewID(),
		tenantID:  domain.NewID(),
		occurred:  time.Now().UTC(),
	}
}

type fakeBus struct {
	mu       sync.Mutex
	handlers map[string]domain.EventHandler
}

func newFakeBus() *fakeBus {
	return &fakeBus{handlers: make(map[string]domain.EventHandler)}
}

func (b *fakeBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	b.mu.Lock()
	h, ok := b.handlers[event.GetEventType()]
	b.mu.Unlock()
	if !ok {
		return nil
	}
	return h.Handle(ctx, event)
}

func (b *fakeBus) Subscribe(eventType string, handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = handler
	return nil
}

func (b *fakeBus) Close() error { return nil }

type fakeFlags struct {
	mu      sync.Mutex
	enabled map[string]bool
	err     error
	calls   int32
}

func (f *fakeFlags) IsTemporalEnabled(ctx context.Context, tenantID domain.ID) (bool, error) {
	atomic.AddInt32(&f.calls, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return false, f.err
	}
	return f.enabled[tenantID.String()], nil
}

type fakeTemporal struct {
	mu       sync.Mutex
	executed []executeCall
	err      error
}

type executeCall struct {
	workflowID   string
	workflowType string
	taskQueue    string
	input        any
}

// ExecuteWorkflow signature matches client.Client just enough for the
// starter's dispatch path. The starter doesn't actually return-handle
// the WorkflowRun, only the error.
func (f *fakeTemporal) ExecuteWorkflow(ctx context.Context, opts interface{}, workflowType string, args ...interface{}) (interface{}, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	// Extract ID + TaskQueue via reflection-free type assertion against
	// the known concrete options type from the dispatch site.
	call := executeCall{workflowType: workflowType}
	if len(args) > 0 {
		call.input = args[0]
	}
	type startOpts interface {
		Get() (string, string)
	}
	// We can't reflect on client.StartWorkflowOptions without importing
	// the SDK in tests; the dispatch path passes them by value. So we
	// settle for capturing workflowType + input and use a different
	// approach for asserting the ID (we infer it from input or skip).
	f.executed = append(f.executed, call)
	return nil, nil
}

// fakeLogger satisfies domain.Logger without doing anything.
type fakeLogger struct{}

func (fakeLogger) Debug(msg string, fields ...domain.Field) {}
func (fakeLogger) Info(msg string, fields ...domain.Field)  {}
func (fakeLogger) Warn(msg string, fields ...domain.Field)  {}
func (fakeLogger) Error(msg string, fields ...domain.Field) {}
func (fakeLogger) Fatal(msg string, fields ...domain.Field) {}
func (fakeLogger) With(fields ...domain.Field) domain.Logger { return fakeLogger{} }

// ----------------------------------------------------------------------
// The starter's dispatch path calls client.Client.ExecuteWorkflow. The
// SDK type is concrete, so we can't easily swap a fake without importing
// the SDK. The tests below focus on the behaviour the starter is
// responsible for that DOESN'T depend on the temporal client itself:
//
//   - flag-off bypasses dispatch (no error returned)
//   - bad payload (WorkflowID error) is swallowed, message ack'd
//   - flag-lookup error is fail-safe (swallowed, message ack'd)
//   - registered route is exposed via Routes()
//
// Full dispatch coverage (REJECT_DUPLICATE etc.) lives in the
// integration test against a real Temporal cluster (Phase 0.C.7).
// ----------------------------------------------------------------------

func TestStarter_RoutesExposesRegisteredRoutes(t *testing.T) {
	s := New(nil, newFakeBus(), &fakeFlags{enabled: map[string]bool{}}, nil, fakeLogger{})
	s.Register(WorkflowRoute{
		EventType:    "rental.lease.activated",
		WorkflowType: "ActivationWorkflow",
		TaskQueue:    "lease-activation-task-queue",
		WorkflowID:   func(domain.DomainEvent) (string, error) { return "x", nil },
	})
	routes := s.Routes()
	require.Len(t, routes, 1)
	assert.Equal(t, "rental.lease.activated", routes[0].EventType)
}

func TestStarter_StartSubscribesEachRouteOnce(t *testing.T) {
	bus := newFakeBus()
	s := New(nil, bus, &fakeFlags{enabled: map[string]bool{}}, nil, fakeLogger{})
	s.Register(WorkflowRoute{
		EventType:    "rental.lease.activated",
		WorkflowType: "X",
		TaskQueue:    "q",
		WorkflowID:   func(domain.DomainEvent) (string, error) { return "x", nil },
	})
	require.NoError(t, s.Start(context.Background()))

	bus.mu.Lock()
	_, ok := bus.handlers["rental.lease.activated"]
	bus.mu.Unlock()
	assert.True(t, ok, "subscription must land on the bus")

	// Idempotent — second Start is a no-op.
	require.NoError(t, s.Start(context.Background()))
}

func TestRouteHandler_FlagOffAcksWithoutDispatch(t *testing.T) {
	flags := &fakeFlags{enabled: map[string]bool{}} // empty → all tenants disabled
	h := &routeHandler{
		flags:  flags,
		logger: fakeLogger{},
		route: WorkflowRoute{
			EventType:  "rental.lease.activated",
			WorkflowID: func(domain.DomainEvent) (string, error) {
				t.Fatal("WorkflowID must not be called when flag is off")
				return "", nil
			},
		},
		ctx: context.Background(),
	}

	err := h.Handle(context.Background(), newStubEvent())
	assert.NoError(t, err, "flag-off path must ACK (return nil) so JetStream doesn't redeliver")
	assert.Equal(t, int32(1), atomic.LoadInt32(&flags.calls))
}

func TestRouteHandler_FlagLookupErrorFailSafe(t *testing.T) {
	flags := &fakeFlags{err: errors.New("repo down")}
	h := &routeHandler{
		flags:  flags,
		logger: fakeLogger{},
		route: WorkflowRoute{
			EventType:  "rental.lease.activated",
			WorkflowID: func(domain.DomainEvent) (string, error) {
				t.Fatal("WorkflowID must not be called when flag lookup errors")
				return "", nil
			},
		},
		ctx: context.Background(),
	}

	err := h.Handle(context.Background(), newStubEvent())
	assert.NoError(t, err, "flag lookup error must be fail-safe: existing handlers cover, ACK")
}

func TestRouteHandler_BadWorkflowIDIsSwallowed(t *testing.T) {
	ev := newStubEvent()
	flags := &fakeFlags{enabled: map[string]bool{ev.tenantID.String(): true}}
	h := &routeHandler{
		flags:  flags,
		logger: fakeLogger{},
		route: WorkflowRoute{
			EventType:  "rental.lease.activated",
			WorkflowID: func(domain.DomainEvent) (string, error) { return "", errors.New("bad payload") },
		},
		ctx: context.Background(),
	}

	err := h.Handle(context.Background(), ev)
	assert.NoError(t, err, "bad payload must ACK so we don't redeliver-loop on a permanent error")
}

// stubKill returns whatever value the test sets it to. Mirrors the
// env-var-backed envKillSwitch in cmd/api/bootstrap/modules/temporal.go.
type stubKill struct{ tripped bool }

func (s stubKill) IsGloballyDisabled() bool { return s.tripped }

func TestRouteHandler_GlobalKillSwitchShortCircuitsBeforeTenantLookup(t *testing.T) {
	// Sentinel flag provider that fails the test if it's ever called —
	// the kill switch must short-circuit BEFORE the per-tenant lookup
	// so a failing tenant repo can't cause a thundering herd while the
	// cluster is supposed to be muted.
	flags := &fakeFlags{
		err: errors.New("if you see this, the kill switch didn't short-circuit"),
	}
	h := &routeHandler{
		flags:  flags,
		kill:   stubKill{tripped: true},
		logger: fakeLogger{},
		route: WorkflowRoute{
			EventType:  "rental.lease.activated",
			WorkflowID: func(domain.DomainEvent) (string, error) {
				t.Fatal("WorkflowID must not be called while the kill switch is engaged")
				return "", nil
			},
		},
		ctx: context.Background(),
	}

	err := h.Handle(context.Background(), newStubEvent())
	assert.NoError(t, err, "kill-switch path must ACK so JetStream doesn't redeliver-loop")
	assert.Equal(t, int32(0), atomic.LoadInt32(&flags.calls),
		"per-tenant flag lookup must NOT happen when the kill switch is engaged")
}

func TestRouteHandler_KillSwitchOff_PerTenantPathStillRuns(t *testing.T) {
	ev := newStubEvent()
	flags := &fakeFlags{enabled: map[string]bool{ev.tenantID.String(): false}}
	h := &routeHandler{
		flags:  flags,
		kill:   stubKill{tripped: false},
		logger: fakeLogger{},
		route: WorkflowRoute{
			EventType:  "rental.lease.activated",
			WorkflowID: func(domain.DomainEvent) (string, error) {
				t.Fatal("WorkflowID must not be called when the tenant flag is off")
				return "", nil
			},
		},
		ctx: context.Background(),
	}

	err := h.Handle(context.Background(), ev)
	assert.NoError(t, err)
	assert.Equal(t, int32(1), atomic.LoadInt32(&flags.calls),
		"kill-switch off means we evaluate the per-tenant flag")
}

func TestIsDuplicateWorkflowErr(t *testing.T) {
	assert.False(t, isDuplicateWorkflowErr(nil))
	assert.False(t, isDuplicateWorkflowErr(errors.New("some other error")))
	assert.True(t, isDuplicateWorkflowErr(errors.New("workflow execution already started")))
	assert.True(t, isDuplicateWorkflowErr(errors.New("WorkflowExecutionAlreadyStartedError: workflow execution already started")))
}

func TestIsWorkflowNotFoundErr(t *testing.T) {
	assert.False(t, isWorkflowNotFoundErr(nil))
	assert.False(t, isWorkflowNotFoundErr(errors.New("some other error")))
	assert.True(t, isWorkflowNotFoundErr(errors.New("workflow not found")))
	assert.True(t, isWorkflowNotFoundErr(errors.New("EntityNotExistsError: not found")))
	assert.True(t, isWorkflowNotFoundErr(errors.New("sql: no rows in result set")))
}

func TestWorkflowRoute_IsSignalRoute(t *testing.T) {
	assert.False(t, WorkflowRoute{}.IsSignalRoute(),
		"empty SignalName means start a workflow")
	assert.True(t, WorkflowRoute{SignalName: "paid"}.IsSignalRoute(),
		"non-empty SignalName means signal an existing workflow")
}

func TestSanitizeForName(t *testing.T) {
	assert.Equal(t, "rental_lease_activated", sanitizeForName("rental.lease.activated"))
	assert.Equal(t, "rental_lease_all", sanitizeForName("rental.lease.*"))
	assert.Equal(t, "rental_lease_multi", sanitizeForName("rental.lease.>"))
}

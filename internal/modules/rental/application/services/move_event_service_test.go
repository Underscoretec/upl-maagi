package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeMoveRepo is a minimal MoveEventRepository for the activation-hook test. It
// returns a configurable move event from FindByID and no-ops the rest.
type fakeMoveRepo struct {
	event *domain.MoveEvent
}

func (f *fakeMoveRepo) Create(context.Context, *domain.MoveEvent) error { return nil }
func (f *fakeMoveRepo) FindByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.MoveEvent, error) {
	return f.event, nil
}
func (f *fakeMoveRepo) List(context.Context, sharedDomain.ID, domain.MoveEventFilter) ([]*domain.MoveEvent, int64, error) {
	return nil, 0, nil
}
func (f *fakeMoveRepo) Summary(context.Context, sharedDomain.ID) (domain.MoveEventSummary, error) {
	return domain.MoveEventSummary{}, nil
}
func (f *fakeMoveRepo) Update(context.Context, *domain.MoveEvent) error { return nil }
func (f *fakeMoveRepo) SaveConditionReport(context.Context, *domain.ConditionReport) error {
	return nil
}
func (f *fakeMoveRepo) GetConditionReports(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.ConditionReport, error) {
	return nil, nil
}
func (f *fakeMoveRepo) UpsertConditionReportSignature(context.Context, *domain.ConditionReportSignature) error {
	return nil
}
func (f *fakeMoveRepo) AddMeterReading(context.Context, *domain.MeterReading) error { return nil }
func (f *fakeMoveRepo) GetMeterReadings(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.MeterReading, error) {
	return nil, nil
}
func (f *fakeMoveRepo) AddKeyCustody(context.Context, *domain.KeyCustody) error { return nil }
func (f *fakeMoveRepo) GetKeyCustody(context.Context, sharedDomain.ID, sharedDomain.ID) ([]*domain.KeyCustody, error) {
	return nil, nil
}

// fakeActivator records ActivateLease calls and returns a configurable error.
type fakeActivator struct {
	calls int
	err   error
}

func (f *fakeActivator) ActivateLease(_ context.Context, _, _, _ sharedDomain.ID) (*LeaseResponse, error) {
	f.calls++
	return nil, f.err
}

func (f *fakeActivator) GetLease(_ context.Context, _, _ sharedDomain.ID) (*LeaseResponse, error) {
	return nil, nil
}

// fakeLeaseGW returns a lease owned by a configurable renter (for ownership tests).
type fakeLeaseGW struct{ renterID *sharedDomain.ID }

func (f fakeLeaseGW) ActivateLease(_ context.Context, _, _, _ sharedDomain.ID) (*LeaseResponse, error) {
	return nil, nil
}
func (f fakeLeaseGW) GetLease(_ context.Context, _, _ sharedDomain.ID) (*LeaseResponse, error) {
	return &LeaseResponse{Lease: &domain.Lease{RenterID: f.renterID}}, nil
}

func TestGetForRenter_OwnershipEnforced(t *testing.T) {
	owner := sharedDomain.NewID()
	other := sharedDomain.NewID()
	repo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionOut)}
	svc := NewMoveEventService(repo).WithLeaseActivator(fakeLeaseGW{renterID: &owner}, nil)

	// The owning renter can load it.
	if _, err := svc.GetForRenter(context.Background(), sharedDomain.NewID(), owner, sharedDomain.NewID().String()); err != nil {
		t.Fatalf("owner should access own move event: %v", err)
	}
	// A different renter is forbidden.
	_, err := svc.GetForRenter(context.Background(), sharedDomain.NewID(), other, sharedDomain.NewID().String())
	if !errors.Is(err, ErrMoveEventForbidden) {
		t.Fatalf("expected ErrMoveEventForbidden for a non-owning renter, got %v", err)
	}
}

// fakePublisher records published events.
type fakePublisher struct{ events []sharedDomain.DomainEvent }

func (f *fakePublisher) PublishEvent(_ context.Context, e sharedDomain.DomainEvent) error {
	f.events = append(f.events, e)
	return nil
}

func inProgressMove(t *testing.T, dir domain.MoveDirection) *domain.MoveEvent {
	t.Helper()
	m, err := domain.NewMoveEvent(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), dir, nil, nil, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Start(sharedDomain.NewID(), time.Now()); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestUpdate_MoveInComplete_TriggersActivation(t *testing.T) {
	repo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionIn)}
	act := &fakeActivator{}
	svc := NewMoveEventService(repo).WithLeaseActivator(act, nil)

	_, err := svc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "complete"})
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if act.calls != 1 {
		t.Fatalf("expected 1 activation call on move-in complete, got %d", act.calls)
	}
}

func TestUpdate_MoveInComplete_ActivationErrorIsBestEffort(t *testing.T) {
	repo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionIn)}
	act := &fakeActivator{err: errors.New("lease not activatable")}
	svc := NewMoveEventService(repo).WithLeaseActivator(act, nil) // nil logger is safe

	resp, err := svc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "complete"})
	if err != nil {
		t.Fatalf("activation error must not fail the handover complete: %v", err)
	}
	if resp.Status != string(domain.MoveStatusCompleted) {
		t.Fatalf("handover should be completed, got %s", resp.Status)
	}
	if act.calls != 1 {
		t.Fatalf("expected the activation attempt, got %d calls", act.calls)
	}
}

func TestUpdate_Complete_PublishesHandoverEvent(t *testing.T) {
	// Move-in complete → TenantMoveInEvent.
	inRepo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionIn)}
	inPub := &fakePublisher{}
	inSvc := NewMoveEventService(inRepo).WithLeaseActivator(&fakeActivator{}, nil).WithEventPublisher(inPub)
	if _, err := inSvc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "complete"}); err != nil {
		t.Fatalf("complete move-in: %v", err)
	}
	if len(inPub.events) != 1 || inPub.events[0].GetEventType() != "rental.tenant.move_in" {
		t.Fatalf("expected one move_in event, got %+v", inPub.events)
	}

	// Move-out complete → TenantMoveOutEvent.
	outRepo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionOut)}
	outPub := &fakePublisher{}
	outSvc := NewMoveEventService(outRepo).WithEventPublisher(outPub)
	if _, err := outSvc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "complete"}); err != nil {
		t.Fatalf("complete move-out: %v", err)
	}
	if len(outPub.events) != 1 || outPub.events[0].GetEventType() != "rental.tenant.move_out" {
		t.Fatalf("expected one move_out event, got %+v", outPub.events)
	}

	// No publish on a non-complete action.
	stRepo := &fakeMoveRepo{event: newScheduledMove(t)}
	stPub := &fakePublisher{}
	stSvc := NewMoveEventService(stRepo).WithEventPublisher(stPub)
	if _, err := stSvc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "start"}); err != nil {
		t.Fatalf("start: %v", err)
	}
	if len(stPub.events) != 0 {
		t.Fatalf("start must not publish a handover event, got %d", len(stPub.events))
	}
}

func newScheduledMove(t *testing.T) *domain.MoveEvent {
	t.Helper()
	m, err := domain.NewMoveEvent(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), domain.MoveDirectionIn, nil, nil, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestUpdate_MoveOutComplete_DoesNotActivate(t *testing.T) {
	repo := &fakeMoveRepo{event: inProgressMove(t, domain.MoveDirectionOut)}
	act := &fakeActivator{}
	svc := NewMoveEventService(repo).WithLeaseActivator(act, nil)

	if _, err := svc.Update(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID().String(), UpdateMoveEventRequest{Action: "complete"}); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if act.calls != 0 {
		t.Fatalf("move-out complete must not trigger activation, got %d calls", act.calls)
	}
}

func TestToMoveEventResponse_RenterSalutation(t *testing.T) {
	person := &domain.MoveEvent{RenterName: "Awa Diop", RenterSalutation: "mrs"}
	if got := toMoveEventResponse(person).RenterSalutation; got != "mrs" {
		t.Fatalf("person title = %q, want mrs", got)
	}
	company := &domain.MoveEvent{RenterName: "Acme SA"}
	if got := toMoveEventResponse(company).RenterSalutation; got != "" {
		t.Fatalf("company title = %q, want empty", got)
	}
	if got := entryEventSalutation(person); got != "mrs" {
		t.Fatalf("entryEventSalutation = %q", got)
	}
	if got := entryEventSalutation(nil); got != "" {
		t.Fatalf("entryEventSalutation(nil) = %q", got)
	}
}

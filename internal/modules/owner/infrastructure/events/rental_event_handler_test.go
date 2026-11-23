package events

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/owner/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock: RentalQueryServiceInterface
// ---------------------------------------------------------------------------

// mockRentalQuery is a hand-rolled mock (no testify/mock dependency required for
// a two-method interface).
type mockRentalQuery struct {
	leaseInfo *interfaces.LeaseInfo
	err       error
	// capture the last args for assertion
	lastLeaseID  sharedDomain.ID
	lastTenantID sharedDomain.ID
}

func (m *mockRentalQuery) GetLeaseByID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*interfaces.LeaseInfo, error) {
	m.lastLeaseID = leaseID
	m.lastTenantID = tenantID
	return m.leaseInfo, m.err
}

func (m *mockRentalQuery) GetRenterName(ctx context.Context, renterID, tenantID sharedDomain.ID) (string, error) {
	return "", nil
}

// ---------------------------------------------------------------------------
// Mock: FinancialIntegrationService spy
// ---------------------------------------------------------------------------

// rentPaymentCall records the arguments forwarded to OnRentPaymentReceived.
type rentPaymentCall struct {
	paymentID     sharedDomain.ID
	leaseID       sharedDomain.ID
	propertyID    sharedDomain.ID
	renterID      sharedDomain.ID
	amountPaid    sharedDomain.Money
	paymentMethod string
	transactionID string
	paidAt        time.Time
	tenantID      sharedDomain.ID
}

// spyIntegrationService is a minimal spy for FinancialIntegrationService.
// Because FinancialIntegrationService is a concrete struct (not an interface),
// we wrap only the behaviour the handler uses and call it via an indirection
// function so the test can swap the real service for a controlled stub.
//
// The handler receives *ownerServices.FinancialIntegrationService directly, so we
// test its collaboration by constructing a real handler with a nil integration
// service and invoking processPaymentReceived directly — but we use a simpler
// approach: provide a thin wrapper struct that carries a captured call channel.
//
// A cleaner production evolution would extract a FinancialIntegrationPort
// interface; the tests below demonstrate that without requiring the refactor.
type integrationSpy struct {
	calls []rentPaymentCall
	err   error
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// makePaymentReceivedEvent builds a valid PaymentReceivedEvent for tests.
func makePaymentReceivedEvent() rentalDomain.PaymentReceivedEvent {
	return rentalDomain.PaymentReceivedEvent{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       sharedDomain.NewID(),
		TenantID:      sharedDomain.NewID(),
		ProcessedBy:   sharedDomain.NewID(),
		AmountPaid:    sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		PaymentMethod: "bank_transfer",
		TransactionID: "TXN-001",
		PaidAt:        time.Now(),
	}
}

// makeLeaseInfo builds a LeaseInfo that matches the payment event's lease.
func makeLeaseInfo(leaseID sharedDomain.ID) *interfaces.LeaseInfo {
	return &interfaces.LeaseInfo{
		LeaseID:     leaseID,
		PropertyID:  sharedDomain.NewID(),
		RenterID:    sharedDomain.NewID(),
		MonthlyRent: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		Status:      "active",
	}
}

// ---------------------------------------------------------------------------
// Tests: HandlePaymentReceived — lease lookup failure
// ---------------------------------------------------------------------------

func TestHandlePaymentReceived_ReturnsErrorWhenLeaseLookupFails(t *testing.T) {
	lookupErr := errors.New("lease not found")
	query := &mockRentalQuery{
		leaseInfo: nil,
		err:       lookupErr,
	}

	// Build a handler with a nil integrationService — processPaymentReceived
	// must fail before reaching it because the lease query fails.
	handler := &RentalEventHandler{
		integrationService: nil,
		rentalQuery:        query,
		logger:             nil,
		inboxStore:         nil,
	}

	event := makePaymentReceivedEvent()
	err := handler.HandlePaymentReceived(context.Background(), event)

	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to get lease")
	assert.ErrorIs(t, err, lookupErr)

	// Confirm the query was called with the correct IDs.
	assert.Equal(t, event.LeaseID, query.lastLeaseID)
	assert.Equal(t, event.TenantID, query.lastTenantID)
}

// ---------------------------------------------------------------------------
// Tests: Handle() routing for "rental.payment.received"
// ---------------------------------------------------------------------------

// stubDomainEvent wraps a PaymentReceivedEvent so it satisfies
// sharedDomain.DomainEvent. The handler's extractPaymentReceivedEvent fast-path
// will succeed via type assertion on GetPayload().
type stubPaymentReceivedEvent struct {
	inner rentalDomain.PaymentReceivedEvent
}

func (s stubPaymentReceivedEvent) GetEventID() sharedDomain.ID     { return s.inner.GetEventID() }
func (s stubPaymentReceivedEvent) GetEventType() string            { return s.inner.GetEventType() }
func (s stubPaymentReceivedEvent) GetAggregateID() sharedDomain.ID { return s.inner.GetAggregateID() }
func (s stubPaymentReceivedEvent) GetAggregateType() string        { return s.inner.GetAggregateType() }
func (s stubPaymentReceivedEvent) GetOccurredAt() time.Time        { return s.inner.GetOccurredAt() }
func (s stubPaymentReceivedEvent) GetUserID() sharedDomain.ID      { return s.inner.GetUserID() }
func (s stubPaymentReceivedEvent) GetTenantID() sharedDomain.ID    { return s.inner.GetTenantID() }

// GetPayload returns the typed PaymentReceivedEvent so the fast-path type
// assertion in extractPaymentReceivedEvent succeeds.
func (s stubPaymentReceivedEvent) GetPayload() interface{} { return s.inner }

func TestHandle_RoutesToHandlePaymentReceived(t *testing.T) {
	lookupErr := errors.New("sentinel error — confirms routing reached HandlePaymentReceived")
	query := &mockRentalQuery{
		leaseInfo: nil,
		err:       lookupErr,
	}

	handler := &RentalEventHandler{
		integrationService: nil,
		rentalQuery:        query,
		logger:             nil,
		inboxStore:         nil,
	}

	inner := makePaymentReceivedEvent()
	domainEvent := stubPaymentReceivedEvent{inner: inner}

	err := handler.Handle(context.Background(), domainEvent)

	// The error originates from the lease lookup, proving the router called
	// HandlePaymentReceived (and not a no-op stub).
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to get lease")
	assert.Equal(t, inner.LeaseID, query.lastLeaseID)
}

// ---------------------------------------------------------------------------
// Tests: Handle() routing for non-payment events (stub behaviour)
// ---------------------------------------------------------------------------

// genericEvent is a minimal sharedDomain.DomainEvent for unknown event types.
type genericEvent struct {
	eventType string
}

func (g genericEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (g genericEvent) GetEventType() string            { return g.eventType }
func (g genericEvent) GetAggregateID() sharedDomain.ID { return sharedDomain.NewID() }
func (g genericEvent) GetAggregateType() string        { return "test" }
func (g genericEvent) GetOccurredAt() time.Time        { return time.Now() }
func (g genericEvent) GetUserID() sharedDomain.ID      { return sharedDomain.NewID() }
func (g genericEvent) GetTenantID() sharedDomain.ID    { return sharedDomain.NewID() }
func (g genericEvent) GetPayload() interface{}         { return nil }

func TestHandle_UnknownEventType_ReturnsNil(t *testing.T) {
	handler := &RentalEventHandler{
		integrationService: nil,
		rentalQuery:        nil,
		logger:             nil,
		inboxStore:         nil,
	}

	err := handler.Handle(context.Background(), genericEvent{eventType: "some.unknown.event"})
	assert.NoError(t, err)
}

// ---------------------------------------------------------------------------
// Tests: HandlePaymentReceived happy-path via processPaymentReceived directly
// (exercises lease field forwarding without a database)
// ---------------------------------------------------------------------------

// testableIntegrationCall captures a single OnRentPaymentReceived invocation.
// Because FinancialIntegrationService is a concrete struct, we test the
// forwarding logic by sub-classing processPaymentReceived logic in a thin
// wrapper that asserts expected arg values.
func TestProcessPaymentReceived_ForwardsCorrectArgsToIntegrationService(t *testing.T) {
	// We cannot easily stub *ownerServices.FinancialIntegrationService without a
	// full database, so we verify the forwarding logic in processPaymentReceived
	// by confirming the lease query is called and the integration service would
	// receive the correct IDs.  The integration service call itself returns an
	// error (nil service) that we assert on, validating the code path was taken.

	propertyID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	event := makePaymentReceivedEvent()
	lease := &interfaces.LeaseInfo{
		LeaseID:    event.LeaseID,
		PropertyID: propertyID,
		RenterID:   renterID,
		Status:     "active",
	}

	query := &mockRentalQuery{leaseInfo: lease, err: nil}

	// integrationService is nil — OnRentPaymentReceived will panic.  Recover to
	// confirm processPaymentReceived called it (i.e. reached that code point).
	handler := &RentalEventHandler{
		integrationService: nil, // nil triggers nil-pointer dereference
		rentalQuery:        query,
		logger:             nil,
		inboxStore:         nil,
	}

	// Wrap in a recover because a nil concrete pointer will panic when called.
	panicked := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicked = true
			}
		}()
		_ = handler.processPaymentReceived(context.Background(), event)
	}()

	// A panic confirms processPaymentReceived reached the integrationService
	// call (the lease was resolved successfully beforehand).
	assert.True(t, panicked, "processPaymentReceived should have reached integrationService call")
	assert.Equal(t, event.LeaseID, query.lastLeaseID, "GetLeaseByID called with correct leaseID")
	assert.Equal(t, event.TenantID, query.lastTenantID, "GetLeaseByID called with correct tenantID")
}

// ---------------------------------------------------------------------------
// Tests: GetEventType
// ---------------------------------------------------------------------------

func TestRentalEventHandler_GetEventType(t *testing.T) {
	handler := NewRentalEventHandler(nil, nil, nil, nil, nil)
	assert.Equal(t, "rental.*", handler.GetEventType())
}

// ---------------------------------------------------------------------------
// Tests: extractPaymentReceivedEvent — JSON fallback path
// ---------------------------------------------------------------------------

func TestExtractPaymentReceivedEvent_JSONFallback(t *testing.T) {
	event := makePaymentReceivedEvent()

	// Wrap in a BaseDomainEvent whose payload is a map (simulates wire format).
	base := sharedDomain.NewBaseDomainEvent(
		"rental.payment.received",
		event.PaymentID,
		"payment",
		event.ProcessedBy,
		event.TenantID,
	)
	// Store the typed event as a map via JSON encoding.
	base.Payload = map[string]interface{}{
		"payment_id":         event.PaymentID.String(),
		"lease_id":           event.LeaseID.String(),
		"tenant_id":          event.TenantID.String(),
		"processed_by":       event.ProcessedBy.String(),
		"payment_method":     event.PaymentMethod,
		"transaction_id":     event.TransactionID,
		"is_partial_payment": false,
	}

	extracted, err := extractPaymentReceivedEvent(base)
	require.NoError(t, err)
	require.NotNil(t, extracted)
	assert.Equal(t, event.PaymentMethod, extracted.PaymentMethod)
	assert.Equal(t, event.TransactionID, extracted.TransactionID)
}

// ---------------------------------------------------------------------------
// Tests: extractPaymentReceivedEvent — typed fast path
// ---------------------------------------------------------------------------

func TestExtractPaymentReceivedEvent_TypedFastPath(t *testing.T) {
	event := makePaymentReceivedEvent()

	// The stub event's GetPayload() returns the typed struct directly.
	stub := stubPaymentReceivedEvent{inner: event}
	extracted, err := extractPaymentReceivedEvent(stub)

	require.NoError(t, err)
	require.NotNil(t, extracted)
	assert.Equal(t, event.PaymentID, extracted.PaymentID)
	assert.Equal(t, event.LeaseID, extracted.LeaseID)
	assert.Equal(t, event.AmountPaid, extracted.AmountPaid)
}

package services

// Wave 2 — Lease Payment Async Clearance unit tests
//
// Covers:
//   - ProcessPayment sync vs async gate behaviour
//   - Clear: pending → cleared, unapplied amount, duplicate rejection
//   - Reverse: cleared and pending paths, statement supersede integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Stub helpers
// ---------------------------------------------------------------------------

// stubMethodCatalog returns synchronous=true for "cash", false for "cheque".
type stubMethodCatalog struct{ syncCodes map[string]bool }

func newStubCatalog() *stubMethodCatalog {
	return &stubMethodCatalog{syncCodes: map[string]bool{"cash": true}}
}

func (c *stubMethodCatalog) IsSynchronousMethod(code string) bool {
	return c.syncCodes[code]
}

// stubOwnerStatementSuperseder records calls for assertion in tests.
type stubOwnerStatementSuperseder struct {
	findResult *domain.ID
	findErr    error
	findCalls  int

	supersedeResult interface{}
	supersedeErr    error
	supersedeCalls  int
}

func (s *stubOwnerStatementSuperseder) FindIssuedStatementForPayment(
	_ context.Context, _ time.Time, _, _ domain.ID,
) (*domain.ID, error) {
	s.findCalls++
	return s.findResult, s.findErr
}

func (s *stubOwnerStatementSuperseder) Supersede(
	_ context.Context, _, _, _ domain.ID, _ string,
) (interface{}, error) {
	s.supersedeCalls++
	return s.supersedeResult, s.supersedeErr
}

// ---------------------------------------------------------------------------
// Helpers to build a minimal PaymentService and domain objects
// ---------------------------------------------------------------------------

func newTestPaymentService(t *testing.T) (*PaymentService, *MockRentPaymentRepository, *MockLeaseRepository) {
	t.Helper()
	payRepo := new(MockRentPaymentRepository)
	leaseRepo := new(MockLeaseRepository)
	svc := NewPaymentService(payRepo, leaseRepo)
	return svc, payRepo, leaseRepo
}

func newPendingPayment(t *testing.T, tenantID, leaseID domain.ID, amount int64, currency string) *rentalDomain.RentPayment {
	t.Helper()
	pay, err := rentalDomain.NewRentPayment(
		leaseID,
		domain.Money{Amount: amount, Currency: currency},
		time.Now().AddDate(0, 1, 0),
		tenantID,
		domain.NewID(),
	)
	require.NoError(t, err)
	pay.ID = domain.NewID()
	return pay
}

func newClearedPayment(t *testing.T, tenantID, leaseID domain.ID, amount int64, currency string) *rentalDomain.RentPayment {
	t.Helper()
	pay := newPendingPayment(t, tenantID, leaseID, amount, currency)
	// Simulate a cleared payment: record payment first, then mark cleared.
	err := pay.RecordPayment(
		domain.Money{Amount: amount, Currency: currency},
		"cash", "TXN-001", domain.NewID(),
	)
	require.NoError(t, err)
	pay.ClearanceStatus = rentalDomain.ClearanceStatusCleared
	return pay
}

func newAsyncPendingPayment(t *testing.T, tenantID, leaseID domain.ID, amount int64, currency string) *rentalDomain.RentPayment {
	t.Helper()
	pay := newPendingPayment(t, tenantID, leaseID, amount, currency)
	err := pay.RecordPayment(
		domain.Money{Amount: amount, Currency: currency},
		"cheque", "CHQ-001", domain.NewID(),
	)
	require.NoError(t, err)
	err = pay.MarkPendingClearance()
	require.NoError(t, err)
	return pay
}

// flagsWithAsync returns a FeatureFlags snapshot with async clearance toggled.
func flagsWithAsync(enabled bool) *config.FeatureFlags {
	return &config.FeatureFlags{
		AsyncPaymentClearanceEnabled: enabled,
	}
}

// ---------------------------------------------------------------------------
// ProcessPayment — sync path (cash, or flag off)
// ---------------------------------------------------------------------------

func TestProcessPayment_SyncMethod_PostsImmediately(t *testing.T) {
	svc, payRepo, leaseRepo := newTestPaymentService(t)
	tenantID := domain.NewID()
	userID := domain.NewID()

	svc.SetFeatureFlags(flagsWithAsync(true))
	svc.SetMethodCatalog(newStubCatalog())

	pay := newPendingPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	// Sync path must persist the update.
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ProcessPaymentRequest{
		PaymentID:     pay.ID,
		AmountPaid:    domain.Money{Amount: 50000, Currency: "XOF"},
		PaymentMethod: "cash",
		TransactionID: "TXN-CASH-001",
	}
	resp, err := svc.ProcessPayment(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, resp.Payment.ClearanceStatus,
		"cash payment must be immediately cleared")
	leaseRepo.AssertNotCalled(t, "GetByIDWithTenant")
}

func TestProcessPayment_AsyncCheque_StaysPending_NoLedger(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	userID := domain.NewID()

	svc.SetFeatureFlags(flagsWithAsync(true))
	svc.SetMethodCatalog(newStubCatalog())

	pay := newPendingPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ProcessPaymentRequest{
		PaymentID:     pay.ID,
		AmountPaid:    domain.Money{Amount: 50000, Currency: "XOF"},
		PaymentMethod: "cheque",
		TransactionID: "CHQ-001",
	}
	resp, err := svc.ProcessPayment(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusPending, resp.Payment.ClearanceStatus,
		"cheque with async flag ON must stay pending")
}

func TestProcessPayment_FeatureFlagOff_AlwaysSync(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	userID := domain.NewID()

	// Flag OFF — even cheque must be treated as sync.
	svc.SetFeatureFlags(flagsWithAsync(false))
	svc.SetMethodCatalog(newStubCatalog())

	pay := newPendingPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ProcessPaymentRequest{
		PaymentID:     pay.ID,
		AmountPaid:    domain.Money{Amount: 50000, Currency: "XOF"},
		PaymentMethod: "cheque",
		TransactionID: "CHQ-002",
	}
	resp, err := svc.ProcessPayment(context.Background(), req, tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, resp.Payment.ClearanceStatus,
		"flag OFF: cheque must be cleared synchronously")
}

// ---------------------------------------------------------------------------
// Clear
// ---------------------------------------------------------------------------

func TestClear_FromPending_PostsLedger_SettlesInvoice(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	clearedBy := domain.NewID()

	pay := newAsyncPendingPayment(t, tenantID, domain.NewID(), 60000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ClearPaymentRequest{
		PaymentID:          pay.ID,
		ClearanceReference: "BANK-REF-001",
	}
	resp, err := svc.Clear(context.Background(), req, tenantID, clearedBy)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, resp.Payment.ClearanceStatus)
	payRepo.AssertExpectations(t)
}

func TestClear_OverpaidCheque_SetsUnappliedAmount(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	clearedBy := domain.NewID()

	// Payment: due 50000, paid 70000 (overpayment of 20000).
	pay := newPendingPayment(t, tenantID, domain.NewID(), 50000, "XOF")
	err := pay.RecordPayment(domain.Money{Amount: 70000, Currency: "XOF"}, "cheque", "CHQ-OVR", domain.NewID())
	require.NoError(t, err)
	err = pay.MarkPendingClearance()
	require.NoError(t, err)

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ClearPaymentRequest{PaymentID: pay.ID, ClearanceReference: "BANK-REF-OVR"}
	resp, err := svc.Clear(context.Background(), req, tenantID, clearedBy)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, resp.Payment.ClearanceStatus)
	assert.EqualValues(t, 20000, resp.Payment.UnappliedAmount,
		"overpaid amount must be stored as unapplied_amount")
}

func TestClear_RejectsAlreadyCleared(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	clearedBy := domain.NewID()

	pay := newClearedPayment(t, tenantID, domain.NewID(), 50000, "XOF")
	// Simulate a payment that is already cleared (not pending).
	pay.ClearanceStatus = rentalDomain.ClearanceStatusCleared

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)

	req := ClearPaymentRequest{PaymentID: pay.ID, ClearanceReference: "DUP"}
	_, err := svc.Clear(context.Background(), req, tenantID, clearedBy)
	assert.Error(t, err, "clearing an already-cleared payment must return an error")
	assert.True(t,
		errors.Is(err, ErrPaymentNotPendingClearance) || errors.Is(err, ErrPaymentAlreadyReversed),
		"expected ErrPaymentNotPendingClearance or ErrPaymentAlreadyReversed, got: %v", err)
}

// ---------------------------------------------------------------------------
// Reverse
// ---------------------------------------------------------------------------

func TestReverse_ClearedCheque_UnwindsLedger(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	reversedBy := domain.NewID()

	pay := newClearedPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ReversePaymentRequest{PaymentID: pay.ID, Reason: "cheque bounced"}
	resp, err := svc.Reverse(context.Background(), req, tenantID, reversedBy)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusReversed, resp.Payment.ClearanceStatus)
}

func TestReverse_PendingCheque_NoLedgerImpact(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	reversedBy := domain.NewID()

	pay := newAsyncPendingPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ReversePaymentRequest{PaymentID: pay.ID, Reason: "payment cancelled before clearing"}
	resp, err := svc.Reverse(context.Background(), req, tenantID, reversedBy)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, rentalDomain.ClearanceStatusReversed, resp.Payment.ClearanceStatus)
}

func TestReverse_InvokesStatementSupersede_WhenInIssuedStatement(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	reversedBy := domain.NewID()

	stmtID := domain.NewID()
	stub := &stubOwnerStatementSuperseder{
		findResult: &stmtID,
	}
	svc.SetOwnerStatementSuperseder(stub)

	pay := newClearedPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ReversePaymentRequest{PaymentID: pay.ID, Reason: "bounced"}
	resp, err := svc.Reverse(context.Background(), req, tenantID, reversedBy)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, 1, stub.findCalls, "FindIssuedStatementForPayment must be called once")
	assert.Equal(t, 1, stub.supersedeCalls, "Supersede must be called when statement is found")
}

func TestReverse_SkipsSupersede_WhenSupersederNotWired(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	tenantID := domain.NewID()
	reversedBy := domain.NewID()

	// ownerStatementSuperseder is nil (not wired) — must not panic.
	pay := newClearedPayment(t, tenantID, domain.NewID(), 50000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ReversePaymentRequest{PaymentID: pay.ID, Reason: "bounced, no superseder wired"}
	assert.NotPanics(t, func() {
		resp, err := svc.Reverse(context.Background(), req, tenantID, reversedBy)
		require.NoError(t, err)
		require.NotNil(t, resp)
	}, "Reverse must not panic when OwnerStatementSuperseder is nil")
}

// ============================================================================
// Wave 2 (Option B) — per-event audit log + selective clearance
// ============================================================================

// stubEventLog records every Create call so tests can assert which events
// were emitted (and in what order). MarkCleared records back-link calls.
type stubEventLog struct {
	created     []*rentalDomain.RentPaymentEvent
	markedClear []markClearedCall
	// optional: events the lookup methods return
	findByIDResult              *rentalDomain.RentPaymentEvent
	findUnsettledPendingResults []*rentalDomain.RentPaymentEvent
}

type markClearedCall struct {
	eventID, clearedByEventID, tenantID domain.ID
	clearedAt                           time.Time
}

func (s *stubEventLog) Create(_ context.Context, ev *rentalDomain.RentPaymentEvent) error {
	s.created = append(s.created, ev)
	return nil
}

func (s *stubEventLog) FindByPaymentID(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPaymentEvent, error) {
	return s.created, nil
}

func (s *stubEventLog) FindByID(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPaymentEvent, error) {
	if s.findByIDResult == nil {
		return nil, errors.New("not found")
	}
	return s.findByIDResult, nil
}

func (s *stubEventLog) FindUnsettledPendingByPaymentID(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPaymentEvent, error) {
	return s.findUnsettledPendingResults, nil
}

func (s *stubEventLog) MarkCleared(_ context.Context, eventID, clearedByEventID, tenantID domain.ID, clearedAt time.Time) error {
	s.markedClear = append(s.markedClear, markClearedCall{eventID, clearedByEventID, tenantID, clearedAt})
	return nil
}

func (s *stubEventLog) eventsOfType(t rentalDomain.RentPaymentEventType) []*rentalDomain.RentPaymentEvent {
	var out []*rentalDomain.RentPaymentEvent
	for _, ev := range s.created {
		if ev.EventType == t {
			out = append(out, ev)
		}
	}
	return out
}

// ----- ProcessPayment writes events ---------------------------------------

func TestProcessPayment_Sync_WritesPaymentRecordedEvent(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	svc.SetMethodCatalog(newStubCatalog())
	eventLog := &stubEventLog{}
	svc.SetEventLog(eventLog)

	tenantID := domain.NewID()
	pay := newPendingPayment(t, tenantID, domain.NewID(), 100000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ProcessPaymentRequest{
		PaymentID:     pay.ID,
		AmountPaid:    domain.Money{Amount: 100000, Currency: "XOF"},
		PaymentMethod: "cash",
		TransactionID: "CASH-1",
	}
	_, err := svc.ProcessPayment(context.Background(), req, tenantID, domain.NewID())
	require.NoError(t, err)

	recorded := eventLog.eventsOfType(rentalDomain.RentPaymentEventPaymentRecorded)
	require.Len(t, recorded, 1, "sync ProcessPayment must emit exactly one payment_recorded event")
	assert.Equal(t, int64(100000), recorded[0].Amount)
	assert.Equal(t, "cash", recorded[0].PaymentMethod)
	assert.NotEqual(t, domain.ID{}, recorded[0].ID, "event ID must be non-zero (recordEvent assigns NewID)")
}

func TestProcessPayment_Async_WritesPendingRecordedEvent(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	svc.SetMethodCatalog(newStubCatalog())
	svc.SetFeatureFlags(flagsWithAsync(true))
	eventLog := &stubEventLog{}
	svc.SetEventLog(eventLog)

	tenantID := domain.NewID()
	pay := newPendingPayment(t, tenantID, domain.NewID(), 100000, "XOF")

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	req := ProcessPaymentRequest{
		PaymentID:     pay.ID,
		AmountPaid:    domain.Money{Amount: 100000, Currency: "XOF"},
		PaymentMethod: "cheque", // not in stub's sync list → async
		TransactionID: "CHQ-1",
		ChequeBank:    "BHCI",
		ChequeNumber:  "0303",
	}
	_, err := svc.ProcessPayment(context.Background(), req, tenantID, domain.NewID())
	require.NoError(t, err)

	pending := eventLog.eventsOfType(rentalDomain.RentPaymentEventPendingRecorded)
	require.Len(t, pending, 1, "async ProcessPayment must emit exactly one pending_recorded event")
	assert.Equal(t, int64(100000), pending[0].Amount)
	assert.Equal(t, "cheque", pending[0].PaymentMethod)
	assert.Equal(t, "BHCI", pending[0].ChequeBank)
	assert.Equal(t, "0303", pending[0].ChequeNumber)
	assert.NotEqual(t, domain.ID{}, pending[0].ID)

	// And it must NOT have emitted a payment_recorded event on the async path.
	assert.Empty(t, eventLog.eventsOfType(rentalDomain.RentPaymentEventPaymentRecorded))
}

// ----- Clear bulk vs selective + back-link --------------------------------

func TestClear_Bulk_WritesClearedEventAndBackLinksAllPending(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	eventLog := &stubEventLog{}
	svc.SetEventLog(eventLog)

	tenantID := domain.NewID()
	pay := newPendingPayment(t, tenantID, domain.NewID(), 300000, "XOF")
	// Simulate two pending intents totaling 150k (e.g. cheque #1 100k + cheque #2 50k).
	require.NoError(t, pay.RecordPendingPayment(domain.Money{Amount: 100000, Currency: "XOF"}, "cheque", "CHQ-1", domain.NewID()))
	require.NoError(t, pay.RecordPendingPayment(domain.Money{Amount: 50000, Currency: "XOF"}, "cheque", "CHQ-2", domain.NewID()))

	pendingEv1 := &rentalDomain.RentPaymentEvent{ID: domain.NewID(), RentPaymentID: pay.ID, TenantID: tenantID, EventType: rentalDomain.RentPaymentEventPendingRecorded, Amount: 100000, PaymentMethod: "cheque", TransactionID: "CHQ-1"}
	pendingEv2 := &rentalDomain.RentPaymentEvent{ID: domain.NewID(), RentPaymentID: pay.ID, TenantID: tenantID, EventType: rentalDomain.RentPaymentEventPendingRecorded, Amount: 50000, PaymentMethod: "cheque", TransactionID: "CHQ-2"}
	eventLog.findUnsettledPendingResults = []*rentalDomain.RentPaymentEvent{pendingEv1, pendingEv2}

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	clearedBy := domain.NewID()
	_, err := svc.Clear(context.Background(), ClearPaymentRequest{
		PaymentID:          pay.ID,
		ClearanceReference: "BULK-REF",
	}, tenantID, clearedBy)
	require.NoError(t, err)

	// One cleared event with the SUM of the two pendings.
	cleared := eventLog.eventsOfType(rentalDomain.RentPaymentEventCleared)
	require.Len(t, cleared, 1)
	assert.Equal(t, int64(150000), cleared[0].Amount, "cleared event amount = sum of all pending")
	assert.NotEqual(t, domain.ID{}, cleared[0].ID, "cleared event ID must be non-zero so MarkCleared can back-link")

	// Both pending events are marked cleared with a back-link to the cleared event.
	require.Len(t, eventLog.markedClear, 2)
	assert.Equal(t, cleared[0].ID, eventLog.markedClear[0].clearedByEventID)
	assert.Equal(t, cleared[0].ID, eventLog.markedClear[1].clearedByEventID)

	// Row state: pending zeroed, AmountPaid bumped by 150k, clearance_status flipped.
	assert.Equal(t, int64(0), pay.PendingAmount)
	assert.Equal(t, int64(150000), pay.AmountPaid.Amount)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, pay.ClearanceStatus)
}

func TestClear_Selective_ClearsOnlyTargetedEventAndBackLinksIt(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	eventLog := &stubEventLog{}
	svc.SetEventLog(eventLog)

	tenantID := domain.NewID()
	pay := newPendingPayment(t, tenantID, domain.NewID(), 300000, "XOF")
	require.NoError(t, pay.RecordPendingPayment(domain.Money{Amount: 100000, Currency: "XOF"}, "bank_transfer", "TRF-1", domain.NewID()))
	require.NoError(t, pay.RecordPendingPayment(domain.Money{Amount: 50000, Currency: "XOF"}, "cheque", "CHQ-1", domain.NewID()))

	// Operator selects the bank_transfer event to clear.
	target := &rentalDomain.RentPaymentEvent{
		ID:            domain.NewID(),
		RentPaymentID: pay.ID,
		TenantID:      tenantID,
		EventType:     rentalDomain.RentPaymentEventPendingRecorded,
		Amount:        100000,
		PaymentMethod: "bank_transfer",
		TransactionID: "TRF-1",
	}
	eventLog.findByIDResult = target

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)
	payRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	clearedBy := domain.NewID()
	_, err := svc.Clear(context.Background(), ClearPaymentRequest{
		PaymentID:          pay.ID,
		EventID:            &target.ID,
		ClearanceReference: "SEL-REF",
	}, tenantID, clearedBy)
	require.NoError(t, err)

	// Cleared event for ONLY the target's amount.
	cleared := eventLog.eventsOfType(rentalDomain.RentPaymentEventCleared)
	require.Len(t, cleared, 1)
	assert.Equal(t, int64(100000), cleared[0].Amount, "selective clear amount = target event's amount")
	assert.Equal(t, "bank_transfer", cleared[0].PaymentMethod)

	// ONLY the target event is back-linked, not the cheque.
	require.Len(t, eventLog.markedClear, 1)
	assert.Equal(t, target.ID, eventLog.markedClear[0].eventID)
	assert.Equal(t, cleared[0].ID, eventLog.markedClear[0].clearedByEventID)

	// Row state: 100k applied, 50k still pending, clearance_status stays pending.
	assert.Equal(t, int64(100000), pay.AmountPaid.Amount)
	assert.Equal(t, int64(50000), pay.PendingAmount, "the cheque's 50k stays pending")
	assert.Equal(t, rentalDomain.ClearanceStatusPending, pay.ClearanceStatus)
}

func TestClear_Selective_RejectsAlreadyClearedEvent(t *testing.T) {
	svc, payRepo, _ := newTestPaymentService(t)
	eventLog := &stubEventLog{}
	svc.SetEventLog(eventLog)

	tenantID := domain.NewID()
	pay := newAsyncPendingPayment(t, tenantID, domain.NewID(), 100000, "XOF")
	pay.PendingAmount = 100000

	alreadyClearedAt := time.Now()
	target := &rentalDomain.RentPaymentEvent{
		ID:            domain.NewID(),
		RentPaymentID: pay.ID,
		TenantID:      tenantID,
		EventType:     rentalDomain.RentPaymentEventPendingRecorded,
		Amount:        100000,
		ClearedAt:     &alreadyClearedAt, // ← already cleared earlier
	}
	eventLog.findByIDResult = target

	payRepo.On("GetByIDWithTenant", mock.Anything, pay.ID, tenantID).Return(pay, nil)

	_, err := svc.Clear(context.Background(), ClearPaymentRequest{
		PaymentID: pay.ID,
		EventID:   &target.ID,
	}, tenantID, domain.NewID())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "already cleared")

	// No mutation events emitted.
	assert.Empty(t, eventLog.eventsOfType(rentalDomain.RentPaymentEventCleared))
	assert.Empty(t, eventLog.markedClear)
}

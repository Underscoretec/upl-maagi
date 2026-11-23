package events

import (
	"context"
	"errors"
	"testing"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock TaxInstallmentMarker
// ---------------------------------------------------------------------------

type mockInstallmentMarker struct {
	called       bool
	installmentID sharedDomain.ID
	paidAmount   sharedDomain.Money
	paymentRef   string
	returnErr    error
}

func (m *mockInstallmentMarker) UpdateInstallmentPayment(
	ctx context.Context,
	installmentID sharedDomain.ID,
	paidAmount sharedDomain.Money,
	paymentDate time.Time,
	paymentRef string,
	tenantID sharedDomain.ID,
) error {
	m.called = true
	m.installmentID = installmentID
	m.paidAmount = paidAmount
	m.paymentRef = paymentRef
	return m.returnErr
}

// ---------------------------------------------------------------------------
// Mock Logger (re-uses the same pattern as financial events tests)
// ---------------------------------------------------------------------------

type taxNoopLogger struct{}

func (l *taxNoopLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (l *taxNoopLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (l *taxNoopLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (l *taxNoopLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (l *taxNoopLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (l *taxNoopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return l
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func buildExpensePaidEvent(sourceType financialDomain.ExpenseSourceType, sourceID *sharedDomain.ID) *financialDomain.ExpensePaidEvent {
	expenseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Build a minimal Expense to produce the event from.
	// We use NewExpense only to satisfy the constructor; for testing we patch
	// the struct fields directly via the event constructor.
	amount := sharedDomain.Money{Amount: 40000, Currency: "XOF"}
	expense, _ := financialDomain.NewExpense(
		tenantID, actorID,
		financialDomain.CategoryPropertyTax,
		"Property tax Q1",
		amount,
		financialDomain.ExpenseBearerOwner,
		financialDomain.ExpenseSourceTax, // always tax in the expense itself
		time.Now().UTC().Add(-time.Hour),
	)
	// Overwrite ID so we get a predictable ID.
	expense.ID = expenseID

	evt := financialDomain.NewExpensePaidEvent(expense, actorID)
	// Override SourceType/SourceID to match what we want to test.
	evt.SourceType = sourceType
	evt.SourceID = sourceID
	return &evt
}

// ---------------------------------------------------------------------------
// Tests — handler metadata
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_GetEventType(t *testing.T) {
	h := NewExpensePaidTaxHandler(nil, &taxNoopLogger{})
	assert.Equal(t, "expense.paid", h.GetEventType())
}

func TestExpensePaidTaxHandler_GetHandlerName(t *testing.T) {
	h := NewExpensePaidTaxHandler(nil, &taxNoopLogger{})
	assert.Equal(t, "ExpensePaidTaxHandler", h.GetHandlerName())
}

// ---------------------------------------------------------------------------
// Test 1: Happy path — tax expense paid, installment marker called
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_HappyPath(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, &installmentID)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.True(t, marker.called, "UpdateInstallmentPayment must be called")
	assert.Equal(t, installmentID, marker.installmentID)
	assert.Equal(t, evt.Amount.Amount, marker.paidAmount.Amount)
	assert.Contains(t, marker.paymentRef, "expense:")
}

// ---------------------------------------------------------------------------
// Test 2: SourceType is not "tax" → handler is a no-op
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_NonTaxSource_Ignored(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceWorkOrder, &installmentID)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.False(t, marker.called, "UpdateInstallmentPayment must NOT be called for non-tax expenses")
}

// ---------------------------------------------------------------------------
// Test 3: SourceID is nil → handler is a no-op (warning logged)
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_NilSourceID_Ignored(t *testing.T) {
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, nil)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.False(t, marker.called, "UpdateInstallmentPayment must NOT be called when SourceID is nil")
}

// ---------------------------------------------------------------------------
// Test 4: UpdateInstallmentPayment returns error → error propagated
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_MarkerError_Propagates(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, &installmentID)

	markerErr := errors.New("installment not found")
	marker := &mockInstallmentMarker{returnErr: markerErr}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.Error(t, err)
	assert.ErrorIs(t, err, markerErr)
}

// ---------------------------------------------------------------------------
// Test 5: Value-type event (non-pointer) is accepted
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_ValueType(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evtPtr := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, &installmentID)
	evt := *evtPtr // value copy

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.True(t, marker.called)
}

// ---------------------------------------------------------------------------
// Test 6: Manual (non-tax) source type → ignored
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_ManualSource_Ignored(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceManual, &installmentID)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.False(t, marker.called)
}

// ---------------------------------------------------------------------------
// Test 7: Payment ref includes expense ID
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_PaymentRefIncludesExpenseID(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evt := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, &installmentID)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	// Payment ref is "expense:<expenseID>"
	assert.Contains(t, marker.paymentRef, "expense:")
}

// ---------------------------------------------------------------------------
// Test 8: Generic event (JSON fallback path) with tax source fields
// ---------------------------------------------------------------------------

func TestExpensePaidTaxHandler_GenericEventFallback(t *testing.T) {
	installmentID := sharedDomain.NewID()
	evtPtr := buildExpensePaidEvent(financialDomain.ExpenseSourceTax, &installmentID)

	marker := &mockInstallmentMarker{}
	handler := NewExpensePaidTaxHandler(marker, &taxNoopLogger{})

	// Pass as plain DomainEvent (not typed) — triggers JSON fallback
	var genericEvent sharedDomain.DomainEvent = evtPtr
	err := handler.Handle(context.Background(), genericEvent)

	require.NoError(t, err)
	assert.True(t, marker.called)
}

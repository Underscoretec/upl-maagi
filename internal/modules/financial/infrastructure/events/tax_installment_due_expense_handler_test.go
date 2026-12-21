package events

import (
	"context"
	"errors"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Extended mock for tax tests — tracks List calls and returns configurable data
// ---------------------------------------------------------------------------

type mockExpenseServiceForTax struct {
	mockExpenseService // embed base mock
	listResult         []*financialDomain.Expense
	listErr            error
	listCalledWith     financialDomain.ExpenseFilter
}

func (m *mockExpenseServiceForTax) List(ctx context.Context, tenantID sharedDomain.ID, filter financialDomain.ExpenseFilter, page, limit int) ([]*financialDomain.Expense, int64, error) {
	m.listCalledWith = filter
	return m.listResult, int64(len(m.listResult)), m.listErr
}

func (m *mockExpenseServiceForTax) Create(ctx context.Context, req financialServices.CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	m.createCalled = true
	m.createReq = req
	return m.createResult, m.createErr
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func buildInstallmentDueEvent(amount sharedDomain.Money, ownerID, propertyID *sharedDomain.ID) taxDomain.TaxInstallmentDueEvent {
	installmentID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	return taxDomain.NewTaxInstallmentDueEvent(
		installmentID, taxAccountID, tenantID, userID,
		propertyID, ownerID,
		amount,
		time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
		2026, 1,
		"Direction Générale des Impôts",
		"Taxe foncière Q1",
	)
}

func makeExpenseResultForTax(tenantID, actorID sharedDomain.ID) *financialDomain.Expense {
	cost := sharedDomain.Money{Amount: 50000, Currency: "XOF"}
	exp, _ := financialDomain.NewExpense(
		tenantID, actorID,
		financialDomain.CategoryPropertyTax,
		"Property tax installment",
		cost,
		financialDomain.ExpenseBearerOwner,
		financialDomain.ExpenseSourceTax,
		time.Now().UTC().Add(-time.Hour),
	)
	return exp
}

// ---------------------------------------------------------------------------
// Tests — handler metadata
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_GetEventType(t *testing.T) {
	h := NewTaxInstallmentDueExpenseHandler(nil, &noopLogger{})
	assert.Equal(t, taxDomain.EventTypeTaxInstallmentDue, h.GetEventType())
}

func TestTaxInstallmentDueExpenseHandler_GetHandlerName(t *testing.T) {
	h := NewTaxInstallmentDueExpenseHandler(nil, &noopLogger{})
	assert.Equal(t, "TaxInstallmentDueExpenseHandler", h.GetHandlerName())
}

// ---------------------------------------------------------------------------
// Test 1: Happy path — all fields set, expense is created
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_HappyPath(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 75000, Currency: "XOF"}

	evt := buildInstallmentDueEvent(amount, &ownerID, &propertyID)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{}, // no existing
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled, "Create must be called")
	assert.Equal(t, financialDomain.CategoryPropertyTax, mockSvc.createReq.Category)
	assert.Equal(t, financialDomain.ExpenseBearerOwner, mockSvc.createReq.BearerType)
	assert.Equal(t, financialDomain.ExpenseSourceTax, mockSvc.createReq.SourceType)
	assert.NotNil(t, mockSvc.createReq.SourceID, "SourceID must be the installment ID")
	assert.Equal(t, evt.InstallmentID, *mockSvc.createReq.SourceID)
	assert.Equal(t, amount.Amount, mockSvc.createReq.Amount.Amount)
	assert.NotNil(t, mockSvc.createReq.BearerID, "BearerID must be set from OwnerID")
	assert.Equal(t, ownerID, *mockSvc.createReq.BearerID)
	assert.NotNil(t, mockSvc.createReq.PropertyID)
	assert.Equal(t, propertyID, *mockSvc.createReq.PropertyID)
	assert.Contains(t, mockSvc.createReq.Description, "Property tax — ")
}

// ---------------------------------------------------------------------------
// Test 2: Missing amount (zero) → skip with no Create call
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_ZeroAmount_Skips(t *testing.T) {
	ownerID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 0, Currency: "XOF"}
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.False(t, mockSvc.createCalled, "Create must NOT be called for zero amount")
}

// ---------------------------------------------------------------------------
// Test 3: Negative amount → skip
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_NegativeAmount_Skips(t *testing.T) {
	ownerID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: -1, Currency: "XOF"}
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.False(t, mockSvc.createCalled, "Create must NOT be called for negative amount")
}

// ---------------------------------------------------------------------------
// Test 4: Missing OwnerID → expense still created with nil BearerID
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_MissingOwnerID_CreatesWithNilBearer(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 30000, Currency: "XOF"}

	// ownerID is nil
	evt := buildInstallmentDueEvent(amount, nil, nil)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{},
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled)
	assert.Nil(t, mockSvc.createReq.BearerID, "BearerID must be nil when OwnerID is missing")
}

// ---------------------------------------------------------------------------
// Test 5: Duplicate event (same InstallmentID) → second call returns nil, no duplicate
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_Duplicate_Skips(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 50000, Currency: "XOF"}
	ownerID := sharedDomain.NewID()

	evt := buildInstallmentDueEvent(amount, &ownerID, nil)
	existingExpense := makeExpenseResultForTax(tenantID, actorID)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{existingExpense}, // existing record found
		mockExpenseService: mockExpenseService{
			createResult: existingExpense,
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.False(t, mockSvc.createCalled, "Create must NOT be called when expense already exists")

	// The list call must have used SourceType=tax and SourceID=installmentID
	require.NotNil(t, mockSvc.listCalledWith.SourceType)
	assert.Equal(t, financialDomain.ExpenseSourceTax, *mockSvc.listCalledWith.SourceType)
	require.NotNil(t, mockSvc.listCalledWith.SourceID)
	assert.Equal(t, evt.InstallmentID, *mockSvc.listCalledWith.SourceID)
}

// ---------------------------------------------------------------------------
// Test 6: ExpenseService.Create error → handler returns error
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_CreateError_Propagates(t *testing.T) {
	amount := sharedDomain.Money{Amount: 25000, Currency: "XOF"}
	ownerID := sharedDomain.NewID()
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	serviceErr := errors.New("database unavailable")
	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{},
		mockExpenseService: mockExpenseService{
			createErr: serviceErr,
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.Error(t, err)
	assert.ErrorIs(t, err, serviceErr)
}

// ---------------------------------------------------------------------------
// Test 7: List error → proceeds with create attempt (non-fatal idempotency failure)
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_ListError_ProceedsWithCreate(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 10000, Currency: "XOF"}
	ownerID := sharedDomain.NewID()
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{
		listErr: errors.New("db timeout"),
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	// Handler proceeds despite list error (warn-and-continue)
	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled, "Create must still be called when idempotency check fails")
}

// ---------------------------------------------------------------------------
// Test 8: Value-type (non-pointer) event is accepted
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_ValueType(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 5000, Currency: "XOF"}
	ownerID := sharedDomain.NewID()
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{},
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	// Pass value, not pointer
	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled)
}

// ---------------------------------------------------------------------------
// Test 9: Description fallback when Description field is empty
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_EmptyDescription_Fallback(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	installmentID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	tenantID2 := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 20000, Currency: "XOF"}

	evt := taxDomain.NewTaxInstallmentDueEvent(
		installmentID, taxAccountID, tenantID2, userID,
		nil, &ownerID,
		amount,
		time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
		2026, 2,
		"DGI",
		"", // empty description
	)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{},
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled)
	// Fallback description includes tax year and installment number
	assert.Contains(t, mockSvc.createReq.Description, "2026")
	assert.Contains(t, mockSvc.createReq.Description, "2")
	assert.Contains(t, mockSvc.createReq.Description, "DGI")
}

// ---------------------------------------------------------------------------
// Test 10: SourceType and SourceID in created expense request
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_SourceFieldsCorrect(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	amount := sharedDomain.Money{Amount: 60000, Currency: "XOF"}
	ownerID := sharedDomain.NewID()
	evt := buildInstallmentDueEvent(amount, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{
		listResult: []*financialDomain.Expense{},
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(tenantID, actorID),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.Equal(t, financialDomain.ExpenseSourceTax, mockSvc.createReq.SourceType)
	require.NotNil(t, mockSvc.createReq.SourceID)
	assert.Equal(t, evt.InstallmentID, *mockSvc.createReq.SourceID)
}

// ---------------------------------------------------------------------------
// Test 11: Wrong event type passed (generic with wrong type string) → returns nil
// ---------------------------------------------------------------------------

type fakeGenericEvent struct {
	sharedDomain.BaseDomainEvent
}

func TestTaxInstallmentDueExpenseHandler_WrongEventType_ReturnsNil(t *testing.T) {
	// A generic event whose payload cannot be unmarshalled into TaxInstallmentDueEvent
	// will produce an unmarshal error — the handler should return it (fail-safe).
	// But if the payload is empty {}, the unmarshal succeeds with zero values,
	// meaning amount=0, which then hits the zero-amount guard and returns nil.
	// Both behaviours are acceptable and non-panicking.

	installmentID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()

	// Build a minimal valid domain event that is neither typed *TaxInstallmentDueEvent
	// nor carries a valid TaxInstallmentDueEvent payload.
	baseEvt := sharedDomain.NewBaseDomainEvent(
		"some.other.event",
		installmentID,
		"Other",
		sharedDomain.NewID(),
		tenantID,
	)

	mockSvc := &mockExpenseServiceForTax{}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	// Should not panic; may return nil (zero amount guard) or unmarshal error.
	_ = handler.Handle(context.Background(), baseEvt)
	// No assertion on error — the contract only says: must not create an expense.
	assert.False(t, mockSvc.createCalled)
}

// ---------------------------------------------------------------------------
// Owner-level installment (no property) — the normal shape from the sweep
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_NoProperty_CreatesOwnerLevelExpense(t *testing.T) {
	ownerID := sharedDomain.NewID()
	evt := buildInstallmentDueEvent(sharedDomain.Money{Amount: 120000, Currency: "XOF"}, &ownerID, nil)

	mockSvc := &mockExpenseServiceForTax{
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(evt.GetTenantID(), sharedDomain.NewID()),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	require.NoError(t, handler.Handle(context.Background(), &evt))
	require.True(t, mockSvc.createCalled)
	assert.Nil(t, mockSvc.createReq.PropertyID, "no property → owner-level expense")
	require.NotNil(t, mockSvc.createReq.BearerID)
	assert.Equal(t, ownerID, *mockSvc.createReq.BearerID)
}

// ---------------------------------------------------------------------------
// Empty tenant → dropped, never created
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_EmptyTenant_Skips(t *testing.T) {
	ownerID := sharedDomain.NewID()
	evt := taxDomain.NewTaxInstallmentDueEvent(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.ID{}, sharedDomain.ID{},
		nil, &ownerID,
		sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		time.Now().UTC(), 2026, 1, "Tax Authority", "x",
	)
	mockSvc := &mockExpenseServiceForTax{}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	require.NoError(t, handler.Handle(context.Background(), &evt))
	assert.False(t, mockSvc.createCalled, "no expense for an event without a tenant")
}

// ---------------------------------------------------------------------------
// Future due date → incurred today, due date carried
// ---------------------------------------------------------------------------

func TestTaxInstallmentDueExpenseHandler_FutureDueDate_CapsIncurredDate(t *testing.T) {
	ownerID := sharedDomain.NewID()
	due := time.Now().UTC().AddDate(0, 0, 20).Truncate(time.Second)
	evt := taxDomain.NewTaxInstallmentDueEvent(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.ID{},
		nil, &ownerID,
		sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		due, 2026, 3, "Tax Authority", "Tax installment #3 for year 2026",
	)
	mockSvc := &mockExpenseServiceForTax{
		mockExpenseService: mockExpenseService{
			createResult: makeExpenseResultForTax(evt.GetTenantID(), sharedDomain.NewID()),
		},
	}
	handler := NewTaxInstallmentDueExpenseHandler(mockSvc, &noopLogger{})

	require.NoError(t, handler.Handle(context.Background(), &evt))
	require.True(t, mockSvc.createCalled)
	assert.False(t, mockSvc.createReq.IncurredDate.After(time.Now().UTC()), "incurred date must not be in the future")
	require.NotNil(t, mockSvc.createReq.DueDate)
	assert.True(t, due.Equal(*mockSvc.createReq.DueDate), "installment due date becomes the expense due date")
}

package events

import (
	"context"
	"errors"
	"testing"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock ExpenseServiceInterface
// ---------------------------------------------------------------------------

type mockExpenseService struct {
	createCalled bool
	createReq    financialServices.CreateExpenseRequest
	createResult *financialDomain.Expense
	createErr    error
}

func (m *mockExpenseService) Create(ctx context.Context, req financialServices.CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	m.createCalled = true
	m.createReq = req
	return m.createResult, m.createErr
}

func (m *mockExpenseService) Update(ctx context.Context, id sharedDomain.ID, req financialServices.UpdateExpenseRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) Delete(ctx context.Context, id, tenantID, actorID sharedDomain.ID) error {
	return nil
}
func (m *mockExpenseService) Submit(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) Reject(ctx context.Context, id sharedDomain.ID, req financialServices.RejectExpenseRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) MarkPaid(ctx context.Context, id sharedDomain.ID, req financialServices.MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) Void(ctx context.Context, id sharedDomain.ID, req financialServices.VoidExpenseRequest, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) AttachReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) RemoveReceipt(ctx context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*financialDomain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseService) List(ctx context.Context, tenantID sharedDomain.ID, filter financialDomain.ExpenseFilter, page, limit int) ([]*financialDomain.Expense, int64, error) {
	return nil, 0, nil
}
func (m *mockExpenseService) GetStatistics(_ context.Context, _ sharedDomain.ID, _, _ time.Time) (*financialServices.ExpenseStatistics, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Mock Logger
// ---------------------------------------------------------------------------

type noopLogger struct{}

func (l *noopLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (l *noopLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (l *noopLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (l *noopLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (l *noopLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (l *noopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return l
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func buildCompletedEvent(
	actualCost *sharedDomain.Money,
	category maintenanceDomain.MaintenanceCategory,
) maintenanceDomain.WorkOrderCompletedEvent {
	workOrderID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	completedBy := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	contractorID := sharedDomain.NewID()

	return maintenanceDomain.NewWorkOrderCompletedEvent(
		workOrderID,
		tenantID,
		completedBy,
		&contractorID,
		time.Now().UTC(),
		actualCost,
		nil,
		propertyID,
		"Repair kitchen sink",
		category,
	)
}

func makeExpenseResult(tenantID, actorID sharedDomain.ID) *financialDomain.Expense {
	cost := sharedDomain.Money{Amount: 500, Currency: "XOF"}
	exp, _ := financialDomain.NewExpense(
		tenantID, actorID,
		financialDomain.CategoryMaintenance,
		"test expense",
		cost,
		financialDomain.ExpenseBearerOwner,
		financialDomain.ExpenseSourceWorkOrder,
		time.Now().UTC().Add(-time.Hour),
	)
	return exp
}

// ---------------------------------------------------------------------------
// Tests — handler metadata
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_GetEventType(t *testing.T) {
	h := NewWorkOrderCompletedExpenseHandler(nil, &noopLogger{})
	assert.Equal(t, maintenanceDomain.EventTypeWorkOrderCompleted, h.GetEventType())
}

func TestWorkOrderCompletedExpenseHandler_GetHandlerName(t *testing.T) {
	h := NewWorkOrderCompletedExpenseHandler(nil, &noopLogger{})
	assert.Equal(t, "WorkOrderCompletedExpenseHandler", h.GetHandlerName())
}

// ---------------------------------------------------------------------------
// Tests — Handle() happy path
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_Handle_HappyPath(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	cost := sharedDomain.Money{Amount: 15000, Currency: "XOF"}

	evt := buildCompletedEvent(&cost, maintenanceDomain.MaintenanceCategoryPlumbing)

	mockSvc := &mockExpenseService{
		createResult: makeExpenseResult(tenantID, actorID),
	}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled, "Create must be called")
	assert.Equal(t, financialDomain.CategoryMaintenance, mockSvc.createReq.Category)
	assert.Equal(t, financialDomain.ExpenseBearerOwner, mockSvc.createReq.BearerType)
	assert.Equal(t, financialDomain.ExpenseSourceWorkOrder, mockSvc.createReq.SourceType)
	assert.NotNil(t, mockSvc.createReq.SourceID, "SourceID must be the work order ID")
	assert.Equal(t, evt.WorkOrderID, *mockSvc.createReq.SourceID)
	assert.Equal(t, cost.Amount, mockSvc.createReq.Amount.Amount)
	assert.Nil(t, mockSvc.createReq.BearerID, "BearerID must be nil — approver fills it in")
	assert.Contains(t, mockSvc.createReq.Description, "Maintenance — ")
}

// ---------------------------------------------------------------------------
// Tests — Handle() nil ActualCost guard
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_Handle_NilCost_Skips(t *testing.T) {
	evt := buildCompletedEvent(nil, maintenanceDomain.MaintenanceCategoryGeneral)

	mockSvc := &mockExpenseService{}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.False(t, mockSvc.createCalled, "Create must NOT be called for nil cost")
}

// ---------------------------------------------------------------------------
// Tests — Handle() zero cost guard
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_Handle_ZeroCost_Skips(t *testing.T) {
	zeroCost := sharedDomain.Money{Amount: 0, Currency: "XOF"}
	evt := buildCompletedEvent(&zeroCost, maintenanceDomain.MaintenanceCategoryGeneral)

	mockSvc := &mockExpenseService{}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.NoError(t, err)
	assert.False(t, mockSvc.createCalled, "Create must NOT be called for zero cost")
}

// ---------------------------------------------------------------------------
// Tests — Handle() expense service error propagates
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_Handle_ServiceError_Propagates(t *testing.T) {
	cost := sharedDomain.Money{Amount: 5000, Currency: "XOF"}
	evt := buildCompletedEvent(&cost, maintenanceDomain.MaintenanceCategoryHVAC)

	serviceErr := errors.New("db connection timeout")
	mockSvc := &mockExpenseService{
		createErr: serviceErr,
	}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)

	require.Error(t, err)
	assert.ErrorIs(t, err, serviceErr)
}

// ---------------------------------------------------------------------------
// Tests — value-type (non-pointer) event is accepted
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_Handle_ValueType(t *testing.T) {
	cost := sharedDomain.Money{Amount: 999, Currency: "XOF"}
	evt := buildCompletedEvent(&cost, maintenanceDomain.MaintenanceCategoryPainting)
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	mockSvc := &mockExpenseService{
		createResult: makeExpenseResult(tenantID, actorID),
	}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	// Pass as value (not pointer)
	err := handler.Handle(context.Background(), evt)

	require.NoError(t, err)
	assert.True(t, mockSvc.createCalled)
}

// ---------------------------------------------------------------------------
// Tests — category mapping
// ---------------------------------------------------------------------------

func TestMapMaintenanceToExpenseCategory(t *testing.T) {
	cases := []struct {
		input    maintenanceDomain.MaintenanceCategory
		expected financialDomain.ExpenseCategory
	}{
		{maintenanceDomain.MaintenanceCategoryEmergency, financialDomain.CategoryRepair},
		{maintenanceDomain.MaintenanceCategoryPlumbing, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryElectrical, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryHVAC, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryAppliance, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryCarpentry, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryPainting, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryFlooring, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryRoofing, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryGeneral, financialDomain.CategoryMaintenance},
		{maintenanceDomain.MaintenanceCategoryLandscaping, financialDomain.CategoryCleaning},
		{maintenanceDomain.MaintenanceCategoryCleaning, financialDomain.CategoryCleaning},
		{maintenanceDomain.MaintenanceCategorySecurity, financialDomain.CategorySecurity},
		{maintenanceDomain.MaintenanceCategory("unknown_future_value"), financialDomain.CategoryOther},
	}

	for _, tc := range cases {
		t.Run(string(tc.input), func(t *testing.T) {
			got := mapMaintenanceToExpenseCategory(tc.input)
			assert.Equal(t, tc.expected, got,
				"category %q should map to %q, got %q", tc.input, tc.expected, got)
		})
	}
}

// ---------------------------------------------------------------------------
// Tests — WorkOrderCompletedEvent fields after extended constructor
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedEvent_ExtendedFields(t *testing.T) {
	workOrderID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	completedBy := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	contractorID := sharedDomain.NewID()
	cost := sharedDomain.Money{Amount: 2500, Currency: "XOF"}
	completedAt := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	title := "Roof inspection and repair"
	category := maintenanceDomain.MaintenanceCategoryRoofing

	evt := maintenanceDomain.NewWorkOrderCompletedEvent(
		workOrderID, tenantID, completedBy,
		&contractorID, completedAt, &cost,
		nil,
		propertyID,
		title,
		category,
	)

	assert.Equal(t, workOrderID, evt.WorkOrderID)
	assert.Equal(t, propertyID, evt.PropertyID)
	assert.Equal(t, completedBy, evt.CompletedBy)
	assert.Equal(t, title, evt.Title)
	assert.Equal(t, category, evt.Category)
	assert.Equal(t, &cost, evt.ActualCost)
	assert.Equal(t, tenantID, evt.GetTenantID())
	assert.Equal(t, maintenanceDomain.EventTypeWorkOrderCompleted, evt.GetEventType())

	// Payload map must carry the key fields for outbox relay consumers.
	payload := evt.GetPayload().(map[string]interface{})
	assert.Equal(t, workOrderID.String(), payload["work_order_id"])
	assert.Equal(t, propertyID.String(), payload["property_id"])
	assert.Equal(t, string(category), payload["category"])
	assert.Equal(t, title, payload["title"])
	assert.Equal(t, completedBy.String(), payload["completed_by"])
}

// ---------------------------------------------------------------------------
// Tests — VendorID maps from ContractorID
// ---------------------------------------------------------------------------

func TestWorkOrderCompletedExpenseHandler_VendorIDMappedFromContractor(t *testing.T) {
	cost := sharedDomain.Money{Amount: 8000, Currency: "XOF"}
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	evt := buildCompletedEvent(&cost, maintenanceDomain.MaintenanceCategoryElectrical)
	require.NotNil(t, evt.ContractorID, "test precondition: contractor set")

	mockSvc := &mockExpenseService{
		createResult: makeExpenseResult(tenantID, actorID),
	}
	handler := NewWorkOrderCompletedExpenseHandler(mockSvc, &noopLogger{})

	err := handler.Handle(context.Background(), &evt)
	require.NoError(t, err)

	// VendorID must equal the ContractorID (Phase 1 shared-UUID backfill)
	assert.Equal(t, evt.ContractorID, mockSvc.createReq.VendorID)
}

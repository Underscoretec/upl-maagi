package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock: RecurringExpenseScheduleRepository
// ---------------------------------------------------------------------------

type mockRecurringExpenseScheduleRepo struct {
	schedules       map[sharedDomain.ID]*domain.RecurringExpenseSchedule
	createErr       error
	updateErr       error
	deleteErr       error
	getErr          error
	dueSchedules    []*domain.RecurringExpenseSchedule
	dueErr          error
	updateCallCount int
}

func newMockRecurringExpenseScheduleRepo() *mockRecurringExpenseScheduleRepo {
	return &mockRecurringExpenseScheduleRepo{
		schedules: make(map[sharedDomain.ID]*domain.RecurringExpenseSchedule),
	}
}

func (m *mockRecurringExpenseScheduleRepo) Create(_ context.Context, s *domain.RecurringExpenseSchedule) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.schedules[s.ID] = s
	return nil
}

func (m *mockRecurringExpenseScheduleRepo) Update(_ context.Context, s *domain.RecurringExpenseSchedule) error {
	m.updateCallCount++
	if m.updateErr != nil {
		return m.updateErr
	}
	m.schedules[s.ID] = s
	return nil
}

func (m *mockRecurringExpenseScheduleRepo) Delete(_ context.Context, id, tenantID sharedDomain.ID) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.schedules, id)
	return nil
}

func (m *mockRecurringExpenseScheduleRepo) GetByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	s, ok := m.schedules[id]
	if !ok || s.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("recurring_expense_schedule_not_found", "not found")
	}
	return s, nil
}

func (m *mockRecurringExpenseScheduleRepo) List(_ context.Context, tenantID sharedDomain.ID, _ domain.RecurringExpenseScheduleFilter, page, limit int) ([]*domain.RecurringExpenseSchedule, int64, error) {
	var results []*domain.RecurringExpenseSchedule
	for _, s := range m.schedules {
		if s.TenantID == tenantID {
			results = append(results, s)
		}
	}
	return results, int64(len(results)), nil
}

func (m *mockRecurringExpenseScheduleRepo) GetDueForGeneration(_ context.Context, _ time.Time, _ int) ([]*domain.RecurringExpenseSchedule, error) {
	if m.dueErr != nil {
		return nil, m.dueErr
	}
	return m.dueSchedules, nil
}

// ---------------------------------------------------------------------------
// Mock: ExpenseService (minimal surface needed by schedule service)
// ---------------------------------------------------------------------------

type mockExpenseServiceForSchedule struct {
	createdExpenses []*domain.Expense
	createErr       error
	submitErr       error
	submitCalled    int
}

func (m *mockExpenseServiceForSchedule) Create(_ context.Context, req CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	exp := &domain.Expense{}
	exp.ID = sharedDomain.NewID()
	exp.TenantID = tenantID
	exp.Category = req.Category
	exp.Description = req.Description
	exp.Amount = req.Amount
	exp.BearerType = req.BearerType
	exp.Status = domain.ExpenseStatusDraft
	exp.IncurredDate = req.IncurredDate
	m.createdExpenses = append(m.createdExpenses, exp)
	return exp, nil
}

func (m *mockExpenseServiceForSchedule) Submit(_ context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	m.submitCalled++
	if m.submitErr != nil {
		return nil, m.submitErr
	}
	return &domain.Expense{}, nil
}

// The remaining interface methods are stubbed to satisfy the interface.
func (m *mockExpenseServiceForSchedule) Update(_ context.Context, id sharedDomain.ID, req UpdateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) Delete(_ context.Context, id, tenantID, actorID sharedDomain.ID) error {
	return nil
}
func (m *mockExpenseServiceForSchedule) Approve(_ context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) Reject(_ context.Context, id sharedDomain.ID, req RejectExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) MarkPaid(_ context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) Void(_ context.Context, id sharedDomain.ID, req VoidExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) AttachReceipt(_ context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) RemoveReceipt(_ context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) GetByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *mockExpenseServiceForSchedule) List(_ context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	return nil, 0, nil
}
func (m *mockExpenseServiceForSchedule) GetStatistics(_ context.Context, tenantID sharedDomain.ID, from, to time.Time) (*ExpenseStatistics, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestScheduleService(repo *mockRecurringExpenseScheduleRepo, expSvc ExpenseServiceInterface) *RecurringExpenseScheduleService {
	return &RecurringExpenseScheduleService{
		scheduleRepo:   repo,
		expenseService: expSvc,
		eventBus:       &MockEventBusForSchedule{},
		logger:         &MockLoggerForSchedule{},
		tx:             inlineTxManager{}, // inline tx — mocked repo bypasses real transactions
		outboxStore:    nil,               // nil outbox — bypassed by mocked repo
	}
}

// MockEventBusForSchedule satisfies sharedDomain.EventBus.
type MockEventBusForSchedule struct{}

func (m *MockEventBusForSchedule) Publish(_ context.Context, _ sharedDomain.DomainEvent) error {
	return nil
}
func (m *MockEventBusForSchedule) Close() error { return nil }
func (m *MockEventBusForSchedule) Subscribe(_ string, _ sharedDomain.EventHandler) error {
	return nil
}

// MockLoggerForSchedule satisfies sharedDomain.Logger.
type MockLoggerForSchedule struct{}

func (m *MockLoggerForSchedule) Info(_ string, _ ...sharedDomain.Field)                {}
func (m *MockLoggerForSchedule) Error(_ string, _ ...sharedDomain.Field)               {}
func (m *MockLoggerForSchedule) Warn(_ string, _ ...sharedDomain.Field)                {}
func (m *MockLoggerForSchedule) Debug(_ string, _ ...sharedDomain.Field)               {}
func (m *MockLoggerForSchedule) Fatal(_ string, _ ...sharedDomain.Field)               {}
func (m *MockLoggerForSchedule) With(_ ...sharedDomain.Field) sharedDomain.Logger      { return m }

func makeTestMoney() sharedDomain.Money {
	return sharedDomain.Money{Amount: 10000, Currency: "XOF"}
}

func makeTestCreateReq() CreateRecurringExpenseScheduleRequest {
	return CreateRecurringExpenseScheduleRequest{
		Name:        "Monthly insurance",
		Description: "Fire insurance premium",
		Category:    domain.CategoryInsurance,
		BearerType:  domain.ExpenseBearerOwner,
		Amount:      makeTestMoney(),
		Frequency:   domain.ExpenseFrequencyMonthly,
		StartDate:   time.Now().UTC().Add(-24 * time.Hour), // yesterday
	}
}

// ---------------------------------------------------------------------------
// Tests: Create
// ---------------------------------------------------------------------------

func TestRecurringExpenseScheduleService_Create_HappyPath(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	expSvc := &mockExpenseServiceForSchedule{}
	svc := newTestScheduleService(repo, expSvc)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	req := makeTestCreateReq()

	// Use a real transaction path — but since db is nil, we test via directly
	// calling repo. We patch Create to bypass transaction:
	result, err := svc.createDirect(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, req.Name, result.Name)
	assert.Equal(t, req.Category, result.Category)
	assert.Equal(t, domain.RecurringExpenseScheduleStatusActive, result.Status)
	// NextGenerationDate == StartDate on initial save
	assert.WithinDuration(t, req.StartDate, result.NextGenerationDate, time.Second)
}

func TestRecurringExpenseScheduleService_Create_InvalidCategory(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	expSvc := &mockExpenseServiceForSchedule{}
	svc := newTestScheduleService(repo, expSvc)

	req := makeTestCreateReq()
	req.Category = "invalid_category"

	_, err := svc.createDirect(context.Background(), req, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	domErr, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "invalid_category", domErr.Type)
}

// ---------------------------------------------------------------------------
// Tests: Update — only active/paused
// ---------------------------------------------------------------------------

func TestRecurringExpenseScheduleService_Update_OnlyActiveOrPaused(t *testing.T) {
	tests := []struct {
		name    string
		status  domain.RecurringExpenseScheduleStatus
		wantErr bool
	}{
		{"active", domain.RecurringExpenseScheduleStatusActive, false},
		{"paused", domain.RecurringExpenseScheduleStatusPaused, false},
		{"completed", domain.RecurringExpenseScheduleStatusCompleted, true},
		{"cancelled", domain.RecurringExpenseScheduleStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockRecurringExpenseScheduleRepo()
			expSvc := &mockExpenseServiceForSchedule{}
			svc := newTestScheduleService(repo, expSvc)

			tenantID := sharedDomain.NewID()
			actorID := sharedDomain.NewID()
			sched, _ := domain.NewRecurringExpenseSchedule(
				tenantID, actorID,
				"Test", "desc", domain.CategoryInsurance, domain.ExpenseBearerOwner,
				makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
			)
			sched.Status = tt.status
			repo.schedules[sched.ID] = sched

			newName := "Updated Name"
			_, err := svc.Update(context.Background(), sched.ID, UpdateRecurringExpenseScheduleRequest{
				Name: &newName,
			}, tenantID, actorID)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Tests: Pause / Resume / Cancel transitions
// ---------------------------------------------------------------------------

func TestRecurringExpenseScheduleService_Pause_HappyPath(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	svc := newTestScheduleService(repo, &mockExpenseServiceForSchedule{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Test", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
	)
	repo.schedules[sched.ID] = sched

	result, err := svc.Pause(context.Background(), sched.ID, PauseRecurringExpenseScheduleRequest{Reason: "vacation"}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, domain.RecurringExpenseScheduleStatusPaused, result.Status)
	assert.Equal(t, "vacation", result.PausedReason)
}

func TestRecurringExpenseScheduleService_Pause_AlreadyPaused(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	svc := newTestScheduleService(repo, &mockExpenseServiceForSchedule{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Test", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
	)
	sched.Status = domain.RecurringExpenseScheduleStatusPaused
	repo.schedules[sched.ID] = sched

	_, err := svc.Pause(context.Background(), sched.ID, PauseRecurringExpenseScheduleRequest{Reason: "x"}, tenantID, actorID)
	require.Error(t, err)
}

func TestRecurringExpenseScheduleService_Resume_HappyPath(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	svc := newTestScheduleService(repo, &mockExpenseServiceForSchedule{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Test", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
	)
	sched.Status = domain.RecurringExpenseScheduleStatusPaused
	repo.schedules[sched.ID] = sched

	result, err := svc.Resume(context.Background(), sched.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, domain.RecurringExpenseScheduleStatusActive, result.Status)
	assert.Equal(t, 0, result.FailureCount)
}

func TestRecurringExpenseScheduleService_Cancel_HappyPath(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	svc := newTestScheduleService(repo, &mockExpenseServiceForSchedule{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Test", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
	)
	repo.schedules[sched.ID] = sched

	result, err := svc.Cancel(context.Background(), sched.ID, CancelRecurringExpenseScheduleRequest{Reason: "ended"}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, domain.RecurringExpenseScheduleStatusCancelled, result.Status)
}

func TestRecurringExpenseScheduleService_Cancel_AlreadyCancelled(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	svc := newTestScheduleService(repo, &mockExpenseServiceForSchedule{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Test", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly, time.Now().UTC(),
	)
	sched.Status = domain.RecurringExpenseScheduleStatusCancelled
	repo.schedules[sched.ID] = sched

	_, err := svc.Cancel(context.Background(), sched.ID, CancelRecurringExpenseScheduleRequest{Reason: "again"}, tenantID, actorID)
	require.Error(t, err)
}

// ---------------------------------------------------------------------------
// Tests: GenerateDueExpenses
// ---------------------------------------------------------------------------

// TestGenerateDueExpenses_ThreeSchedules: 1 succeeds, 1 fails at expense creation,
// 1 is not due (NextGenerationDate in future) — only 2 are in dueSchedules.
func TestGenerateDueExpenses_ThreeSchedules(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()

	// Schedule 1: will succeed
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	schedOK, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Succeeds", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly,
		time.Now().UTC().Add(-24*time.Hour),
	)

	// Schedule 2: will fail (expense service returns an error on this one)
	schedFail, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Fails", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly,
		time.Now().UTC().Add(-24*time.Hour),
	)

	// schedFail and schedOK are both due; a third schedule (not in dueSchedules) is not due.
	repo.dueSchedules = []*domain.RecurringExpenseSchedule{schedOK, schedFail}
	repo.schedules[schedOK.ID] = schedOK
	repo.schedules[schedFail.ID] = schedFail

	// The expense service fails on the second Create call.
	callCount := 0
	expSvc := &trackingMockExpenseService{
		createFn: func(id sharedDomain.ID) error {
			callCount++
			if callCount == 2 {
				return errors.New("simulated creation failure")
			}
			return nil
		},
	}

	svc := newTestScheduleService(repo, expSvc)
	generated, failed, err := svc.GenerateDueExpenses(context.Background(), time.Now().UTC())
	require.NoError(t, err)

	assert.Equal(t, 1, generated, "one schedule should succeed")
	assert.Equal(t, 1, failed, "one schedule should fail")

	// schedOK should have FailureCount=0 and GeneratedCount=1
	assert.Equal(t, 0, schedOK.FailureCount)
	assert.Equal(t, 1, schedOK.GeneratedCount)

	// schedFail should have FailureCount incremented
	assert.Equal(t, 1, schedFail.FailureCount)
}

func TestGenerateDueExpenses_AutoPauseAt5Failures(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Keeps Failing", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly,
		time.Now().UTC().Add(-time.Hour),
	)
	sched.FailureCount = 4 // one more will trigger auto-pause
	repo.schedules[sched.ID] = sched

	expSvc := &mockExpenseServiceForSchedule{createErr: errors.New("always fails")}

	// Simulate single cycle
	svc := newTestScheduleService(repo, expSvc)
	repo.dueSchedules = []*domain.RecurringExpenseSchedule{sched}

	_, failed, err := svc.GenerateDueExpenses(context.Background(), time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, 1, failed)

	assert.Equal(t, 5, sched.FailureCount)
	assert.Equal(t, domain.RecurringExpenseScheduleStatusPaused, sched.Status)
}

func TestGenerateDueExpenses_AutoApproveSubmitsExpense(t *testing.T) {
	repo := newMockRecurringExpenseScheduleRepo()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	sched, _ := domain.NewRecurringExpenseSchedule(
		tenantID, actorID, "Auto-approved", "desc", domain.CategoryInsurance,
		domain.ExpenseBearerOwner, makeTestMoney(), domain.ExpenseFrequencyMonthly,
		time.Now().UTC().Add(-time.Hour),
	)
	sched.AutoApprove = true
	repo.schedules[sched.ID] = sched
	repo.dueSchedules = []*domain.RecurringExpenseSchedule{sched}

	expSvc := &mockExpenseServiceForSchedule{}
	svc := newTestScheduleService(repo, expSvc)

	generated, failed, err := svc.GenerateDueExpenses(context.Background(), time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, 1, generated)
	assert.Equal(t, 0, failed)
	assert.Equal(t, 1, expSvc.submitCalled, "Submit should be called once for auto-approve")
}

// ---------------------------------------------------------------------------
// Helpers for tracking mock
// ---------------------------------------------------------------------------

type trackingMockExpenseService struct {
	createFn    func(id sharedDomain.ID) error
	submitCalled int
}

func (m *trackingMockExpenseService) Create(_ context.Context, req CreateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	exp := &domain.Expense{}
	exp.ID = sharedDomain.NewID()
	exp.TenantID = tenantID
	exp.Category = req.Category
	exp.Description = req.Description
	exp.Amount = req.Amount
	exp.BearerType = req.BearerType
	exp.Status = domain.ExpenseStatusDraft
	exp.IncurredDate = req.IncurredDate
	if m.createFn != nil {
		if err := m.createFn(exp.ID); err != nil {
			return nil, err
		}
	}
	return exp, nil
}

func (m *trackingMockExpenseService) Submit(_ context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	m.submitCalled++
	return &domain.Expense{}, nil
}

func (m *trackingMockExpenseService) Update(_ context.Context, id sharedDomain.ID, req UpdateExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) Delete(_ context.Context, id, tenantID, actorID sharedDomain.ID) error {
	return nil
}
func (m *trackingMockExpenseService) Approve(_ context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) Reject(_ context.Context, id sharedDomain.ID, req RejectExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) MarkPaid(_ context.Context, id sharedDomain.ID, req MarkExpensePaidRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) Void(_ context.Context, id sharedDomain.ID, req VoidExpenseRequest, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) AttachReceipt(_ context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) RemoveReceipt(_ context.Context, id, fileID, tenantID, actorID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) GetByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Expense, error) {
	return nil, nil
}
func (m *trackingMockExpenseService) List(_ context.Context, tenantID sharedDomain.ID, filter domain.ExpenseFilter, page, limit int) ([]*domain.Expense, int64, error) {
	return nil, 0, nil
}
func (m *trackingMockExpenseService) GetStatistics(_ context.Context, tenantID sharedDomain.ID, from, to time.Time) (*ExpenseStatistics, error) {
	return nil, nil
}

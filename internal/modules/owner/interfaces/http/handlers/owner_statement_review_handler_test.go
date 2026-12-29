package handlers_test

// Phase 9 — HTTP handler tests for statement review lifecycle endpoints.
// We spin up a real OwnerStatementReviewHandler backed by a minimal OwnerStatementService
// whose repository always returns "not found" so that valid URLs hit the handler and
// return 5xx / 4xx — proving routes are registered and basic request validation works.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/modules/owner/interfaces/http/handlers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ========== Test helpers ==========

// mockStatementPersister is the handler-test StatementPersister — it delegates
// writes to the in-memory mock financial repo (mirroring the prior GORM tx_writer),
// so the handler tests run without a database. Real pgx persistence is covered by
// the Testbed integration tests.
type mockStatementPersister struct {
	repo ownerDomain.FinancialRepository
}

func (m *mockStatementPersister) UpdateStatementWithEvents(ctx context.Context, s *ownerDomain.OwnerStatement) error {
	if err := m.repo.UpdateStatement(ctx, s); err != nil {
		return err
	}
	s.ClearEvents()
	return nil
}
func (m *mockStatementPersister) FlushEvents(ctx context.Context, s *ownerDomain.OwnerStatement) error {
	s.ClearEvents()
	return nil
}
func (m *mockStatementPersister) PersistSupersede(ctx context.Context, original, revision *ownerDomain.OwnerStatement) error {
	if err := m.repo.UpdateStatement(ctx, original); err != nil {
		return err
	}
	if err := m.repo.CreateStatement(ctx, revision); err != nil {
		return err
	}
	original.ClearEvents()
	return nil
}
func (m *mockStatementPersister) UpdateDocumentPathBackground(ctx context.Context, tenantID, statementID domain.ID, documentPath string) error {
	return m.repo.UpdateStatementDocumentPath(ctx, statementID, documentPath)
}

func reviewServiceForTest() *ownerServices.OwnerStatementService {
	financialRepo := &alwaysNotFoundFinancialRepo{}
	ownerRepo := &noOpOwnerRepo{}
	outboxStore := outboxtest.NewFake()
	return ownerServices.NewOwnerStatementService(financialRepo, ownerRepo, &noOpEventBus{}, &noOpLogger{}, &mockStatementPersister{repo: financialRepo}, mockStatementReader{}, outboxStore, nil)
}

func setupReviewRouter(h *handlers.OwnerStatementReviewHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	ownerGroup := r.Group("/api/v1/owners/:id/statements/:statement_id")
	ownerGroup.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID().String())
		c.Set("user_id", domain.NewID().String())
		c.Next()
	})

	ownerGroup.POST("/open-review", h.OpenForReview)
	ownerGroup.POST("/refresh", h.RefreshFromLedger)
	ownerGroup.POST("/defer-line", h.DeferLineItem)
	ownerGroup.POST("/annotate-line", h.AnnotateLineItem)
	ownerGroup.POST("/finalize", h.Finalize)
	ownerGroup.POST("/mark-sent", h.MarkSent)
	ownerGroup.POST("/discard", h.Discard)
	ownerGroup.POST("/reopen", h.Reopen)

	return r
}

func doPost(r *gin.Engine, url string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(http.MethodPost, url, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func stmtURL(ownerID, statementID domain.ID, action string) string {
	return fmt.Sprintf("/api/v1/owners/%s/statements/%s/%s", ownerID.String(), statementID.String(), action)
}

// ========== Route smoke tests ==========

// TestReviewHandler_RoutesReachHandlers verifies each Phase 9 route is registered
// and the handler is invoked (returns non-404 — may be 4xx/5xx from the stub service).
func TestReviewHandler_RoutesReachHandlers(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	ownerID := domain.NewID()
	stmtID := domain.NewID()

	routes := []struct {
		action string
		body   interface{}
	}{
		{action: "open-review"},
		{action: "refresh"},
		{action: "defer-line", body: map[string]interface{}{
			"ledger_entry_id": domain.NewID().String(), "reason": "test"}},
		{action: "annotate-line", body: map[string]interface{}{
			"ledger_entry_id": domain.NewID().String(), "note": "test"}},
		{action: "finalize"},
		{action: "mark-sent"},
		{action: "discard", body: map[string]interface{}{"reason": "test"}},
		{action: "reopen", body: map[string]interface{}{"reason": "correction"}},
	}

	for _, tc := range routes {
		t.Run(tc.action, func(t *testing.T) {
			w := doPost(r, stmtURL(ownerID, stmtID, tc.action), tc.body)
			// A registered route can still answer 404 (the stub repo has no statement);
			// an unregistered one gets gin's own body.
			if w.Code == http.StatusNotFound && strings.Contains(w.Body.String(), "404 page not found") {
				t.Errorf("route /%s returned 404 — not registered", tc.action)
			}
		})
	}
}

// ========== Input validation tests ==========

func TestReviewHandler_BadOwnerID(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	url := fmt.Sprintf("/api/v1/owners/not-a-uuid/statements/%s/open-review", domain.NewID().String())
	w := doPost(r, url, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for bad owner ID, got %d", w.Code)
	}
}

func TestReviewHandler_BadStatementID(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	url := fmt.Sprintf("/api/v1/owners/%s/statements/not-a-uuid/open-review", domain.NewID().String())
	w := doPost(r, url, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for bad statement ID, got %d", w.Code)
	}
}

func TestReviewHandler_DeferLine_MissingLedgerEntryID(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	w := doPost(r, stmtURL(domain.NewID(), domain.NewID(), "defer-line"),
		map[string]interface{}{"reason": "test"}) // ledger_entry_id absent
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing ledger_entry_id, got %d", w.Code)
	}
}

func TestReviewHandler_AnnotateLine_MissingLedgerEntryID(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	w := doPost(r, stmtURL(domain.NewID(), domain.NewID(), "annotate-line"),
		map[string]interface{}{"note": "test"}) // ledger_entry_id absent
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing ledger_entry_id, got %d", w.Code)
	}
}

func TestReviewHandler_Reopen_MissingReason(t *testing.T) {
	svc := reviewServiceForTest()
	h := handlers.NewOwnerStatementReviewHandler(svc)
	r := setupReviewRouter(h)

	w := doPost(r, stmtURL(domain.NewID(), domain.NewID(), "reopen"),
		map[string]interface{}{}) // reason absent
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing reason, got %d", w.Code)
	}
}

// ========== Stub implementations ==========

// alwaysNotFoundFinancialRepo returns not_found for every GetStatementByID call.
type alwaysNotFoundFinancialRepo struct{}

func (r *alwaysNotFoundFinancialRepo) CreateStatement(_ context.Context, _ *ownerDomain.OwnerStatement) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetStatementByID(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerStatement, error) {
	return nil, domain.NewDomainError("not_found", "statement not found")
}
func (r *alwaysNotFoundFinancialRepo) GetStatementsByOwner(_ context.Context, _, _ domain.ID, _ ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	return &ownerDomain.PaginatedStatements{}, nil
}
func (r *alwaysNotFoundFinancialRepo) GetStatementsByTenant(_ context.Context, _ domain.ID, _ ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	return &ownerDomain.PaginatedStatements{}, nil
}
func (r *alwaysNotFoundFinancialRepo) UpdateStatement(_ context.Context, _ *ownerDomain.OwnerStatement) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) UpdateStatementDocumentPath(_ context.Context, _ domain.ID, _ string) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) DeleteStatement(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetStatementsByPeriod(_ context.Context, _ domain.ID, _ ownerDomain.StatementPeriod) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) GetPendingStatements(_ context.Context, _ domain.ID) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) CreateRentalIncome(_ context.Context, _ *ownerDomain.OwnerRentalIncome) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetRentalIncomes(_ context.Context, _, _ domain.ID) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) GetRentalIncomesByPeriod(_ context.Context, _, _ domain.ID, _, _ time.Time) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) CreateExpense(_ context.Context, _ *ownerDomain.OwnerExpense) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetExpenses(_ context.Context, _, _ domain.ID) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) GetExpensesByPeriod(_ context.Context, _, _ domain.ID, _, _ time.Time) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) ApproveExpense(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) CreateAdjustment(_ context.Context, _ *ownerDomain.OwnerAdjustment) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetAdjustments(_ context.Context, _, _ domain.ID) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) GetAdjustmentsByPeriod(_ context.Context, _, _ domain.ID, _, _ time.Time) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) ApproveAdjustment(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) CreatePaymentSchedule(_ context.Context, _ *ownerDomain.PaymentSchedule) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetPaymentSchedule(_ context.Context, _, _ domain.ID) (*ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) UpdatePaymentSchedule(_ context.Context, _ *ownerDomain.PaymentSchedule) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) GetSchedulesDueForExecution(_ context.Context, _ domain.ID, _ time.Time) ([]ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) GetOwnerBalance(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerBalance, error) {
	return nil, nil
}
func (r *alwaysNotFoundFinancialRepo) ProcessPaymentBatch(_ context.Context, _ domain.ID, _ *ownerDomain.PaymentBatch) error {
	return nil
}
func (r *alwaysNotFoundFinancialRepo) FindIssuedStatementForLeasePayment(_ context.Context, _, _ domain.ID, _ time.Time) (*domain.ID, error) {
	return nil, nil
}

// noOpOwnerRepo satisfies ownerDomain.OwnerRepository with stubs.
type noOpOwnerRepo struct{}

func (r *noOpOwnerRepo) Create(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (r *noOpOwnerRepo) GetByID(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "owner not found")
}
func (r *noOpOwnerRepo) GetByUserID(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *noOpOwnerRepo) LinkUserByEmail(_ context.Context, _, _ domain.ID, _ string) (int, error) {
	return 0, nil
}
func (r *noOpOwnerRepo) GetByEmail(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *noOpOwnerRepo) GetByPhone(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *noOpOwnerRepo) GetByEmailOrOriginalEmail(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *noOpOwnerRepo) GetByOwnerCode(_ context.Context, _ domain.ID, _ string) (*ownerDomain.Owner, error) {
	return nil, domain.NewDomainError("not_found", "not found")
}
func (r *noOpOwnerRepo) OwnerCodeExists(_ context.Context, _ domain.ID, _ string) (bool, error) {
	return false, nil
}
func (r *noOpOwnerRepo) Update(_ context.Context, _ *ownerDomain.Owner) error { return nil }
func (r *noOpOwnerRepo) Delete(_ context.Context, _, _ domain.ID) error       { return nil }
func (r *noOpOwnerRepo) List(_ context.Context, _ domain.ID, _ ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return &ownerDomain.PaginatedOwners{}, nil
}
func (r *noOpOwnerRepo) CreateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (r *noOpOwnerRepo) UpdateBankAccount(_ context.Context, _ *ownerDomain.BankAccount) error {
	return nil
}
func (r *noOpOwnerRepo) DeleteBankAccount(_ context.Context, _, _ domain.ID) error { return nil }
func (r *noOpOwnerRepo) GetBankAccounts(_ context.Context, _, _ domain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) SetPrimaryBankAccount(_ context.Context, _, _, _ domain.ID) error {
	return nil
}
func (r *noOpOwnerRepo) CreatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (r *noOpOwnerRepo) UpdatePropertyOwnership(_ context.Context, _ *ownerDomain.PropertyOwner) error {
	return nil
}
func (r *noOpOwnerRepo) DeletePropertyOwnership(_ context.Context, _, _ domain.ID) error {
	return nil
}
func (r *noOpOwnerRepo) GetPropertyOwnerships(_ context.Context, _, _ domain.ID) ([]ownerDomain.PropertyOwner, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) GetOwnersByProperty(_ context.Context, _, _ domain.ID) ([]ownerDomain.Owner, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) CreateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (r *noOpOwnerRepo) UpdateInsurance(_ context.Context, _ *ownerDomain.Insurance) error {
	return nil
}
func (r *noOpOwnerRepo) DeleteInsurance(_ context.Context, _, _ domain.ID) error { return nil }
func (r *noOpOwnerRepo) GetInsurances(_ context.Context, _, _ domain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) GetExpiringInsurances(_ context.Context, _ domain.ID, _ int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) CreateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (r *noOpOwnerRepo) UpdateDocument(_ context.Context, _ *ownerDomain.Document) error {
	return nil
}
func (r *noOpOwnerRepo) DeleteDocument(_ context.Context, _, _ domain.ID) error { return nil }
func (r *noOpOwnerRepo) GetDocuments(_ context.Context, _, _ domain.ID, _ string) ([]ownerDomain.Document, error) {
	return nil, nil
}
func (r *noOpOwnerRepo) GetExpiringDocuments(_ context.Context, _ domain.ID, _ int) ([]ownerDomain.Document, error) {
	return nil, nil
}

// noOpEventBus satisfies domain.EventBus.
type noOpEventBus struct{}

func (b *noOpEventBus) Publish(_ context.Context, _ domain.DomainEvent) error { return nil }
func (b *noOpEventBus) Subscribe(_ string, _ domain.EventHandler) error       { return nil }
func (b *noOpEventBus) Close() error                                          { return nil }

// noOpLogger satisfies domain.Logger.
type noOpLogger struct{}

func (l *noOpLogger) Info(_ string, _ ...domain.Field)     {}
func (l *noOpLogger) Warn(_ string, _ ...domain.Field)     {}
func (l *noOpLogger) Error(_ string, _ ...domain.Field)    {}
func (l *noOpLogger) Debug(_ string, _ ...domain.Field)    {}
func (l *noOpLogger) Fatal(_ string, _ ...domain.Field)    {}
func (l *noOpLogger) With(_ ...domain.Field) domain.Logger { return l }

type mockStatementReader struct{}

func (mockStatementReader) StatementExistsForBatchAndOwner(ctx context.Context, tenantID, batchID, ownerID domain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}
func (mockStatementReader) ActiveLeasePropertyIDs(ctx context.Context, tenantID domain.ID, propertyIDs []string) ([]string, error) {
	return propertyIDs, nil
}

// ========== Ownership is checked before anything is saved ==========

// foreignStatementRepo holds one statement of another owner and counts writes.
type foreignStatementRepo struct {
	alwaysNotFoundFinancialRepo
	statement *ownerDomain.OwnerStatement
	updates   int
}

func (r *foreignStatementRepo) GetStatementByID(_ context.Context, _, _ domain.ID) (*ownerDomain.OwnerStatement, error) {
	return r.statement, nil
}
func (r *foreignStatementRepo) UpdateStatement(_ context.Context, _ *ownerDomain.OwnerStatement) error {
	r.updates++
	return nil
}

func TestReviewHandler_WrongOwner_IsRejectedBeforeAnyChange(t *testing.T) {
	realOwner := domain.NewID()
	repo := &foreignStatementRepo{statement: ownerDomain.NewOwnerStatement(
		realOwner, domain.NewID(), domain.NewID(), "Owner", "o@example.com",
		ownerDomain.StatementTypeMonthly, ownerDomain.StatementPeriod{}, "XOF")}
	svc := ownerServices.NewOwnerStatementService(repo, &noOpOwnerRepo{}, &noOpEventBus{}, &noOpLogger{},
		&mockStatementPersister{repo: repo}, mockStatementReader{}, outboxtest.NewFake(), nil)
	r := setupReviewRouter(handlers.NewOwnerStatementReviewHandler(svc))

	bodies := map[string]interface{}{
		"defer-line":    map[string]interface{}{"ledger_entry_id": domain.NewID().String(), "reason": "x"},
		"annotate-line": map[string]interface{}{"ledger_entry_id": domain.NewID().String(), "note": "x"},
		"discard":       map[string]interface{}{"reason": "x"},
		"reopen":        map[string]interface{}{"reason": "x"},
	}
	for _, action := range []string{"open-review", "refresh", "defer-line", "annotate-line", "finalize", "mark-sent", "discard", "reopen"} {
		t.Run(action, func(t *testing.T) {
			w := doPost(r, stmtURL(domain.NewID(), repo.statement.ID, action), bodies[action]) // another owner's id
			if w.Code != http.StatusForbidden {
				t.Errorf("expected 403, got %d", w.Code)
			}
			if repo.updates != 0 {
				t.Errorf("statement was saved before the owner check (%d writes)", repo.updates)
			}
		})
	}
}
